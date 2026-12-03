package fcm

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zenkiet/boreas/internal/core"
)

func TestMessagePriorityFollowsStatusAndBodyIsCapped(t *testing.T) {
	const want = `{"message":{"android":{"priority":"%s","ttl":"86400s"},` +
		`"apns":{"headers":{"apns-expiration":"86400","apns-priority":"%s"}},"data":{"type":"%s"},` +
		`"notification":{"body":"%s","title":"t"},"token":"tok","webpush":{"headers":{"TTL":"86400","Urgency":"%s"}}}}`
	for _, c := range []struct {
		n    core.Notification
		want string
	}{
		{
			core.Notification{Status: core.NotificationFailure, Title: "t", Body: strings.Repeat("é", 1500)},
			fmt.Sprintf(want, "HIGH", "10", "failure", strings.Repeat("é", 1000), "high"),
		},
		{
			core.Notification{Status: core.NotificationInfo, Title: "t", Body: "b"},
			fmt.Sprintf(want, "NORMAL", "5", "info", "b", "normal"),
		},
	} {
		if got, _ := json.Marshal(message("tok", c.n, time.Unix(0, 0))); string(got) != c.want {
			t.Fatalf("got  %s\nwant %s", got, c.want)
		}
	}
}

func TestMessageSendsInstallationIDsAsFid(t *testing.T) {
	for id, field := range map[string]string{
		"cTq0z8Hk2a9YxW4bE1uRfN":       "fid",
		"fJ9x2Qk7RtqB:APA91bH-x9Kd2Qw": "token",
	} {
		msg, _ := message(id, core.Notification{}, time.Unix(0, 0))["message"].(map[string]any)
		if msg[field] != id || len(msg) != 6 {
			t.Fatalf("%s: got %v, want it under %q alone", id, msg, field)
		}
	}
}

func TestDeliverReportsOnlyForgottenTokens(t *testing.T) {
	replies := map[string]struct {
		code int
		body string
	}{
		"ok":           {200, `{}`},
		"unregistered": {404, `{"error":{"details":[{"errorCode":"UNREGISTERED"}]}}`},
		"mismatch":     {403, `{"error":{"details":[{"errorCode":"SENDER_ID_MISMATCH"}]}}`},
		"invalid":      {400, `{"error":{"details":[{"errorCode":"INVALID_ARGUMENT"},{"fieldViolations":[{"field":"message.token"}]}]}}`},
		"payload":      {400, `{"error":{"details":[{"errorCode":"INVALID_ARGUMENT"}]}}`},
		"busy":         {503, `{"error":{"details":[{"errorCode":"UNAVAILABLE"}]}}`},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Message struct{ Token string } }
		_ = json.NewDecoder(r.Body).Decode(&req)
		reply, ok := replies[req.Message.Token]
		if !ok { // a device that never answers must not hold up the rest
			<-r.Context().Done()
			return
		}
		w.WriteHeader(reply.code)
		_, _ = w.Write([]byte(reply.body))
	}))
	defer server.Close()

	c := &Client{url: server.URL, client: server.Client(), logger: slog.New(slog.DiscardHandler)}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	gone, failed := c.Deliver(ctx, append(slices.Collect(maps.Keys(replies)), "hang"), core.Notification{})
	slices.Sort(gone)
	if !slices.Equal(gone, []string{"invalid", "mismatch", "unregistered"}) || failed != 3 {
		t.Fatalf("gone %v, failed %d", gone, failed)
	}
}

func TestSenderGoesThroughTheRelay(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Message struct{ Token string } }
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Message.Token == "dead" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"details":[{"errorCode":"UNREGISTERED"}]}}`))
		}
	}))
	defer upstream.Close()
	logger := slog.New(slog.DiscardHandler)
	sum := sha256.Sum256([]byte("secret"))
	relay := httptest.NewServer(Relay(&Client{url: upstream.URL, client: upstream.Client(), logger: logger},
		map[string]string{hex.EncodeToString(sum[:]): "acme"}, logger))
	defer relay.Close()

	tokens := append(slices.Repeat([]string{"live"}, 99), "dead")
	var removed []string
	send := func(key string) error {
		return NewSender(relay.URL+"/v1/send", key,
			func(context.Context, core.Notification) ([]string, error) { return tokens, nil },
			func(_ context.Context, gone []string) error { removed = gone; return nil }, logger,
		).Send(context.Background(), core.Notification{})
	}
	if err := send("secret"); err != nil || !slices.Equal(removed, []string{"dead"}) {
		t.Fatalf("err %v, removed %v", err, removed)
	}
	if err := send("wrong"); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("an unknown key must be refused, got %v", err)
	}
	tokens = slices.Repeat([]string{"live"}, maxTokens)
	if err := send("secret"); err == nil || !strings.Contains(err.Error(), "429") {
		t.Fatalf("a key past its burst must be held back, got %v", err)
	}
}

func TestRelayDeliversAfterTheServerStopsWaiting(t *testing.T) {
	const devices = 3 * workers
	var (
		reached         atomic.Int32
		inFlight, freed sync.Once
	)
	busy, release, all := make(chan struct{}), make(chan struct{}), make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		inFlight.Do(func() { close(busy) })
		<-release
		if reached.Add(1) == devices {
			close(all)
		}
	}))
	defer upstream.Close()
	logger := slog.New(slog.DiscardHandler)
	sum := sha256.Sum256([]byte("secret"))
	relay := httptest.NewServer(Relay(&Client{url: upstream.URL, client: upstream.Client(), logger: logger},
		map[string]string{hex.EncodeToString(sum[:]): "acme"}, logger))
	defer relay.Close()
	defer freed.Do(func() { close(release) })

	ctx, cancel := context.WithCancel(context.Background())
	tokens, sent := slices.Repeat([]string{"live"}, devices), make(chan error, 1)
	go func() {
		sent <- NewSender(relay.URL+"/v1/send", "secret",
			func(context.Context, core.Notification) ([]string, error) { return tokens, nil },
			func(context.Context, []string) error { return nil }, logger,
		).Send(ctx, core.Notification{})
	}()
	<-busy
	cancel()
	if err := <-sent; !errors.Is(err, context.Canceled) {
		t.Fatalf("send = %v, want the server to give up", err)
	}
	freed.Do(func() { close(release) })
	select {
	case <-all:
	case <-time.After(5 * time.Second):
		t.Fatalf("FCM got %d of %d devices once the server stopped waiting", reached.Load(), devices)
	}
}

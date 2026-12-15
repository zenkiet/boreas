package main

import (
	"bytes"
	"context"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/zenkiet/boreas/internal/core"
	httptransport "github.com/zenkiet/boreas/internal/transport/http"
)

func TestNewestKeepsTheEnd(t *testing.T) {
	var out newest
	for _, b := range []byte("abc") {
		_, _ = out.Write(bytes.Repeat([]byte{b}, 40<<10))
	}
	if len(out) != 64<<10 || !bytes.Equal(out[24<<10:], bytes.Repeat([]byte("c"), 40<<10)) {
		t.Fatalf("kept %d bytes ending %q", len(out), out[len(out)-3:])
	}
}

func TestNotifierKeepsTeamChatOffAStalledPush(t *testing.T) {
	recorded, chatted, release := make(chan struct{}), make(chan bool, 1), make(chan struct{})
	pushed := make(chan time.Duration, 1)
	defer close(release)
	notify := notifier(
		new(sync.WaitGroup),
		func(context.Context, core.Notification) (core.Notification, error) {
			close(recorded)
			return core.Notification{}, nil
		},
		httptransport.NewHub(),
		func(ctx context.Context, _ core.Notification) error {
			deadline, _ := ctx.Deadline()
			pushed <- time.Until(deadline)
			<-release
			return nil
		},
		func(context.Context, core.Notification) error {
			select {
			case <-recorded:
				chatted <- true
			default:
				chatted <- false
			}
			return nil
		},
		slog.New(slog.DiscardHandler),
	)
	notify(context.Background(), core.Notification{})

	select {
	case afterRecord := <-chatted:
		if !afterRecord {
			t.Fatal("team chat went out before the notification was recorded")
		}
	case <-time.After(time.Second):
		t.Fatal("team chat waited on a stalled push")
	}
	if left := <-pushed; left <= notifyTimeout {
		t.Fatalf("push had %v, want longer than the %v the other channels get", left, notifyTimeout)
	}
}

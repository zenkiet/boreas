// Package fcm sends push through the relay, the one holder of the Firebase key.
package fcm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/zenkiet/boreas/internal/core"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"golang.org/x/sync/errgroup"
)

const (
	ttl       = 86400 // seconds; the Activity feed keeps the record, so a day-old push is noise
	maxBody   = 1000  // runes; FCM rejects a message over 4 KiB and failed-deploy bodies run long
	fidLength = 22
	workers   = 32
)

type Client struct {
	url    string
	client *http.Client
	logger *slog.Logger
}

// New reads the keyfile once so a broken one stops startup instead of failing every send.
func New(project, keyfile string, logger *slog.Logger) (*Client, error) {
	key, err := os.ReadFile(keyfile)
	if err != nil {
		return nil, fmt.Errorf("read FCM keyfile: %w", err)
	}
	oauthCtx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Timeout: 10 * time.Second})
	creds, err := google.CredentialsFromJSONWithType(oauthCtx, key, google.ServiceAccount,
		"https://www.googleapis.com/auth/firebase.messaging")
	if err != nil {
		return nil, fmt.Errorf("parse FCM keyfile: %w", err)
	}
	return &Client{
		url:    "https://fcm.googleapis.com/v1/projects/" + project + "/messages:send",
		client: oauth2.NewClient(oauthCtx, creds.TokenSource),
		logger: logger,
	}, nil
}

func (c *Client) Deliver(ctx context.Context, tokens []string, n core.Notification) (gone []string, failed int) {
	var (
		mu sync.Mutex
		g  errgroup.Group
	)
	g.SetLimit(workers)
	for _, token := range tokens {
		g.Go(func() error {
			forgotten, err := c.post(ctx, token, n)
			mu.Lock()
			defer mu.Unlock()
			if forgotten {
				gone = append(gone, token)
			} else if err != nil {
				failed++
				c.logger.Warn("push failed", "token", token[:min(8, len(token))], "error", err)
			}
			return nil
		})
	}
	_ = g.Wait()
	return gone, failed
}

// post reports whether FCM has forgotten the token.
func (c *Client) post(ctx context.Context, token string, n core.Notification) (bool, error) {
	payload, err := json.Marshal(message(token, n, time.Now()))
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(payload))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
		return false, nil
	}
	var st status
	_ = json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&st)
	if st.forgotten() {
		return true, nil
	}
	return false, fmt.Errorf("%s: %s", resp.Status, st.Error.Message)
}

// message sends every push at high priority: each is one its reader chose, and APNs may hold or drop priority 5 alerts.
func message(token string, n core.Notification, now time.Time) map[string]any {
	body := []rune(n.Body)
	return map[string]any{"message": map[string]any{
		target(token):  token,
		"notification": map[string]string{"title": n.Title, "body": string(body[:min(len(body), maxBody)])},
		"data":         map[string]string{"type": string(n.Status)},
		"android":      map[string]string{"priority": "HIGH", "ttl": strconv.Itoa(ttl) + "s"},
		"apns": map[string]any{"headers": map[string]string{
			"apns-priority": "10", "apns-push-type": "alert", "apns-expiration": strconv.FormatInt(now.Unix()+ttl, 10),
		}},
		"webpush": map[string]any{"headers": map[string]string{"TTL": strconv.Itoa(ttl), "Urgency": "high"}},
	}}
}

func target(id string) string {
	if len(id) == fidLength {
		return "fid"
	}
	return "token"
}

type status struct {
	Error struct {
		Message string `json:"message"`
		Details []struct {
			ErrorCode       string `json:"errorCode"`
			FieldViolations []struct {
				Field string `json:"field"`
			} `json:"fieldViolations"`
		} `json:"details"`
	} `json:"error"`
}

// forgotten keeps a token on any other error: a bad payload, quota or outage is not the device's fault.
func (st status) forgotten() bool {
	for _, d := range st.Error.Details {
		if d.ErrorCode == "UNREGISTERED" || d.ErrorCode == "SENDER_ID_MISMATCH" {
			return true
		}
		for _, v := range d.FieldViolations {
			if v.Field == "message.token" || v.Field == "message.fid" {
				return true
			}
		}
	}
	return false
}

package fcm

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/zenkiet/boreas/internal/core"
	"golang.org/x/time/rate"
)

const (
	maxTokens       = 500
	refillPerSecond = 5
	maxRequestBytes = 1 << 20
	deliverTimeout  = 20 * time.Second
)

type request struct {
	Tokens []string                `json:"tokens"`
	Title  string                  `json:"title"`
	Body   string                  `json:"body"`
	Status core.NotificationStatus `json:"status"`
}

type response struct {
	Gone   []string `json:"gone"`
	Failed int      `json:"failed"`
}

func Relay(client *Client, clients map[string]string, logger *slog.Logger) http.Handler {
	limits := make(map[string]*rate.Limiter, len(clients))
	for hash := range clients {
		limits[hash] = rate.NewLimiter(refillPerSecond, maxTokens)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/send", func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			http.Error(w, "unknown push key", http.StatusUnauthorized)
			return
		}
		sum := sha256.Sum256([]byte(token))
		hash := hex.EncodeToString(sum[:])
		limit, ok := limits[hash]
		if !ok {
			http.Error(w, "unknown push key", http.StatusUnauthorized)
			return
		}
		var req request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBytes)).Decode(&req); err != nil || len(req.Tokens) > maxTokens {
			http.Error(w, fmt.Sprintf("send JSON with at most %d tokens", maxTokens), http.StatusBadRequest)
			return
		}
		if !limit.AllowN(time.Now(), len(req.Tokens)) {
			http.Error(w, "this key is over its push limit", http.StatusTooManyRequests)
			return
		}
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), deliverTimeout)
		defer cancel()
		gone, failed := client.Deliver(ctx, req.Tokens, core.Notification{Title: req.Title, Body: req.Body, Status: req.Status})
		logger.Info("relay", "client", clients[hash], "sent", len(req.Tokens)-len(gone)-failed, "removed", len(gone), "failed", failed)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response{Gone: gone, Failed: failed})
	})
	return mux
}

// Sender hands this server's push to the relay; without a key, push stays off.
type Sender struct {
	url, key string
	tokens   func(context.Context, core.Notification) ([]string, error)
	remove   func(context.Context, []string) error
	logger   *slog.Logger
}

func NewSender(url, key string, tokens func(context.Context, core.Notification) ([]string, error),
	remove func(context.Context, []string) error, logger *slog.Logger,
) *Sender {
	return &Sender{url: url, key: key, tokens: tokens, remove: remove, logger: logger}
}

// Send is best effort with no retry: the Activity feed already holds the record.
func (s *Sender) Send(ctx context.Context, n core.Notification) error {
	if s.key == "" {
		return nil
	}
	tokens, err := s.tokens(ctx, n)
	if err != nil || len(tokens) == 0 {
		return err
	}
	var gone []string
	var failed int
	for batch := range slices.Chunk(tokens, maxTokens) {
		res, err := s.post(ctx, request{Tokens: batch, Title: n.Title, Body: n.Body, Status: n.Status})
		if err != nil {
			return err
		}
		gone = append(gone, res.Gone...)
		failed += res.Failed
	}
	if len(gone) > 0 {
		// a send that used up the whole timeout leaves its dead tokens to the next send.
		if err = s.remove(ctx, gone); err != nil {
			return err
		}
	}
	s.logger.Info("push", "sent", len(tokens)-len(gone)-failed, "removed", len(gone), "failed", failed)
	return nil
}

func (s *Sender) post(ctx context.Context, body request) (response, error) {
	var res response
	payload, err := json.Marshal(body)
	if err != nil {
		return res, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, bytes.NewReader(payload))
	if err != nil {
		return res, err
	}
	req.Header.Set("Authorization", "Bearer "+s.key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return res, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		reason, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return res, fmt.Errorf("push relay: %s: %s", resp.Status, bytes.TrimSpace(reason))
	}
	return res, json.NewDecoder(io.LimitReader(resp.Body, maxRequestBytes)).Decode(&res)
}

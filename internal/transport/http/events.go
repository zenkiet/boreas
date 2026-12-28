package httptransport

import (
	"net/http"
	"sync"
	"sync/atomic"
)

// Hub wakes open event streams after a change; clients refetch what they show.
type Hub struct {
	mu         sync.Mutex
	subs       map[chan struct{}]struct{} // nil once closed
	publicSubs map[chan struct{}]struct{}
	publicVer  atomic.Uint64
}

func NewHub() *Hub {
	return &Hub{subs: map[chan struct{}]struct{}{}, publicSubs: map[chan struct{}]struct{}{}}
}

// PublicVersion increments on every public-facing change so cached directory snapshots self-invalidate.
func (h *Hub) PublicVersion() uint64 { return h.publicVer.Load() }

// Publish wakes both authenticated and public streams and invalidates cached public directory snapshots.
func (h *Hub) Publish() {
	h.publicVer.Add(1)
	h.mu.Lock()
	defer h.mu.Unlock()
	wake(h.subs)
	wake(h.publicSubs)
}

// PublishPrivate wakes authenticated streams only, leaving public directory streams and caches untouched.
func (h *Hub) PublishPrivate() {
	h.mu.Lock()
	defer h.mu.Unlock()
	wake(h.subs)
}

func wake(subs map[chan struct{}]struct{}) {
	for ch := range subs {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// Close ends every stream, so open tabs do not hold a graceful shutdown to its timeout.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		close(ch)
	}
	for ch := range h.publicSubs {
		close(ch)
	}
	h.subs, h.publicSubs = nil, nil
}

func (h *Hub) subscribe() (<-chan struct{}, func()) {
	return h.watch(&h.subs)
}

func (h *Hub) subscribePublic() (<-chan struct{}, func()) {
	return h.watch(&h.publicSubs)
}

func (h *Hub) watch(target *map[chan struct{}]struct{}) (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	ch <- struct{}{} // a (re)connect may have missed changes, so the client refetches at once
	h.mu.Lock()
	defer h.mu.Unlock()
	if *target == nil {
		close(ch)
		return ch, func() {}
	}
	(*target)[ch] = struct{}{}
	return ch, func() {
		h.mu.Lock()
		delete(*target, ch)
		h.mu.Unlock()
	}
}

func (h *Handler) streamEvents(w http.ResponseWriter, r *http.Request) {
	events, unsubscribe := h.events.subscribe()
	defer unsubscribe()
	sse(w, r, events, func(struct{}) (string, any) { return "", struct{}{} })
}

func (h *Handler) streamPublicEvents(w http.ResponseWriter, r *http.Request) {
	select {
	case h.publicStreams <- struct{}{}:
		defer func() { <-h.publicStreams }()
		events, unsubscribe := h.events.subscribePublic()
		defer unsubscribe()
		sse(w, r, events, func(struct{}) (string, any) { return "", struct{}{} })
	default:
		writeJSON(w, http.StatusServiceUnavailable, errorResponse{Error: "too many open streams"})
	}
}

package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/repository"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	maxOpenStatusStreams = 64
	statusSetupTimeout   = 5 * time.Second
	statusWriteTimeout   = 2 * time.Second
)

type liveRepository interface {
	WatchStatus(context.Context, string) (domain.Status, *repository.StatusStream, error)
}

type liveHandler struct {
	repository liveRepository
	ctx        context.Context
	cancel     context.CancelFunc
	drained    chan struct{}
	mu         sync.Mutex
	active     int
}

func newLiveHandler(repo liveRepository) *liveHandler {
	ctx, cancel := context.WithCancel(context.Background())
	return &liveHandler{repository: repo, ctx: ctx, cancel: cancel, drained: make(chan struct{})}
}

func (h *liveHandler) begin() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.ctx.Err() != nil || h.active == maxOpenStatusStreams {
		return false
	}
	h.active++
	return true
}

func (h *liveHandler) finish() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.active--
	if h.active == 0 && h.ctx.Err() != nil {
		close(h.drained)
	}
}

func (h *liveHandler) shutdown(ctx context.Context) error {
	h.mu.Lock()
	if h.ctx.Err() == nil {
		h.cancel()
		if h.active == 0 {
			close(h.drained)
		}
	}
	h.mu.Unlock()

	select {
	case <-h.drained:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *liveHandler) serve(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		w.Header().Set("Upgrade", "websocket")
		writeProblem(w, &requestProblem{http.StatusUpgradeRequired, "upgrade_required", "A WebSocket upgrade is required", ""})
		return
	}
	if !h.begin() {
		writeProblem(w, &requestProblem{http.StatusServiceUnavailable, "unavailable", "Status stream unavailable", ""})
		return
	}
	defer h.finish()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	stopShutdown := context.AfterFunc(h.ctx, cancel)
	defer stopShutdown()
	setup, stopSetup := context.WithTimeout(ctx, statusSetupTimeout)
	snapshot, stream, err := h.repository.WatchStatus(setup, id)
	stopSetup()
	if err != nil {
		writeProblem(w, notificationFailure(err))
		return
	}
	defer stream.Close()

	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = conn.CloseNow() }()

	// Keep the reader alive for control frames during the shutdown handshake.
	peer := conn.CloseRead(context.Background())
	stopPeer := context.AfterFunc(peer, cancel)
	defer stopPeer()

	err = writeLiveStatuses(ctx, statusWriteTimeout, snapshot, stream.Next, func(ctx context.Context, status domain.Status) error {
		return wsjson.Write(ctx, conn, struct {
			ID     string        `json:"id"`
			Status domain.Status `json:"status"`
		}{ID: id, Status: status})
	})
	switch {
	case h.ctx.Err() != nil:
		_ = conn.Close(websocket.StatusGoingAway, "server shutting down")
	case errors.Is(err, repository.ErrStatusStreamOverflow):
		_ = conn.Close(websocket.StatusTryAgainLater, "status stream fell behind")
	case peer.Err() == nil && ctx.Err() == nil && !errors.Is(err, context.DeadlineExceeded):
		_ = conn.Close(websocket.StatusInternalError, "status stream interrupted")
	}
}

// Read the next database event only after the previous status has been
// written. The write deadline bounds how long an unresponsive peer can stall.
func writeLiveStatuses(
	ctx context.Context, writeTimeout time.Duration, status domain.Status,
	next func(context.Context) (domain.Status, error),
	write func(context.Context, domain.Status) error,
) error {
	for {
		writeCtx, cancel := context.WithTimeout(ctx, writeTimeout)
		err := write(writeCtx, status)
		cancel()
		if err != nil {
			return err
		}
		status, err = next(ctx)
		if err != nil {
			return err
		}
	}
}

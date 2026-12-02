package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

// defaultHeartbeat is how often an idle seat stream sends a comment, so
// proxies keep the connection open and clients notice a dead one.
const defaultHeartbeat = 15 * time.Second

// Fixed seat stream frames (H15).
const (
	streamOpening = "retry: 3000\n\nevent: ready\ndata: {}\n\n"
	streamResync  = "event: resync\ndata: {}\n\n"
	streamPing    = ": ping\n\n"
)

// SeatStreamHandler serves a trip's live seat changes as server-sent events.
type SeatStreamHandler struct {
	uc       usecase.SeatStreamUsecase
	draining <-chan struct{}
	// Heartbeat is the interval between `: ping` comments.
	Heartbeat time.Duration
}

func NewSeatStreamHandler(uc usecase.SeatStreamUsecase, e *engine.Engine) *SeatStreamHandler {
	return &SeatStreamHandler{uc: uc, draining: e.Draining(), Heartbeat: defaultHeartbeat}
}

// Stream answers an unknown trip with a JSON error before any stream bytes.
// Otherwise it sends retry and ready, then the trip's seat events, resyncs
// and pings until the client leaves, the server drains, the feed closes or
// a write fails.
func (h *SeatStreamHandler) Stream(c *engine.Context) {
	ctx := c.Request.Context()
	sub, err := h.uc.Subscribe(ctx, c.Param("tripId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	defer sub.Close()

	hdr := c.Writer.Header()
	hdr.Set("Content-Type", "text/event-stream")
	hdr.Set("Cache-Control", "no-store")
	hdr.Set("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	// The server's WriteTimeout would cut the stream; lift it for this
	// response only. A writer that cannot set deadlines has none to lift.
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Time{})

	if !h.write(ctx, c, streamOpening) {
		return
	}

	ping := time.NewTicker(h.Heartbeat)
	defer ping.Stop()
	for {
		var frame string
		select {
		case <-ctx.Done():
			return
		case <-h.draining:
			return
		case <-ping.C:
			frame = streamPing
		case sig, ok := <-sub.C():
			if !ok {
				return
			}
			if frame, ok = seatSignalFrame(sig); !ok {
				return
			}
		}
		if !h.write(ctx, c, frame) {
			return
		}
	}
}

// write sends frame and flushes it. It reports false once the stream is
// broken: a failed connection write also cancels the request context, so a
// flush that hides the error is caught by the ctx check.
func (h *SeatStreamHandler) write(ctx context.Context, c *engine.Context, frame string) bool {
	if _, err := io.WriteString(c.Writer, frame); err != nil {
		return false
	}
	c.Writer.Flush()
	return ctx.Err() == nil
}

func seatSignalFrame(sig usecase.SeatSignal) (string, bool) {
	if sig.Resync {
		return streamResync, true
	}
	data, err := json.Marshal(responseForm.NewSeatEventResponse(sig.Event))
	if err != nil {
		return "", false
	}
	return "event: seat\ndata: " + string(data) + "\n\n", true
}

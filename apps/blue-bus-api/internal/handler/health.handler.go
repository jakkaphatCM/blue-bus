package handler

import (
	"context"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
)

// HealthStatus is the item returned by the health endpoint.
type HealthStatus struct {
	Status   string `json:"status" example:"ok"`
	Database string `json:"database" example:"ok"`
}

// HealthHandler reports whether the API and its database are reachable.
// It pings the connection pool directly: this is an infrastructure check,
// not a business operation, so it does not go through a usecase.
type HealthHandler struct {
	db *repo.DB
}

func NewHealthHandler(db *repo.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) Check(c *engine.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		c.Logger().Warn("health: database ping failed", zap.Error(err))
		c.Fail(http.StatusServiceUnavailable, engine.ErrServiceUnavailable, "database unreachable")
		return
	}
	c.OK(engine.Data{Kind: "health", Item: HealthStatus{Status: "ok", Database: "ok"}})
}

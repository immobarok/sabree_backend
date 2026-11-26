package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"sabree/internal/shared/response"
)

type Handler struct {
	pg *pgxpool.Pool
}

func NewHandler(pg *pgxpool.Pool) *Handler {
	return &Handler{pg: pg}
}

func (h *Handler) Check(c *gin.Context) {
	if h.pg != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := h.pg.Ping(ctx); err != nil {
			response.Fail(c, http.StatusServiceUnavailable, "database unavailable", nil)
			return
		}
	}

	response.OK(c, "ok", gin.H{
		"status": "healthy",
	})
}

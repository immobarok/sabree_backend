package inbound

import (
	"crypto/subtle"

	"github.com/gin-gonic/gin"

	"sabree/internal/shared/apperror"
	"sabree/internal/shared/response"
)

type Handler struct {
	svc           *Service
	webhookSecret string
}

func NewHandler(svc *Service, webhookSecret string) *Handler {
	return &Handler{svc: svc, webhookSecret: webhookSecret}
}

func (h *Handler) HandleEmail(c *gin.Context) {
	if h.webhookSecret != "" {
		provided := c.GetHeader("X-Webhook-Secret")
		if subtle.ConstantTimeCompare([]byte(provided), []byte(h.webhookSecret)) != 1 {
			response.Error(c, apperror.Unauthorized("invalid webhook secret"))
			return
		}
	}

	var req InboundEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	res, err := h.svc.IngestEmail(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "inbound email ingested", res)
}

package notifications

import (
	"strings"

	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/internal/shared/pagination"
	"sabree/internal/shared/response"
	"sabree/pkg/utils"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	unreadOnly := strings.EqualFold(c.Query("unread_only"), "true")
	p := pagination.FromGin(c)

	items, meta, err := h.svc.List(c.Request.Context(), unreadOnly, p, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, "ok", items, meta)
}

func (h *Handler) UnreadCount(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	count, err := h.svc.UnreadCount(c.Request.Context(), actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", gin.H{"unread_count": count})
}

func (h *Handler) MarkRead(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	if err := h.svc.MarkRead(c.Request.Context(), c.Param("id"), actor); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "notification marked as read", nil)
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	count, err := h.svc.MarkAllRead(c.Request.Context(), actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "all notifications marked as read", gin.H{"updated": count})
}

func (h *Handler) ListAuditLogs(c *gin.Context) {
	filter := AuditFilter{
		Action:     utils.ParseStringPtr(c.Query("action")),
		EntityType: utils.ParseStringPtr(c.Query("entity_type")),
	}
	p := pagination.FromGin(c)

	items, meta, err := h.svc.ListAuditLogs(c.Request.Context(), c.Param("projectId"), filter, p)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, "ok", items, meta)
}

package notifications

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
)

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc, resolveRole middleware.ProjectRoleResolver) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/notifications")
		group.Use(authMW)

		group.GET("", h.List)
		group.GET("/unread-count", h.UnreadCount)
		group.POST("/read-all", h.MarkAllRead)
		group.PATCH("/:id/read", h.MarkRead)

		audit := rg.Group("/projects/:projectId/audit-logs")
		audit.Use(authMW, middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin"))
		audit.GET("", h.ListAuditLogs)
	}
}

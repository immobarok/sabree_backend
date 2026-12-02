package projects

import "github.com/gin-gonic/gin"

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/projects")
		group.Use(authMW)

		group.POST("", h.Create)
		group.GET("", h.List)
		group.GET("/:projectId", h.GetByID)
		group.PATCH("/:projectId", h.Update)
		group.DELETE("/:projectId", h.Delete)

		group.GET("/:projectId/members", h.ListMembers)
		group.PATCH("/:projectId/members/:userId", h.UpdateMember)

		group.GET("/:projectId/notification-prefs", h.GetNotificationPrefs)
		group.PATCH("/:projectId/notification-prefs", h.UpdateNotificationPrefs)
		group.GET("/:projectId/ai-usage", h.GetAIUsage)
		group.GET("/:projectId/dashboard", h.GetDashboard)
	}
}

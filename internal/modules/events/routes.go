package events

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
)

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc, resolveRole middleware.ProjectRoleResolver) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/projects/:projectId/events")
		group.Use(authMW, middleware.RequireProjectAccess(resolveRole))

		group.GET("", h.List)
		group.GET("/:eventId", h.GetByID)
		group.GET("/:eventId/chronology", h.ListChronology)

		writer := group.Group("")
		writer.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin", "can_ask_and_review"))
		writer.POST("", h.Create)
		writer.PATCH("/:eventId", h.Update)
		writer.POST("/:eventId/chronology", h.AddChronology)
		writer.POST("/:eventId/activities", h.LinkActivity)
		writer.DELETE("/:eventId/activities/:activityCode", h.UnlinkActivity)

		admin := group.Group("")
		admin.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin"))
		admin.DELETE("/:eventId", h.Delete)
	}
}

package scenarios

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
)

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc, resolveRole middleware.ProjectRoleResolver) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/projects/:projectId/scenarios")
		group.Use(authMW, middleware.RequireProjectAccess(resolveRole))

		group.GET("", h.List)
		group.GET("/:scenarioId", h.GetByID)

		writer := group.Group("")
		writer.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin", "can_ask_and_review"))
		writer.POST("", h.Create)
		writer.POST("/simulate", h.Simulate)
		writer.PATCH("/:scenarioId", h.Update)

		admin := group.Group("")
		admin.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin"))
		admin.DELETE("/:scenarioId", h.Delete)
	}
}

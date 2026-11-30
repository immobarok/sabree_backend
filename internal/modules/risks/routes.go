package risks

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
)

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc, resolveRole middleware.ProjectRoleResolver) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/projects/:projectId/risks")
		group.Use(authMW, middleware.RequireProjectAccess(resolveRole))

		group.GET("", h.List)
		group.GET("/:riskId", h.GetByID)
		group.GET("/:riskId/impacts", h.ListImpacts)
		group.GET("/:riskId/history", h.ListHistory)

		writer := group.Group("")
		writer.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin", "can_ask_and_review"))
		writer.POST("", h.Create)
		writer.PATCH("/:riskId", h.Update)
		writer.POST("/:riskId/impacts", h.UpsertImpact)
		writer.DELETE("/:riskId/impacts/:activityCode", h.DeleteImpact)
		writer.POST("/:riskId/history", h.AddHistory)

		admin := group.Group("")
		admin.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin"))
		admin.DELETE("/:riskId", h.Delete)
	}
}

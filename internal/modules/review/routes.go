package review

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
)

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc, resolveRole middleware.ProjectRoleResolver) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/projects/:projectId")
		group.Use(authMW, middleware.RequireProjectAccess(resolveRole))

		group.GET("/review-queue/summary", h.Summary)
		group.GET("/review-proposals", h.List)
		group.GET("/review-proposals/:proposalId", h.GetByID)

		reviewer := group.Group("")
		reviewer.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin", "can_ask_and_review"))
		reviewer.PATCH("/review-proposals/:proposalId/decision", h.Decide)

		planner := group.Group("")
		planner.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin"))
		planner.POST("/review-proposals", h.Create)
		planner.DELETE("/review-proposals/:proposalId", h.Delete)
	}
}

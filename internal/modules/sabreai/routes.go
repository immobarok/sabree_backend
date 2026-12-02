package sabreai

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
)

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc, resolveRole middleware.ProjectRoleResolver) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/projects/:projectId/ai")
		group.Use(authMW, middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin", "can_ask_and_review"))

		group.POST("/ask", h.Ask)
		group.POST("/classify", h.Classify)
		group.POST("/transcribe", h.Transcribe)

		planner := group.Group("")
		planner.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin"))
		planner.POST("/run-cutoff", h.RunCutoff)
	}
}

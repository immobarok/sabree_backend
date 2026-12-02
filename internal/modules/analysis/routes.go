package analysis

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
)

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc, resolveRole middleware.ProjectRoleResolver) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/projects/:projectId")
		group.Use(authMW, middleware.RequireProjectAccess(resolveRole))

		group.GET("/analysis/threads", h.ListThreads)
		group.GET("/analysis/threads/:threadId", h.GetThread)
		group.DELETE("/analysis/threads/:threadId", h.DeleteThread)

		group.GET("/planner-requests", h.ListPlannerRequests)
		group.GET("/planner-requests/:requestId", h.GetPlannerRequest)

		asker := group.Group("")
		asker.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin", "can_ask_and_review"))
		asker.POST("/analysis/threads", h.CreateThread)
		asker.POST("/analysis/threads/:threadId/messages", h.AddMessage)
		asker.POST("/planner-requests", h.CreatePlannerRequest)

		planner := group.Group("")
		planner.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin"))
		planner.PATCH("/planner-requests/:requestId", h.UpdatePlannerRequest)
		planner.DELETE("/planner-requests/:requestId", h.DeletePlannerRequest)
	}
}

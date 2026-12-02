package programme

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
)

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc, resolveRole middleware.ProjectRoleResolver) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/projects/:projectId")
		group.Use(authMW, middleware.RequireProjectAccess(resolveRole))

		group.GET("/revisions", h.ListRevisions)
		group.GET("/current-revision", h.GetCurrentRevision)
		group.GET("/movement", h.GetMovement)
		group.GET("/revisions/:revisionId", h.GetRevision)
		group.GET("/revisions/:revisionId/gantt", h.GetGantt)
		group.GET("/revisions/:revisionId/driving-path", h.GetDrivingPath)
		group.GET("/activities/:activityCode/history", h.GetActivityHistory)

		planner := group.Group("")
		planner.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin"))
		planner.POST("/revisions", h.CreateRevision)
		planner.POST("/programme/import", h.ImportRevision)
		planner.POST("/revisions/:revisionId/issue", h.IssueRevision)
		planner.POST("/revisions/:revisionId/wbs", h.UpsertWBS)
		planner.POST("/revisions/:revisionId/activities", h.UpsertActivities)
		planner.POST("/revisions/:revisionId/relationships", h.UpsertRelationships)
	}
}

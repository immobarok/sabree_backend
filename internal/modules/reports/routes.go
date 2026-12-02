package reports

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
)

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc, resolveRole middleware.ProjectRoleResolver) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/projects/:projectId/reports")
		group.Use(authMW, middleware.RequireProjectAccess(resolveRole))

		group.GET("", h.List)
		group.GET("/:reportId", h.GetByID)
		group.GET("/:reportId/export.xlsx", h.ExportXLSX)

		planner := group.Group("")
		planner.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin"))
		planner.POST("", h.Create)
		planner.PATCH("/:reportId", h.Update)
		planner.DELETE("/:reportId", h.Delete)
	}
}

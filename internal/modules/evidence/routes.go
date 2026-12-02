package evidence

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
)

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc, resolveRole middleware.ProjectRoleResolver) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/projects/:projectId")
		group.Use(authMW, middleware.RequireProjectAccess(resolveRole))

		group.GET("/uploads", h.ListUploads)
		group.GET("/uploads/:uploadId", h.GetUpload)
		group.GET("/uploads/:uploadId/download-url", h.GetDownloadURL)
		group.GET("/evidence", h.ListEvidence)
		group.GET("/evidence/:evidenceId", h.GetEvidence)
		group.GET("/evidence-traces", h.ListTraces)

		uploader := group.Group("")
		uploader.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin", "can_ask_and_review", "uploads_only"))
		uploader.POST("/uploads/presign", h.PresignUpload)
		uploader.POST("/uploads", h.CreateUpload)

		writer := group.Group("")
		writer.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin", "can_ask_and_review"))
		writer.POST("/evidence", h.CreateEvidence)
		writer.POST("/evidence-traces", h.CreateTrace)

		admin := group.Group("")
		admin.Use(middleware.RequireProjectAccess(resolveRole, "senior_planner", "client_admin"))
		admin.PATCH("/uploads/:uploadId/status", h.UpdateUploadStatus)
		admin.DELETE("/uploads/:uploadId", h.DeleteUpload)
		admin.DELETE("/evidence/:evidenceId", h.DeleteEvidence)
		admin.DELETE("/evidence-traces/:traceId", h.DeleteTrace)
	}
}

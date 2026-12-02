package evidence

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/internal/shared/pagination"
	"sabree/internal/shared/response"
	"sabree/pkg/utils"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) PresignUpload(c *gin.Context) {
	var req PresignUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	res, err := h.svc.PresignUpload(c.Param("projectId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "presigned upload url created", res)
}

func (h *Handler) GetDownloadURL(c *gin.Context) {
	res, err := h.svc.GetDownloadURL(c.Request.Context(), c.Param("projectId"), c.Param("uploadId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", res)
}

func (h *Handler) CreateUpload(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req CreateUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	upload, err := h.svc.CreateUpload(c.Request.Context(), c.Param("projectId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "file upload registered", upload)
}

func (h *Handler) ListUploads(c *gin.Context) {
	filter := UploadFilter{
		Category: utils.ParseStringPtr(c.Query("category")),
		Status:   utils.ParseStringPtr(c.Query("status")),
	}

	p := pagination.FromGin(c)
	items, meta, err := h.svc.ListUploads(c.Request.Context(), c.Param("projectId"), filter, p)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, "ok", items, meta)
}

func (h *Handler) GetUpload(c *gin.Context) {
	upload, err := h.svc.GetUpload(c.Request.Context(), c.Param("projectId"), c.Param("uploadId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", upload)
}

func (h *Handler) UpdateUploadStatus(c *gin.Context) {
	var req UpdateUploadStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	upload, err := h.svc.UpdateUploadStatus(c.Request.Context(), c.Param("projectId"), c.Param("uploadId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "upload status updated", upload)
}

func (h *Handler) DeleteUpload(c *gin.Context) {
	if err := h.svc.DeleteUpload(c.Request.Context(), c.Param("projectId"), c.Param("uploadId")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

func (h *Handler) CreateEvidence(c *gin.Context) {
	var req CreateEvidenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	item, err := h.svc.CreateEvidence(c.Request.Context(), c.Param("projectId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "evidence item created", item)
}

func (h *Handler) ListEvidence(c *gin.Context) {
	filter := EvidenceFilter{
		Query:    utils.ParseStringPtr(c.Query("q")),
		Category: utils.ParseStringPtr(c.Query("category")),
		Tag:      utils.ParseStringPtr(c.Query("tag")),
	}

	p := pagination.FromGin(c)
	items, meta, err := h.svc.ListEvidence(c.Request.Context(), c.Param("projectId"), filter, p)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, "ok", items, meta)
}

func (h *Handler) GetEvidence(c *gin.Context) {
	detail, err := h.svc.GetEvidence(c.Request.Context(), c.Param("projectId"), c.Param("evidenceId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", detail)
}

func (h *Handler) DeleteEvidence(c *gin.Context) {
	if err := h.svc.DeleteEvidence(c.Request.Context(), c.Param("projectId"), c.Param("evidenceId")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

func (h *Handler) CreateTrace(c *gin.Context) {
	var req CreateTraceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	trace, err := h.svc.CreateTrace(c.Request.Context(), c.Param("projectId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "evidence trace created", trace)
}

func (h *Handler) ListTraces(c *gin.Context) {
	filter := TraceFilter{
		EvidenceItemID: utils.ParseStringPtr(c.Query("evidence_item_id")),
		ActivityCode:   utils.ParseStringPtr(c.Query("activity_code")),
		EventID:        utils.ParseStringPtr(c.Query("event_id")),
		RiskID:         utils.ParseStringPtr(c.Query("risk_id")),
		ProposalID:     utils.ParseStringPtr(c.Query("proposal_id")),
	}

	items, err := h.svc.ListTraces(c.Request.Context(), c.Param("projectId"), filter)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", items)
}

func (h *Handler) DeleteTrace(c *gin.Context) {
	if err := h.svc.DeleteTrace(c.Request.Context(), c.Param("projectId"), c.Param("traceId")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

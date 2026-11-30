package risks

import (
	"strings"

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

func (h *Handler) Create(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	item, err := h.svc.Create(c.Request.Context(), c.Param("projectId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "risk created", item)
}

func (h *Handler) List(c *gin.Context) {
	filter := ListFilter{
		Kind:       utils.ParseStringPtr(c.Query("kind")),
		Severity:   utils.ParseStringPtr(c.Query("severity")),
		Status:     utils.ParseStringPtr(c.Query("status")),
		ActiveOnly: strings.EqualFold(c.Query("active_only"), "true"),
	}

	p := pagination.FromGin(c)
	items, meta, err := h.svc.List(c.Request.Context(), c.Param("projectId"), filter, p)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, "ok", items, meta)
}

func (h *Handler) GetByID(c *gin.Context) {
	detail, err := h.svc.GetByID(c.Request.Context(), c.Param("projectId"), c.Param("riskId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", detail)
}

func (h *Handler) Update(c *gin.Context) {
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	item, err := h.svc.Update(c.Request.Context(), c.Param("projectId"), c.Param("riskId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "risk updated", item)
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("projectId"), c.Param("riskId")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

func (h *Handler) UpsertImpact(c *gin.Context) {
	var req UpsertImpactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	imp, err := h.svc.UpsertImpact(c.Request.Context(), c.Param("projectId"), c.Param("riskId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "activity impact saved", imp)
}

func (h *Handler) ListImpacts(c *gin.Context) {
	items, err := h.svc.ListImpacts(c.Request.Context(), c.Param("projectId"), c.Param("riskId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", items)
}

func (h *Handler) DeleteImpact(c *gin.Context) {
	if err := h.svc.DeleteImpact(c.Request.Context(), c.Param("projectId"), c.Param("riskId"), c.Param("activityCode")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

func (h *Handler) AddHistory(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req AddHistoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	entry, err := h.svc.AddHistory(c.Request.Context(), c.Param("projectId"), c.Param("riskId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "history entry added", entry)
}

func (h *Handler) ListHistory(c *gin.Context) {
	items, err := h.svc.ListHistory(c.Request.Context(), c.Param("projectId"), c.Param("riskId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", items)
}

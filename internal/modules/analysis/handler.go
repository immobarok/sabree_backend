package analysis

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

func (h *Handler) CreateThread(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req CreateThreadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	detail, err := h.svc.CreateThread(c.Request.Context(), c.Param("projectId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "analysis thread created", detail)
}

func (h *Handler) ListThreads(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	mine := strings.EqualFold(c.Query("mine"), "true")
	p := pagination.FromGin(c)

	items, meta, err := h.svc.ListThreads(c.Request.Context(), c.Param("projectId"), mine, p, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, "ok", items, meta)
}

func (h *Handler) GetThread(c *gin.Context) {
	detail, err := h.svc.GetThread(c.Request.Context(), c.Param("projectId"), c.Param("threadId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", detail)
}

func (h *Handler) AddMessage(c *gin.Context) {
	var req CreateMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	msg, err := h.svc.AddMessage(c.Request.Context(), c.Param("projectId"), c.Param("threadId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "message added", msg)
}

func (h *Handler) DeleteThread(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	if err := h.svc.DeleteThread(c.Request.Context(), c.Param("projectId"), c.Param("threadId"), actor, middleware.ProjectRole(c)); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

func (h *Handler) CreatePlannerRequest(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req CreatePlannerRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	pr, err := h.svc.CreatePlannerRequest(c.Request.Context(), c.Param("projectId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "planner request submitted", pr)
}

func (h *Handler) ListPlannerRequests(c *gin.Context) {
	status := utils.ParseStringPtr(c.Query("status"))
	p := pagination.FromGin(c)

	items, meta, err := h.svc.ListPlannerRequests(c.Request.Context(), c.Param("projectId"), status, p)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, "ok", items, meta)
}

func (h *Handler) GetPlannerRequest(c *gin.Context) {
	pr, err := h.svc.GetPlannerRequest(c.Request.Context(), c.Param("projectId"), c.Param("requestId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", pr)
}

func (h *Handler) UpdatePlannerRequest(c *gin.Context) {
	var req UpdatePlannerRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	pr, err := h.svc.UpdatePlannerRequest(c.Request.Context(), c.Param("projectId"), c.Param("requestId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "planner request updated", pr)
}

func (h *Handler) DeletePlannerRequest(c *gin.Context) {
	if err := h.svc.DeletePlannerRequest(c.Request.Context(), c.Param("projectId"), c.Param("requestId")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

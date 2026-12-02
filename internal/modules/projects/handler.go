package projects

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

	project, err := h.svc.Create(c.Request.Context(), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "project created", project)
}

func (h *Handler) List(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	orgID := utils.ParseStringPtr(c.Query("organization_id"))
	includeArchived := strings.EqualFold(c.Query("include_archived"), "true")

	p := pagination.FromGin(c)
	items, meta, err := h.svc.List(c.Request.Context(), orgID, includeArchived, p, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, "ok", items, meta)
}

func (h *Handler) GetByID(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	project, err := h.svc.GetByID(c.Request.Context(), c.Param("projectId"), actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", project)
}

func (h *Handler) Update(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	project, err := h.svc.Update(c.Request.Context(), c.Param("projectId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "project updated", project)
}

func (h *Handler) Delete(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	if err := h.svc.Delete(c.Request.Context(), c.Param("projectId"), actor); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

func (h *Handler) ListMembers(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	status := utils.ParseStringPtr(c.Query("status"))

	members, err := h.svc.ListMembers(c.Request.Context(), c.Param("projectId"), status, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", members)
}

func (h *Handler) UpdateMember(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req UpdateMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	member, err := h.svc.UpdateMember(c.Request.Context(), c.Param("projectId"), c.Param("userId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "member updated", member)
}

func (h *Handler) GetNotificationPrefs(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	prefs, err := h.svc.GetNotificationPrefs(c.Request.Context(), c.Param("projectId"), actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", prefs)
}

func (h *Handler) UpdateNotificationPrefs(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req UpdateNotificationPrefsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	prefs, err := h.svc.UpdateNotificationPrefs(c.Request.Context(), c.Param("projectId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "notification preferences updated", prefs)
}

func (h *Handler) GetAIUsage(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	summary, err := h.svc.GetAIUsage(c.Request.Context(), c.Param("projectId"), actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", summary)
}

func (h *Handler) GetDashboard(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	dash, err := h.svc.GetDashboard(c.Request.Context(), c.Param("projectId"), actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", dash)
}

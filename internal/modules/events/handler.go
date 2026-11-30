package events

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

	ev, err := h.svc.Create(c.Request.Context(), c.Param("projectId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "event created", ev)
}

func (h *Handler) List(c *gin.Context) {
	filter := ListFilter{
		Status:   utils.ParseStringPtr(c.Query("status")),
		Category: utils.ParseStringPtr(c.Query("category")),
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
	detail, err := h.svc.GetByID(c.Request.Context(), c.Param("projectId"), c.Param("eventId"))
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

	ev, err := h.svc.Update(c.Request.Context(), c.Param("projectId"), c.Param("eventId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "event updated", ev)
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("projectId"), c.Param("eventId")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

func (h *Handler) AddChronology(c *gin.Context) {
	var req AddChronologyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	entry, err := h.svc.AddChronology(c.Request.Context(), c.Param("projectId"), c.Param("eventId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "chronology entry added", entry)
}

func (h *Handler) ListChronology(c *gin.Context) {
	items, err := h.svc.ListChronology(c.Request.Context(), c.Param("projectId"), c.Param("eventId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", items)
}

func (h *Handler) LinkActivity(c *gin.Context) {
	var req LinkActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	link, err := h.svc.LinkActivity(c.Request.Context(), c.Param("projectId"), c.Param("eventId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "activity linked", link)
}

func (h *Handler) UnlinkActivity(c *gin.Context) {
	if err := h.svc.UnlinkActivity(c.Request.Context(), c.Param("projectId"), c.Param("eventId"), c.Param("activityCode")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

package scenarios

import (
	"strings"

	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/internal/shared/pagination"
	"sabree/internal/shared/response"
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

	var req CreateScenarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	detail, err := h.svc.Create(c.Request.Context(), c.Param("projectId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "scenario created", detail)
}

func (h *Handler) List(c *gin.Context) {
	savedOnly := strings.EqualFold(c.Query("saved_only"), "true")
	p := pagination.FromGin(c)

	items, meta, err := h.svc.List(c.Request.Context(), c.Param("projectId"), savedOnly, p)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, "ok", items, meta)
}

func (h *Handler) GetByID(c *gin.Context) {
	onlyMoved := strings.EqualFold(c.Query("only_moved"), "true")

	detail, err := h.svc.GetByID(c.Request.Context(), c.Param("projectId"), c.Param("scenarioId"), onlyMoved)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", detail)
}

func (h *Handler) Update(c *gin.Context) {
	var req UpdateScenarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	sc, err := h.svc.Update(c.Request.Context(), c.Param("projectId"), c.Param("scenarioId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "scenario updated", sc)
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("projectId"), c.Param("scenarioId")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

func (h *Handler) Simulate(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req SimulateScenarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	detail, err := h.svc.Simulate(c.Request.Context(), c.Param("projectId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "scenario simulated", detail)
}

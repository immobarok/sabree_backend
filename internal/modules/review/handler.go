package review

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
	var req CreateProposalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	detail, err := h.svc.Create(c.Request.Context(), c.Param("projectId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "review proposal created", detail)
}

func (h *Handler) List(c *gin.Context) {
	filter := ListFilter{
		Category:      utils.ParseStringPtr(c.Query("category")),
		ApprovalState: utils.ParseStringPtr(c.Query("approval_state")),
	}

	p := pagination.FromGin(c)
	items, meta, err := h.svc.List(c.Request.Context(), c.Param("projectId"), filter, p)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, "ok", items, meta)
}

func (h *Handler) Summary(c *gin.Context) {
	summary, err := h.svc.Summary(c.Request.Context(), c.Param("projectId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", summary)
}

func (h *Handler) GetByID(c *gin.Context) {
	detail, err := h.svc.GetByID(c.Request.Context(), c.Param("projectId"), c.Param("proposalId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", detail)
}

func (h *Handler) Decide(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req DecisionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	detail, err := h.svc.Decide(c.Request.Context(), c.Param("projectId"), c.Param("proposalId"), req, actor, c.ClientIP())
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "proposal decision saved", detail)
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("projectId"), c.Param("proposalId")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

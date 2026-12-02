package sabreai

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/internal/shared/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Classify(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req ClassifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	res, err := h.svc.Classify(c.Request.Context(), c.Param("projectId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "classified", res)
}

func (h *Handler) Ask(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req AskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	res, err := h.svc.Ask(c.Request.Context(), c.Param("projectId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", res)
}

func (h *Handler) RunCutoff(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req RunCutoffRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, err)
			return
		}
	}

	res, err := h.svc.RunCutoff(c.Request.Context(), c.Param("projectId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "cut-off review pack generated", res)
}

func (h *Handler) Transcribe(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req TranscribeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	res, err := h.svc.Transcribe(c.Request.Context(), c.Param("projectId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "audio transcribed", res)
}

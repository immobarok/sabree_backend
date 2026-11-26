package health

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/shared/response"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Check(c *gin.Context) {
	response.OK(c, "ok", gin.H{
		"status": "healthy",
	})
}

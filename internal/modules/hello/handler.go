package hello

import (
	"github.com/gin-gonic/gin"

	"sabree/internal/shared/response"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Hello(c *gin.Context) {
	response.OK(c, "hello from sabree", nil)
}

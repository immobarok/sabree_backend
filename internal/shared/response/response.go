package response

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"sabree/internal/shared/apperror"
	"sabree/internal/shared/logger"
	"sabree/internal/shared/pagination"
	"sabree/internal/shared/validator"
)

type Envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Meta    any    `json:"meta,omitempty"`
	Errors  any    `json:"errors,omitempty"`
}

func OK(c *gin.Context, message string, data any) {
	c.JSON(http.StatusOK, Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Created(c *gin.Context, message string, data any) {
	c.JSON(http.StatusCreated, Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func Paginated(c *gin.Context, message string, data any, meta pagination.Meta) {
	c.JSON(http.StatusOK, Envelope{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

func Fail(c *gin.Context, status int, message string, errs any) {
	c.AbortWithStatusJSON(status, Envelope{
		Success: false,
		Message: message,
		Errors:  errs,
	})
}

func Error(c *gin.Context, err error) {
	if fieldErrs := validator.FormatErrors(err); len(fieldErrs) > 0 {
		Fail(c, http.StatusUnprocessableEntity, "validation failed", fieldErrs)
		return
	}

	if appErr, ok := apperror.As(err); ok {
		if appErr.Code >= http.StatusInternalServerError {
			logger.FromContext(c.Request.Context()).Error("internal error", slog.Any("error", appErr))
		}
		Fail(c, appErr.Code, appErr.Message, appErr.Details)
		return
	}

	logger.FromContext(c.Request.Context()).Error("unhandled error", slog.Any("error", err))
	Fail(c, http.StatusInternalServerError, "internal server error", nil)
}

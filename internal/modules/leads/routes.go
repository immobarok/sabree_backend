package leads

import "github.com/gin-gonic/gin"

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/leads")
		group.POST("", h.Create)

		protected := group.Group("")
		protected.Use(authMW)
		protected.GET("", h.List)
		protected.PATCH("/:id", h.Update)
	}
}

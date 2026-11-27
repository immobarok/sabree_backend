package auth

import "github.com/gin-gonic/gin"

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/auth")
		group.POST("/login", h.Login)

		protected := group.Group("")
		protected.Use(authMW)
		protected.POST("/logout", h.Logout)
		protected.GET("/me", h.Me)
	}
}

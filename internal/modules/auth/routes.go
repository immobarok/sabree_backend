package auth

import "github.com/gin-gonic/gin"

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/auth")
		group.POST("/login", h.Login)
		group.POST("/accept-invite", h.AcceptInvite)
		group.POST("/forgot-password", h.ForgotPassword)
		group.POST("/reset-password", h.ResetPassword)

		protected := group.Group("")
		protected.Use(authMW)
		protected.POST("/logout", h.Logout)
		protected.GET("/me", h.Me)
		protected.POST("/invite", h.Invite)
	}
}

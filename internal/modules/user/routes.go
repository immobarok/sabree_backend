package user

import "github.com/gin-gonic/gin"

func (h *Handler) RegisterRoutes(authMW gin.HandlerFunc) func(rg *gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		group := rg.Group("/users")
		group.Use(authMW)

		group.GET("", h.List)
		group.GET("/me", h.GetMe)
		group.PATCH("/me", h.UpdateMe)
		group.PATCH("/me/password", h.ChangePassword)
	}
}

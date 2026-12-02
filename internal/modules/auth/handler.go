package auth

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/internal/shared/response"
)

type Handler struct {
	svc          *Service
	secureCookie bool
}

func NewHandler(svc *Service, secureCookie bool) *Handler {
	return &Handler{
		svc:          svc,
		secureCookie: secureCookie,
	}
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	res, err := h.svc.Login(c.Request.Context(), req, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		response.Error(c, err)
		return
	}

	maxAge := int(time.Until(res.ExpiresAt).Seconds())
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(middleware.SessionCookieName, res.Token, maxAge, "/", "", h.secureCookie, true)

	response.OK(c, "login successful", res)
}

func (h *Handler) Logout(c *gin.Context) {
	rawToken := middleware.CurrentToken(c)
	if err := h.svc.Logout(c.Request.Context(), rawToken); err != nil {
		response.Error(c, err)
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(middleware.SessionCookieName, "", -1, "/", "", h.secureCookie, true)

	response.OK(c, "logout successful", nil)
}

func (h *Handler) Me(c *gin.Context) {
	claims, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	response.OK(c, "ok", UserResponse{
		ID:           claims.UserID,
		Email:        claims.Email,
		FullName:     claims.FullName,
		JobTitle:     claims.JobTitle,
		AvatarURL:    claims.AvatarURL,
		IsSabreStaff: claims.IsSabreStaff,
	})
}

func (h *Handler) Invite(c *gin.Context) {
	claims, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req InviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	res, err := h.svc.Invite(c.Request.Context(), req, claims)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "invitation sent", res)
}

func (h *Handler) AcceptInvite(c *gin.Context) {
	var req AcceptInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	if err := h.svc.AcceptInvite(c.Request.Context(), req); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "account activated, you can now log in", nil)
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	if err := h.svc.ForgotPassword(c.Request.Context(), req); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "if an account exists for that email, a password reset link has been sent", nil)
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	if err := h.svc.ResetPassword(c.Request.Context(), req); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "password reset successful, please log in with your new password", nil)
}

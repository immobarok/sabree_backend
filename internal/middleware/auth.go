package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"

	"sabree/internal/shared/apperror"
	"sabree/internal/shared/response"
)

const (
	SessionCookieName = "sabre_session"
	authClaimsKey     = "auth_claims"
	rawTokenKey       = "auth_raw_token"
)

type AuthClaims struct {
	UserID       string
	Email        string
	FullName     string
	JobTitle     *string
	AvatarURL    *string
	IsSabreStaff bool
}

type TokenValidator func(ctx context.Context, rawToken string) (*AuthClaims, error)

func Auth(validate TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawToken := ExtractToken(c)
		if rawToken == "" {
			response.Error(c, apperror.Unauthorized("missing authentication token"))
			return
		}

		claims, err := validate(c.Request.Context(), rawToken)
		if err != nil {
			response.Error(c, err)
			return
		}

		c.Set(authClaimsKey, claims)
		c.Set(rawTokenKey, rawToken)
		c.Next()
	}
}

func ExtractToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		if token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer ")); token != "" {
			return token
		}
	}

	if cookie, err := c.Cookie(SessionCookieName); err == nil && strings.TrimSpace(cookie) != "" {
		return strings.TrimSpace(cookie)
	}

	return ""
}

func CurrentUser(c *gin.Context) (*AuthClaims, bool) {
	v, ok := c.Get(authClaimsKey)
	if !ok {
		return nil, false
	}
	claims, ok := v.(*AuthClaims)
	return claims, ok && claims != nil
}

func CurrentToken(c *gin.Context) string {
	v, _ := c.Get(rawTokenKey)
	token, _ := v.(string)
	return token
}

package middleware

import (
	"context"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"sabree/internal/shared/apperror"
	"sabree/internal/shared/response"
)

const projectRoleKey = "project_access_role"

type ProjectRoleResolver func(ctx context.Context, projectID, userID string) (role string, status string, ok bool, err error)

func RequireProjectAccess(resolve ProjectRoleResolver, allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ok := CurrentUser(c)
		if !ok {
			response.Error(c, apperror.Unauthorized("unauthorized"))
			return
		}

		projectID := c.Param("projectId")
		if _, err := uuid.Parse(projectID); err != nil {
			response.Error(c, apperror.BadRequest("invalid project id"))
			return
		}

		if actor.IsSabreStaff {
			c.Set(projectRoleKey, "sabre_staff")
			c.Next()
			return
		}

		role, status, exists, err := resolve(c.Request.Context(), projectID, actor.UserID)
		if err != nil {
			response.Error(c, apperror.Internal(err))
			return
		}
		if !exists || status != "active" {
			response.Error(c, apperror.Forbidden("access denied"))
			return
		}
		if len(allowedRoles) > 0 && !slices.Contains(allowedRoles, role) {
			response.Error(c, apperror.Forbidden("insufficient project permissions"))
			return
		}

		c.Set(projectRoleKey, role)
		c.Next()
	}
}

func ProjectRole(c *gin.Context) string {
	v, _ := c.Get(projectRoleKey)
	role, _ := v.(string)
	return role
}

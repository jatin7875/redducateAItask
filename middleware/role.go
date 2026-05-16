package middleware

import (
	"net/http"

	"auth-system/utils"

	"github.com/gin-gonic/gin"
)

// RoleMiddleware checks if the authenticated user has a specific role
func RoleMiddleware(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			utils.RespondWithError(c, http.StatusUnauthorized, "Unauthorized: Role missing from context")
			return
		}

		if roleStr, ok := role.(string); ok {
			if roleStr != requiredRole {
				utils.RespondWithError(c, http.StatusForbidden, "Forbidden: insufficient permissions")
				return
			}
		} else {
			utils.RespondWithError(c, http.StatusInternalServerError, "Internal Server Error: Invalid role format")
			return
		}

		c.Next()
	}
}

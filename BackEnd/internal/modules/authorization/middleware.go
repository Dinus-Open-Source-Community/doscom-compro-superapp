package authorization

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

const RoleIDContextKey = "role_id"

func RequirePermission(service *Service, permissionKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleID, ok := roleIDFromContext(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "role not found in request context",
				"error":   "unauthorized",
			})
			c.Abort()
			return
		}

		if err := service.Authorize(c.Request.Context(), roleID, permissionKey); err != nil {
			status := http.StatusInternalServerError
			message := "failed to authorize request"
			if errors.Is(err, ErrPermissionDenied) {
				status = http.StatusForbidden
				message = "you are not allowed to access this resource"
			}

			c.JSON(status, gin.H{
				"success": false,
				"message": message,
				"error":   err.Error(),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func roleIDFromContext(c *gin.Context) (int, bool) {
	value, exists := c.Get(RoleIDContextKey)
	if !exists {
		return 0, false
	}

	switch roleID := value.(type) {
	case int:
		return roleID, true
	case int64:
		return int(roleID), true
	case uint:
		return int(roleID), true
	default:
		return 0, false
	}
}

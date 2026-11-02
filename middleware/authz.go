package middleware

import (
	"net/http"
	"strconv"

	"github.com/binary141/rest-template/db"
	"github.com/gin-gonic/gin"
)

// CallerID returns the authenticated user's ID. It is set by SessionCheck.
func CallerID(c *gin.Context) (int64, bool) {
	v, ok := c.Get("userId")
	if !ok {
		return 0, false
	}
	id, ok := v.(int64)
	return id, ok
}

// RequireRole aborts with 403 unless the authenticated user holds the named role.
// Must be used after SessionCheck.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := CallerID(c)
		if !ok {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		has, err := db.UserHasRole(userID, role)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "could not check permissions"})
			return
		}
		if !has {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}

// RequireSelfOr aborts with 403 unless the path parameter `param` names the
// authenticated user, or the user holds the named role. Must be used after SessionCheck.
func RequireSelfOr(param, role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		callerID, ok := CallerID(c)
		if !ok {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		if targetID, err := strconv.ParseInt(c.Param(param), 10, 64); err == nil && targetID == callerID {
			c.Next()
			return
		}

		has, err := db.UserHasRole(callerID, role)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "could not check permissions"})
			return
		}
		if !has {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}

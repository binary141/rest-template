package middleware

import (
	"net/http"

	"github.com/binary141/rest-template/db"
	"github.com/gin-gonic/gin"
)

// IsAdmin reports whether the user on the current session is an admin. It must run after SessionCheck.
func IsAdmin(c *gin.Context) bool {
	user, err := db.GetUserByID(c.GetInt64("userId"))
	return err == nil && user.IsAdmin
}

// RequireAdmin aborts with 403 unless the user on the current session is an admin. It must run after SessionCheck.
func RequireAdmin(c *gin.Context) {
	if !IsAdmin(c) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admin access required"})
		return
	}
	c.Next()
}

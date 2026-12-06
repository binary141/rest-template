package middleware

import (
	"net/http"

	"github.com/binary141/rest-template/db"
	"github.com/binary141/rest-template/httperror"
	"github.com/gin-gonic/gin"
)

// userPath binds the {userId} path parameter.
type userPath struct {
	UserID int64 `uri:"userId" binding:"gt=0"`
}

// CallerID returns the authenticated user's ID. It is set by SessionCheck.
func CallerID(c *gin.Context) (int64, bool) {
	v, ok := c.Get(ctxUserID)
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
			httperror.HandleError(c, "unauthorized", http.StatusUnauthorized)
			return
		}

		has, err := db.UserHasRole(c.Request.Context(), userID, role)
		if err != nil {
			httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
			return
		}
		if !has {
			httperror.HandleError(c, "forbidden", http.StatusForbidden)
			return
		}
		c.Next()
	}
}

// RequireSelfOr aborts with 403 unless the {userId} path parameter names the
// authenticated user, or the user holds the named role. Must be used after SessionCheck.
func RequireSelfOr(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		callerID, ok := CallerID(c)
		if !ok {
			httperror.HandleError(c, "unauthorized", http.StatusUnauthorized)
			return
		}

		// A malformed {userId} fails the match and falls through to the role check.
		var path userPath
		if err := c.ShouldBindUri(&path); err == nil && path.UserID == callerID {
			c.Next()
			return
		}

		has, err := db.UserHasRole(c.Request.Context(), callerID, role)
		if err != nil {
			httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
			return
		}
		if !has {
			httperror.HandleError(c, "forbidden", http.StatusForbidden)
			return
		}
		c.Next()
	}
}

package middleware

import (
	"net/http"
	"strings"

	"github.com/binary141/rest-template/db"
	"github.com/binary141/rest-template/httperror"
	"github.com/gin-gonic/gin"
)

// SessionCheck validates the Authorization: Token <token> header and extends the session TTL.
func SessionCheck(c *gin.Context) {
	h := c.GetHeader("Authorization")
	if h == "" {
		httperror.HandleError(c, "unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.SplitN(h, "Token ", 2)
	if len(parts) != 2 || parts[1] == "" {
		httperror.HandleError(c, "unauthorized", http.StatusUnauthorized)
		return
	}

	session, valid := db.IsValidSession(parts[1])
	if !valid {
		httperror.HandleError(c, "unauthorized", http.StatusUnauthorized)
		return
	}

	if err := db.ExtendSession(session.ID); err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}

	c.Set("sessionToken", parts[1])
	c.Set("userId", session.UserID)
	c.Next()
}

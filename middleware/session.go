package middleware

import (
	"net/http"
	"strings"

	"github.com/binary141/rest-template/db"
	"github.com/binary141/rest-template/httperror"
	"github.com/gin-gonic/gin"
)

// Context keys set by SessionCheck. Read them with CallerID and SessionToken.
const (
	ctxUserID       = "userId"
	ctxSessionToken = "sessionToken"
)

// tokenScheme is the Authorization header prefix, as in "Token <token>".
const tokenScheme = "Token "

// SessionToken returns the raw token of the current session. It is set by SessionCheck.
func SessionToken(c *gin.Context) (string, bool) {
	v, ok := c.Get(ctxSessionToken)
	if !ok {
		return "", false
	}
	token, ok := v.(string)
	return token, ok
}

// SessionCheck validates the Authorization: Token <token> header and extends the session TTL.
func SessionCheck(c *gin.Context) {
	token, ok := strings.CutPrefix(c.GetHeader("Authorization"), tokenScheme)
	if !ok || token == "" {
		httperror.HandleError(c, "unauthorized", http.StatusUnauthorized)
		return
	}

	session, valid, err := db.IsValidSession(c.Request.Context(), token)
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	if !valid {
		httperror.HandleError(c, "unauthorized", http.StatusUnauthorized)
		return
	}

	if err := db.ExtendSession(c.Request.Context(), session.ID); err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}

	c.Set(ctxSessionToken, token)
	c.Set(ctxUserID, session.UserID)
	c.Next()
}

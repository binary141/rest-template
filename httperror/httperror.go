// Package httperror writes JSON error responses and logs them consistently.
package httperror

import (
	"net/http"
	"os"

	"github.com/binary141/rest-template/logger"
	"github.com/gin-gonic/gin"
)

// HandleError aborts the request with the given status and logs the error.
//
//   - 4xx responses get a JSON body of {"error": msg}.
//   - 5xx responses get no body. msg is logged but never sent to the client,
//     since it may contain internal details such as database errors.
//
// 5xx responses are always logged at error level. With APP_ENV=debug, 4xx
// responses are logged at warn level too.
func HandleError(c *gin.Context, msg string, status int) {
	if status >= http.StatusInternalServerError {
		c.AbortWithStatus(status)
		logger.Errorf("request failed: %s %s: %d %s", c.Request.Method, c.Request.URL.Path, status, msg)
		return
	}

	c.AbortWithStatusJSON(status, gin.H{"error": msg})
	if os.Getenv("APP_ENV") == "debug" {
		logger.Warnf("request rejected: %s %s: %d %s", c.Request.Method, c.Request.URL.Path, status, msg)
	}
}

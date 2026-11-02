package middleware

import (
	"time"

	"github.com/binary141/rest-template/logger"
	"github.com/gin-gonic/gin"
)

// RequestLogger logs each request as a structured line once it completes.
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Infof("request: %s %s %d %dms from %s",
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			time.Since(start).Milliseconds(),
			c.ClientIP(),
		)
	}
}

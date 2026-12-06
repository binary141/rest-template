package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// maxRequestBodyBytes caps request bodies. Every body the API accepts is a small JSON
// object, so 1 MiB is generous and still bounds the memory one request can use.
const maxRequestBodyBytes = 1 << 20

// BodyLimit caps the request body at maxRequestBodyBytes. A read past the cap fails with
// *http.MaxBytesError, which the JSON binder reports as a bad request.
func BodyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBodyBytes)
		c.Next()
	}
}

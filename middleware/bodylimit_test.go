package middleware

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBodyLimitRejectsOversizedBody(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	var readErr error
	engine := gin.New()
	engine.POST("/", BodyLimit(), func(c *gin.Context) {
		_, readErr = io.Copy(io.Discard, c.Request.Body)
		c.Status(http.StatusOK)
	})

	body := strings.Repeat("a", maxRequestBodyBytes+1)
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	engine.ServeHTTP(httptest.NewRecorder(), req)

	var tooLarge *http.MaxBytesError
	if !errors.As(readErr, &tooLarge) {
		t.Fatalf("read error = %v, want *http.MaxBytesError", readErr)
	}
}

func TestBodyLimitAllowsBodyAtLimit(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	var readErr error
	engine := gin.New()
	engine.POST("/", BodyLimit(), func(c *gin.Context) {
		_, readErr = io.Copy(io.Discard, c.Request.Body)
		c.Status(http.StatusOK)
	})

	body := strings.Repeat("a", maxRequestBodyBytes)
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	engine.ServeHTTP(httptest.NewRecorder(), req)

	if readErr != nil {
		t.Fatalf("read error = %v, want nil", readErr)
	}
}

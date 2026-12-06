package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// These cases are rejected while parsing the header, before any database call.
func TestSessionCheckRejectsMalformedAuthorization(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	cases := map[string]string{
		"missing header":      "",
		"empty token":         "Token ",
		"wrong scheme":        "Bearer abc123",
		"scheme not at start": "Foo Token abc123",
		"lowercase scheme":    "token abc123",
	}

	for name, header := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := httptest.NewRecorder()
			engine := gin.New()
			engine.GET("/", SessionCheck, func(c *gin.Context) { c.Status(http.StatusOK) })

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if header != "" {
				req.Header.Set("Authorization", header)
			}
			engine.ServeHTTP(w, req)

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", w.Code)
			}
		})
	}
}

package httperror

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/login", nil)
	return c, w
}

func TestClientErrorHasJSONBody(t *testing.T) {
	c, w := newContext()
	HandleError(c, "invalid credentials", http.StatusUnauthorized)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	if body := w.Body.String(); body != `{"error":"invalid credentials"}` {
		t.Fatalf("body = %q, want the error JSON", body)
	}
	if !c.IsAborted() {
		t.Fatal("request not aborted")
	}
}

func TestServerErrorHasNoBody(t *testing.T) {
	c, w := newContext()
	HandleError(c, "pq: relation \"users\" does not exist", http.StatusInternalServerError)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	if body := w.Body.String(); body != "" {
		t.Fatalf("body = %q, want empty", body)
	}
	if strings.Contains(w.Body.String(), "relation") {
		t.Fatal("internal error message leaked to client")
	}
	if !c.IsAborted() {
		t.Fatal("request not aborted")
	}
}

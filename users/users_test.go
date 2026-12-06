package users

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// serve runs one request through a router with a single route. Every case here is
// rejected by input validation, so none of them reach the database.
func serve(t *testing.T, method, route, path, body string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Handle(method, route, handler)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(w, req)
	return w
}

func TestLoginRejectsMissingFields(t *testing.T) {
	t.Parallel()
	w := serve(t, http.MethodPost, "/login", "/login", `{"email":""}`, Login)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestCreateUserRejectsInvalidInput(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"malformed email":  `{"email":"not-an-email","password":"pw"}`,
		"missing password": `{"email":"a@example.com"}`,
		"password over 72": `{"email":"a@example.com","password":"` + strings.Repeat("a", maxPasswordBytes+1) + `"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := serve(t, http.MethodPost, "/users", "/users", body, CreateUser)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", w.Code)
			}
		})
	}
}

func TestUpdateUserRejectsInvalidID(t *testing.T) {
	t.Parallel()
	w := serve(t, http.MethodPatch, "/users/:userId", "/users/abc",
		`{"email":"a@example.com"}`, UpdateUser)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

package roles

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

func TestRoleRequestsRejectInvalidInput(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		method, route, path, body string
		handler                   gin.HandlerFunc
	}{
		"create blank name":      {http.MethodPost, "/roles", "/roles", `{"name":"   "}`, CreateRole},
		"create missing name":    {http.MethodPost, "/roles", "/roles", `{"description":"x"}`, CreateRole},
		"update non-numeric id":  {http.MethodPatch, "/roles/:roleId", "/roles/abc", `{"name":"ops"}`, UpdateRole},
		"update zero id":         {http.MethodPatch, "/roles/:roleId", "/roles/0", `{"name":"ops"}`, UpdateRole},
		"delete non-numeric id":  {http.MethodDelete, "/roles/:roleId", "/roles/abc", ``, DeleteRole},
		"user roles bad user id": {http.MethodGet, "/users/:userId/roles", "/users/abc/roles", ``, GetUserRoles},
		"assign zero role id":    {http.MethodPost, "/users/:userId/roles", "/users/5/roles", `{"roleId":0}`, AssignRole},
		"remove bad role id":     {http.MethodDelete, "/users/:userId/roles/:roleId", "/users/5/roles/abc", ``, RemoveRole},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := serve(t, tc.method, tc.route, tc.path, tc.body, tc.handler)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", w.Code)
			}
		})
	}
}

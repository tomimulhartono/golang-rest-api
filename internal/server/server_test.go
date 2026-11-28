package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func do(r http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func init() { gin.SetMode(gin.TestMode) }

func TestWriteRoutesRequireValidToken(t *testing.T) {
	r := NewRouter(nil, "s3cret-token")
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/products"},
		{http.MethodPut, "/api/products/1"},
		{http.MethodDelete, "/api/products/1"},
	} {
		for _, tok := range []string{"", "wrong"} {
			if w := do(r, tc.method, tc.path, `{"product_name":"x"}`, tok); w.Code != http.StatusUnauthorized {
				t.Errorf("%s %s token=%q: got %d, want 401", tc.method, tc.path, tok, w.Code)
			}
		}
	}
}

func TestWritesDisabledWhenNoTokenConfigured(t *testing.T) {
	r := NewRouter(nil, "")
	if w := do(r, http.MethodDelete, "/api/products/1", "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401 when API_TOKEN is unset", w.Code)
	}
}

func TestCreateRejectsOverlongName(t *testing.T) {
	r := NewRouter(nil, "tok")
	body := `{"product_name":"` + strings.Repeat("a", 301) + `"}`
	if w := do(r, http.MethodPost, "/api/products", body, "tok"); w.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", w.Code)
	}
}

func TestRejectsOversizedBody(t *testing.T) {
	r := NewRouter(nil, "tok")
	body := `{"product_name":"a","description":"` + strings.Repeat("a", 2<<20) + `"}`
	if w := do(r, http.MethodPost, "/api/products", body, "tok"); w.Code != http.StatusBadRequest && w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("got %d, want 400/413", w.Code)
	}
}

func TestShowRejectsNonNumericID(t *testing.T) {
	r := NewRouter(nil, "tok")
	if w := do(r, http.MethodGet, "/api/products/1%20OR%201=1", "", ""); w.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", w.Code)
	}
}

package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"trading-barang-vercel/backend/router"

	"github.com/gin-gonic/gin"
)

func TestRestoreRewrittenPath_PreservesPathAndQueryParams(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodGet,
		"/api/index?__path=/api/partners&type=client&status=active",
		nil,
	)

	restoreRewrittenPath(req)

	if req.URL.Path != "/api/partners" {
		t.Fatalf("expected path /api/partners, got %q", req.URL.Path)
	}
	if req.URL.Query().Get("__path") != "" {
		t.Fatalf("expected __path to be removed from query string, got %q", req.URL.RawQuery)
	}
	if req.URL.Query().Get("type") != "client" {
		t.Fatalf("expected type=client to be preserved, got %q", req.URL.Query().Get("type"))
	}
	if req.URL.Query().Get("status") != "active" {
		t.Fatalf("expected status=active to be preserved, got %q", req.URL.Query().Get("status"))
	}
}

func TestRestoreRewrittenPath_PingRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := router.BuildEngine()

	req := httptest.NewRequest(http.MethodGet, "/api/index?__path=/ping", nil)
	restoreRewrittenPath(req)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200 for /ping, got %d (body: %s)", rec.Code, rec.Body.String())
	}
}

func TestRestoreRewrittenPath_ProtectedRouteRequiresAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := router.BuildEngine()

	req := httptest.NewRequest(http.MethodGet, "/api/index?__path=/api/products&status=active", nil)
	restoreRewrittenPath(req)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401 without bearer token, got %d (body: %s)", rec.Code, rec.Body.String())
	}
}

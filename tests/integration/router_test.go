package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"sabree/internal/modules/health"
	"sabree/internal/modules/hello"
	"sabree/internal/server"
)

func TestPublicRoutes(t *testing.T) {
	r := server.NewRouter(gin.TestMode)
	healthHandler := health.NewHandler(nil)
	helloHandler := hello.NewHandler()

	r.V1(
		healthHandler.RegisterRoutes,
		helloHandler.RegisterRoutes,
	)

	t.Run("health returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		rec := httptest.NewRecorder()
		r.Engine().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}

		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if body["success"] != true {
			t.Fatalf("expected success=true, got %v", body["success"])
		}
	})

	t.Run("hello returns message", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/hello", nil)
		rec := httptest.NewRecorder()
		r.Engine().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("unknown route returns 404 envelope", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/does-not-exist", nil)
		rec := httptest.NewRecorder()
		r.Engine().ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
	})
}

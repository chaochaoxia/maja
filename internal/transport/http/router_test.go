package http

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestHealthRoute(t *testing.T) {
    router := NewRouter(nil)
    req := httptest.NewRequest(http.MethodGet, "/health", nil)
    rec := httptest.NewRecorder()

    router.ServeHTTP(rec, req)

    if rec.Code != http.StatusOK {
        t.Fatalf("expected 200, got %d", rec.Code)
    }
    if rec.Body.String() != "ok" {
        t.Fatalf("expected ok, got %q", rec.Body.String())
    }
}

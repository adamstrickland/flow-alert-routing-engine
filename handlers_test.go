package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func makeRequest(t *testing.T, handler http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	return rr
}

func assertNotImplemented(t *testing.T, rr *httptest.ResponseRecorder) {
	t.Helper()
	if rr.Code != http.StatusNotImplemented {
		t.Errorf("expected status %d, got %d", http.StatusNotImplemented, rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", ct)
	}
	var body map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if body["error"] != "not implemented" {
		t.Errorf("expected error 'not implemented', got %q", body["error"])
	}
}

func TestPostRoutes(t *testing.T) {
	rr := makeRequest(t, newRouter(), http.MethodPost, "/routes")
	assertNotImplemented(t, rr)
}

func TestGetRoutes(t *testing.T) {
	rr := makeRequest(t, newRouter(), http.MethodGet, "/routes")
	assertNotImplemented(t, rr)
}

func TestDeleteRoute(t *testing.T) {
	rr := makeRequest(t, newRouter(), http.MethodDelete, "/routes/123")
	assertNotImplemented(t, rr)
}

func TestPostAlerts(t *testing.T) {
	rr := makeRequest(t, newRouter(), http.MethodPost, "/alerts")
	assertNotImplemented(t, rr)
}

func TestGetAlert(t *testing.T) {
	rr := makeRequest(t, newRouter(), http.MethodGet, "/alerts/456")
	assertNotImplemented(t, rr)
}

func TestGetAlerts(t *testing.T) {
	rr := makeRequest(t, newRouter(), http.MethodGet, "/alerts")
	assertNotImplemented(t, rr)
}

func TestGetStats(t *testing.T) {
	rr := makeRequest(t, newRouter(), http.MethodGet, "/stats")
	assertNotImplemented(t, rr)
}

func TestPostTest(t *testing.T) {
	rr := makeRequest(t, newRouter(), http.MethodPost, "/test")
	assertNotImplemented(t, rr)
}

func TestPostReset(t *testing.T) {
	rr := makeRequest(t, newRouter(), http.MethodPost, "/reset")
	assertNotImplemented(t, rr)
}

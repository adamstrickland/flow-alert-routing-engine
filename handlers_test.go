package main

import (
	"bytes"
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

func makeRequestWithBody(t *testing.T, handler http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to marshal request body: %v", err)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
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

func testRouter() http.Handler {
	return newRouter(NewRouteStore(), NewAlertStore(), stubMatchFunc)
}

func sampleRoute(id string) Route {
	return Route{
		ID: id,
		Conditions: Conditions{
			Severity: []string{"critical"},
			Group:    []string{"backend"},
		},
		Target: Target{
			Type:    "slack",
			Channel: "#oncall",
		},
		Priority: 10,
	}
}

// --- Route CRUD tests ---

func TestPostRoutes_Create(t *testing.T) {
	router := testRouter()
	route := sampleRoute("route-1")

	rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rr.Code)
	}

	var resp createRouteResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.ID != "route-1" {
		t.Errorf("expected id 'route-1', got %q", resp.ID)
	}
	if !resp.Created {
		t.Error("expected created to be true")
	}
}

func TestPostRoutes_Replace(t *testing.T) {
	router := testRouter()
	route := sampleRoute("route-1")

	// Create
	makeRequestWithBody(t, router, http.MethodPost, "/routes", route)

	// Replace
	route.Priority = 20
	rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rr.Code)
	}

	var resp createRouteResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.ID != "route-1" {
		t.Errorf("expected id 'route-1', got %q", resp.ID)
	}
	if resp.Created {
		t.Error("expected created to be false on replace")
	}
}

func TestGetRoutes_Empty(t *testing.T) {
	rr := makeRequest(t, testRouter(), http.MethodGet, "/routes")

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp listRoutesResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp.Routes) != 0 {
		t.Errorf("expected 0 routes, got %d", len(resp.Routes))
	}
}

func TestGetRoutes_WithRoutes(t *testing.T) {
	router := testRouter()
	makeRequestWithBody(t, router, http.MethodPost, "/routes", sampleRoute("route-1"))
	makeRequestWithBody(t, router, http.MethodPost, "/routes", sampleRoute("route-2"))

	rr := makeRequest(t, router, http.MethodGet, "/routes")

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp listRoutesResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp.Routes) != 2 {
		t.Errorf("expected 2 routes, got %d", len(resp.Routes))
	}
}

func TestDeleteRoute_Success(t *testing.T) {
	router := testRouter()
	makeRequestWithBody(t, router, http.MethodPost, "/routes", sampleRoute("route-1"))

	rr := makeRequest(t, router, http.MethodDelete, "/routes/route-1")

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp deleteRouteResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.ID != "route-1" {
		t.Errorf("expected id 'route-1', got %q", resp.ID)
	}
	if !resp.Deleted {
		t.Error("expected deleted to be true")
	}
}

func TestDeleteRoute_NotFound(t *testing.T) {
	rr := makeRequest(t, testRouter(), http.MethodDelete, "/routes/nonexistent")

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rr.Code)
	}

	var resp errorResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error != "route not found" {
		t.Errorf("expected error 'route not found', got %q", resp.Error)
	}
}

// --- Non-route endpoints (still 501) ---

func TestPostAlerts(t *testing.T) {
	rr := makeRequest(t, testRouter(), http.MethodPost, "/alerts")
	assertNotImplemented(t, rr)
}

func TestGetAlert(t *testing.T) {
	rr := makeRequest(t, testRouter(), http.MethodGet, "/alerts/456")
	assertNotImplemented(t, rr)
}

func TestGetAlerts(t *testing.T) {
	rr := makeRequest(t, testRouter(), http.MethodGet, "/alerts")
	assertNotImplemented(t, rr)
}

func TestGetStats(t *testing.T) {
	rr := makeRequest(t, testRouter(), http.MethodGet, "/stats")
	assertNotImplemented(t, rr)
}

func TestPostTest(t *testing.T) {
	rr := makeRequest(t, testRouter(), http.MethodPost, "/test")
	assertNotImplemented(t, rr)
}

func TestPostReset(t *testing.T) {
	rr := makeRequest(t, testRouter(), http.MethodPost, "/reset")
	assertNotImplemented(t, rr)
}

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestCreateAlert_Matched(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()
	routeStore.Put(sampleRoute("route-1"))

	matchFn := func(alert Alert, routes []Route) MatchResult {
		return MatchResult{
			RoutedTo: &RoutedTarget{
				RouteID: "route-1",
				Target:  routes[0].Target,
			},
			Suppressed:    false,
			MatchedRoutes: []string{"route-1", "route-3"},
			EvaluationDetails: EvaluationDetails{
				TotalRoutesEvaluated: 5,
				RoutesMatched:        2,
				RoutesNotMatched:     3,
				SuppressionApplied:   false,
			},
		}
	}

	mux := newRouter(routeStore, alertStore, matchFn)
	body := Alert{
		ID: "alert-1", Severity: "critical", Service: "payment-api",
		Group: "backend", Timestamp: "2026-03-25T14:30:00Z",
	}
	rr := makeRequestWithBody(t, mux, "POST", "/alerts", body)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp alertResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.AlertID != "alert-1" {
		t.Fatalf("expected alert_id alert-1, got %s", resp.AlertID)
	}
	if resp.RoutedTo == nil || resp.RoutedTo.RouteID != "route-1" {
		t.Fatal("expected routed_to route-1")
	}
	if resp.Suppressed {
		t.Fatal("expected suppressed false")
	}
	if len(resp.MatchedRoutes) != 2 {
		t.Fatalf("expected 2 matched routes, got %d", len(resp.MatchedRoutes))
	}
}

func TestCreateAlert_Suppressed(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()

	matchFn := func(alert Alert, routes []Route) MatchResult {
		return MatchResult{
			RoutedTo: &RoutedTarget{
				RouteID: "route-1",
				Target:  Target{Type: "slack", Channel: "#backend-oncall"},
			},
			Suppressed:        true,
			SuppressionReason: "Alert for service 'payment-api' on route 'route-1' suppressed until 2026-03-25T14:35:00Z",
			MatchedRoutes:     []string{"route-1"},
			EvaluationDetails: EvaluationDetails{
				TotalRoutesEvaluated: 5,
				RoutesMatched:        1,
				RoutesNotMatched:     4,
				SuppressionApplied:   true,
			},
		}
	}

	mux := newRouter(routeStore, alertStore, matchFn)
	body := Alert{
		ID: "alert-1", Severity: "critical", Service: "payment-api",
		Group: "backend", Timestamp: "2026-03-25T14:30:00Z",
	}
	rr := makeRequestWithBody(t, mux, "POST", "/alerts", body)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp alertResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if !resp.Suppressed {
		t.Fatal("expected suppressed true")
	}
	if resp.SuppressionReason == "" {
		t.Fatal("expected suppression_reason to be set")
	}
	if !resp.EvaluationDetails.SuppressionApplied {
		t.Fatal("expected suppression_applied true")
	}
}

func TestCreateAlert_Unrouted(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()

	matchFn := func(alert Alert, routes []Route) MatchResult {
		return MatchResult{
			RoutedTo:      nil,
			Suppressed:    false,
			MatchedRoutes: []string{},
			EvaluationDetails: EvaluationDetails{
				TotalRoutesEvaluated: 5,
				RoutesMatched:        0,
				RoutesNotMatched:     5,
				SuppressionApplied:   false,
			},
		}
	}

	mux := newRouter(routeStore, alertStore, matchFn)
	body := Alert{
		ID: "alert-1", Severity: "critical", Service: "payment-api",
		Group: "backend", Timestamp: "2026-03-25T14:30:00Z",
	}
	rr := makeRequestWithBody(t, mux, "POST", "/alerts", body)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp alertResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.RoutedTo != nil {
		t.Fatal("expected routed_to nil")
	}
	if resp.Suppressed {
		t.Fatal("expected suppressed false")
	}
	if len(resp.MatchedRoutes) != 0 {
		t.Fatalf("expected 0 matched routes, got %d", len(resp.MatchedRoutes))
	}
}

func TestCreateAlert_InvalidJSON(t *testing.T) {
	mux := testRouter()
	req := httptest.NewRequest("POST", "/alerts", strings.NewReader("{bad json"))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestGetAlert_Found(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()

	matchFn := func(alert Alert, routes []Route) MatchResult {
		return MatchResult{
			RoutedTo:      nil,
			Suppressed:    false,
			MatchedRoutes: []string{},
			EvaluationDetails: EvaluationDetails{
				TotalRoutesEvaluated: 0,
				RoutesMatched:        0,
				RoutesNotMatched:     0,
				SuppressionApplied:   false,
			},
		}
	}

	mux := newRouter(routeStore, alertStore, matchFn)

	body := Alert{
		ID: "alert-1", Severity: "critical", Service: "payment-api",
		Group: "backend", Timestamp: "2026-03-25T14:30:00Z",
	}
	makeRequestWithBody(t, mux, "POST", "/alerts", body)

	rr := makeRequest(t, mux, "GET", "/alerts/alert-1")

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp alertResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.AlertID != "alert-1" {
		t.Fatalf("expected alert_id alert-1, got %s", resp.AlertID)
	}
}

func TestGetAlert_NotFound(t *testing.T) {
	mux := testRouter()
	rr := makeRequest(t, mux, "GET", "/alerts/nonexistent")

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}

	var resp errorResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Error != "alert not found" {
		t.Fatalf("expected 'alert not found', got %s", resp.Error)
	}
}

func TestGetAlerts(t *testing.T) {
	rr := makeRequest(t, testRouter(), http.MethodGet, "/alerts")
	assertNotImplemented(t, rr)
}

func TestGetStats(t *testing.T) {
	rr := makeRequest(t, testRouter(), http.MethodGet, "/stats")
	assertNotImplemented(t, rr)
}

func TestTestAlert_Matched(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()
	routeStore.Put(sampleRoute("route-1"))

	matchFn := func(alert Alert, routes []Route) MatchResult {
		return MatchResult{
			RoutedTo: &RoutedTarget{
				RouteID: "route-1",
				Target:  routes[0].Target,
			},
			Suppressed:    false,
			MatchedRoutes: []string{"route-1"},
			EvaluationDetails: EvaluationDetails{
				TotalRoutesEvaluated: 1,
				RoutesMatched:        1,
				RoutesNotMatched:     0,
				SuppressionApplied:   false,
			},
		}
	}

	mux := newRouter(routeStore, alertStore, matchFn)
	body := Alert{
		ID: "alert-1", Severity: "critical", Service: "payment-api",
		Group: "backend", Timestamp: "2026-03-25T14:30:00Z",
	}
	rr := makeRequestWithBody(t, mux, "POST", "/test", body)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp alertResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.AlertID != "alert-1" {
		t.Fatalf("expected alert_id alert-1, got %s", resp.AlertID)
	}
	if resp.RoutedTo == nil || resp.RoutedTo.RouteID != "route-1" {
		t.Fatal("expected routed_to route-1")
	}
	if resp.Suppressed {
		t.Fatal("expected suppressed false")
	}
}

func TestTestAlert_NotStored(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()

	matchFn := func(alert Alert, routes []Route) MatchResult {
		return MatchResult{
			RoutedTo:      nil,
			Suppressed:    false,
			MatchedRoutes: []string{},
			EvaluationDetails: EvaluationDetails{
				TotalRoutesEvaluated: 0,
				RoutesMatched:        0,
				RoutesNotMatched:     0,
				SuppressionApplied:   false,
			},
		}
	}

	mux := newRouter(routeStore, alertStore, matchFn)
	body := Alert{
		ID: "alert-1", Severity: "critical", Service: "payment-api",
		Group: "backend", Timestamp: "2026-03-25T14:30:00Z",
	}
	rr := makeRequestWithBody(t, mux, "POST", "/test", body)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	// Verify alert was NOT stored
	_, found := alertStore.Get("alert-1")
	if found {
		t.Fatal("expected alert NOT to be stored, but it was")
	}
}

func TestTestAlert_InvalidJSON(t *testing.T) {
	mux := testRouter()
	req := httptest.NewRequest("POST", "/test", strings.NewReader("{bad json"))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestPostReset(t *testing.T) {
	rr := makeRequest(t, testRouter(), http.MethodPost, "/reset")
	assertNotImplemented(t, rr)
}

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

func TestGetAlerts_Empty(t *testing.T) {
	rr := makeRequest(t, testRouter(), http.MethodGet, "/alerts")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var resp listAlertsResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 0 {
		t.Errorf("expected total 0, got %d", resp.Total)
	}
	if len(resp.Alerts) != 0 {
		t.Errorf("expected 0 alerts, got %d", len(resp.Alerts))
	}
}

func TestGetAlerts_WithAlerts(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a1", Severity: "critical", Service: "api"},
		MatchResult: MatchResult{MatchedRoutes: []string{"route-1"}},
	})
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a2", Severity: "warning", Service: "web"},
		MatchResult: MatchResult{MatchedRoutes: []string{}},
	})

	mux := newRouter(routeStore, alertStore, stubMatchFunc)
	rr := makeRequest(t, mux, http.MethodGet, "/alerts")

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var resp listAlertsResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Total != 2 {
		t.Fatalf("expected total 2, got %d", resp.Total)
	}
	if resp.Alerts[0].AlertID != "a1" {
		t.Errorf("expected first alert a1, got %s", resp.Alerts[0].AlertID)
	}
}

func TestGetAlerts_FilterByService(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a1", Severity: "critical", Service: "api"},
		MatchResult: MatchResult{MatchedRoutes: []string{}},
	})
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a2", Severity: "warning", Service: "web"},
		MatchResult: MatchResult{MatchedRoutes: []string{}},
	})

	mux := newRouter(routeStore, alertStore, stubMatchFunc)
	rr := makeRequest(t, mux, http.MethodGet, "/alerts?service=api")

	var resp listAlertsResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Total != 1 {
		t.Fatalf("expected total 1, got %d", resp.Total)
	}
	if resp.Alerts[0].AlertID != "a1" {
		t.Errorf("expected alert a1, got %s", resp.Alerts[0].AlertID)
	}
}

func TestGetAlerts_FilterBySeverity(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a1", Severity: "critical", Service: "api"},
		MatchResult: MatchResult{MatchedRoutes: []string{}},
	})
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a2", Severity: "warning", Service: "api"},
		MatchResult: MatchResult{MatchedRoutes: []string{}},
	})

	mux := newRouter(routeStore, alertStore, stubMatchFunc)
	rr := makeRequest(t, mux, http.MethodGet, "/alerts?severity=warning")

	var resp listAlertsResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Total != 1 {
		t.Fatalf("expected total 1, got %d", resp.Total)
	}
	if resp.Alerts[0].AlertID != "a2" {
		t.Errorf("expected alert a2, got %s", resp.Alerts[0].AlertID)
	}
}

func TestGetAlerts_FilterByRouted(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()
	alertStore.Put(AlertRecord{
		Alert: Alert{ID: "a1", Severity: "critical", Service: "api"},
		MatchResult: MatchResult{
			RoutedTo:      &RoutedTarget{RouteID: "r1", Target: Target{Type: "slack"}},
			MatchedRoutes: []string{"r1"},
		},
	})
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a2", Severity: "warning", Service: "web"},
		MatchResult: MatchResult{RoutedTo: nil, MatchedRoutes: []string{}},
	})

	mux := newRouter(routeStore, alertStore, stubMatchFunc)

	// routed=true
	rr := makeRequest(t, mux, http.MethodGet, "/alerts?routed=true")
	var resp listAlertsResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Total != 1 {
		t.Fatalf("expected 1 routed, got %d", resp.Total)
	}
	if resp.Alerts[0].AlertID != "a1" {
		t.Errorf("expected a1, got %s", resp.Alerts[0].AlertID)
	}

	// routed=false
	rr = makeRequest(t, mux, http.MethodGet, "/alerts?routed=false")
	resp = listAlertsResponse{}
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Total != 1 {
		t.Fatalf("expected 1 unrouted, got %d", resp.Total)
	}
	if resp.Alerts[0].AlertID != "a2" {
		t.Errorf("expected a2, got %s", resp.Alerts[0].AlertID)
	}
}

func TestGetAlerts_FilterBySuppressed(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()
	alertStore.Put(AlertRecord{
		Alert: Alert{ID: "a1", Severity: "critical", Service: "api"},
		MatchResult: MatchResult{
			RoutedTo:          &RoutedTarget{RouteID: "r1"},
			Suppressed:        true,
			SuppressionReason: "within window",
			MatchedRoutes:     []string{"r1"},
		},
	})
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a2", Severity: "warning", Service: "api"},
		MatchResult: MatchResult{Suppressed: false, MatchedRoutes: []string{}},
	})

	mux := newRouter(routeStore, alertStore, stubMatchFunc)
	rr := makeRequest(t, mux, http.MethodGet, "/alerts?suppressed=true")

	var resp listAlertsResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Total != 1 {
		t.Fatalf("expected 1 suppressed, got %d", resp.Total)
	}
	if resp.Alerts[0].AlertID != "a1" {
		t.Errorf("expected a1, got %s", resp.Alerts[0].AlertID)
	}
}

func TestGetAlerts_CombinedFilters(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a1", Severity: "critical", Service: "api"},
		MatchResult: MatchResult{MatchedRoutes: []string{}},
	})
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a2", Severity: "critical", Service: "web"},
		MatchResult: MatchResult{MatchedRoutes: []string{}},
	})
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a3", Severity: "warning", Service: "api"},
		MatchResult: MatchResult{MatchedRoutes: []string{}},
	})

	mux := newRouter(routeStore, alertStore, stubMatchFunc)
	rr := makeRequest(t, mux, http.MethodGet, "/alerts?service=api&severity=critical")

	var resp listAlertsResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Total != 1 {
		t.Fatalf("expected 1, got %d", resp.Total)
	}
	if resp.Alerts[0].AlertID != "a1" {
		t.Errorf("expected a1, got %s", resp.Alerts[0].AlertID)
	}
}

func TestGetAlerts_FilterNoMatch(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a1", Severity: "critical", Service: "api"},
		MatchResult: MatchResult{MatchedRoutes: []string{}},
	})

	mux := newRouter(routeStore, alertStore, stubMatchFunc)
	rr := makeRequest(t, mux, http.MethodGet, "/alerts?service=nonexistent")

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var resp listAlertsResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Total != 0 {
		t.Fatalf("expected 0, got %d", resp.Total)
	}
}

func TestGetStats_Empty(t *testing.T) {
	rr := makeRequest(t, testRouter(), http.MethodGet, "/stats")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var resp statsResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.TotalAlertsProcessed != 0 {
		t.Errorf("expected 0, got %d", resp.TotalAlertsProcessed)
	}
}

func TestGetStats_WithData(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()

	// Routed alert
	alertStore.Put(AlertRecord{
		Alert: Alert{ID: "a1", Severity: "critical", Service: "api"},
		MatchResult: MatchResult{
			RoutedTo:      &RoutedTarget{RouteID: "route-1"},
			MatchedRoutes: []string{"route-1"},
		},
	})
	// Suppressed alert
	alertStore.Put(AlertRecord{
		Alert: Alert{ID: "a2", Severity: "critical", Service: "api"},
		MatchResult: MatchResult{
			RoutedTo:          &RoutedTarget{RouteID: "route-1"},
			Suppressed:        true,
			SuppressionReason: "within window",
			MatchedRoutes:     []string{"route-1"},
		},
	})
	// Unrouted alert
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a3", Severity: "warning", Service: "web"},
		MatchResult: MatchResult{RoutedTo: nil, MatchedRoutes: []string{}},
	})

	mux := newRouter(routeStore, alertStore, stubMatchFunc)
	rr := makeRequest(t, mux, http.MethodGet, "/stats")

	var resp statsResponse
	json.NewDecoder(rr.Body).Decode(&resp)

	if resp.TotalAlertsProcessed != 3 {
		t.Fatalf("expected 3 total, got %d", resp.TotalAlertsProcessed)
	}
	if resp.TotalRouted != 1 {
		t.Errorf("expected 1 routed, got %d", resp.TotalRouted)
	}
	if resp.TotalSuppressed != 1 {
		t.Errorf("expected 1 suppressed, got %d", resp.TotalSuppressed)
	}
	if resp.TotalUnrouted != 1 {
		t.Errorf("expected 1 unrouted, got %d", resp.TotalUnrouted)
	}
	if resp.BySeverity["critical"] != 2 {
		t.Errorf("expected 2 critical, got %d", resp.BySeverity["critical"])
	}
	if resp.BySeverity["warning"] != 1 {
		t.Errorf("expected 1 warning, got %d", resp.BySeverity["warning"])
	}
	if resp.ByRoute["route-1"].TotalMatched != 2 {
		t.Errorf("expected 2 matched for route-1, got %d", resp.ByRoute["route-1"].TotalMatched)
	}
	if resp.ByRoute["route-1"].TotalRouted != 1 {
		t.Errorf("expected 1 routed for route-1, got %d", resp.ByRoute["route-1"].TotalRouted)
	}
	if resp.ByRoute["route-1"].TotalSuppressed != 1 {
		t.Errorf("expected 1 suppressed for route-1, got %d", resp.ByRoute["route-1"].TotalSuppressed)
	}
	if resp.ByService["api"] != 2 {
		t.Errorf("expected 2 for api, got %d", resp.ByService["api"])
	}
	if resp.ByService["web"] != 1 {
		t.Errorf("expected 1 for web, got %d", resp.ByService["web"])
	}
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

// --- Validation integration tests ---

func TestPostRoutes_ValidationMissingID(t *testing.T) {
	router := testRouter()
	route := Route{
		Target:   Target{Type: "slack", Channel: "#oncall"},
		Priority: 10,
	}
	rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	var body errorResponse
	json.NewDecoder(rr.Body).Decode(&body)
	if body.Error != "id is required" {
		t.Errorf("expected error 'id is required', got %q", body.Error)
	}
}

func TestPostRoutes_ValidationInvalidTargetType(t *testing.T) {
	router := testRouter()
	route := Route{
		ID:       "route-1",
		Target:   Target{Type: "sms"},
		Priority: 10,
	}
	rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	var body errorResponse
	json.NewDecoder(rr.Body).Decode(&body)
	if body.Error != "target.type must be one of: slack, email, pagerduty, webhook" {
		t.Errorf("unexpected error: %q", body.Error)
	}
}

func TestPostRoutes_ValidationPriorityNotInteger(t *testing.T) {
	router := testRouter()
	req := httptest.NewRequest("POST", "/routes", strings.NewReader(`{"id":"r1","target":{"type":"slack","channel":"#c"},"priority":"high"}`))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	var body errorResponse
	json.NewDecoder(rr.Body).Decode(&body)
	if body.Error != "priority must be an integer" {
		t.Errorf("expected 'priority must be an integer', got %q", body.Error)
	}
}

func TestPostRoutes_ValidationNegativeSuppression(t *testing.T) {
	router := testRouter()
	route := Route{
		ID:                       "route-1",
		Target:                   Target{Type: "slack", Channel: "#oncall"},
		Priority:                 10,
		SuppressionWindowSeconds: -5,
	}
	rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	var body errorResponse
	json.NewDecoder(rr.Body).Decode(&body)
	if body.Error != "suppression_window_seconds must not be negative" {
		t.Errorf("unexpected error: %q", body.Error)
	}
}

func TestPostAlerts_ValidationMissingSeverity(t *testing.T) {
	router := testRouter()
	alert := Alert{
		ID:        "a1",
		Service:   "api",
		Group:     "backend",
		Timestamp: "2026-03-25T14:30:00Z",
	}
	rr := makeRequestWithBody(t, router, http.MethodPost, "/alerts", alert)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	var body errorResponse
	json.NewDecoder(rr.Body).Decode(&body)
	if body.Error != "severity is required" {
		t.Errorf("expected 'severity is required', got %q", body.Error)
	}
}

func TestPostAlerts_ValidationInvalidSeverity(t *testing.T) {
	router := testRouter()
	alert := Alert{
		ID:        "a1",
		Severity:  "debug",
		Service:   "api",
		Group:     "backend",
		Timestamp: "2026-03-25T14:30:00Z",
	}
	rr := makeRequestWithBody(t, router, http.MethodPost, "/alerts", alert)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	var body errorResponse
	json.NewDecoder(rr.Body).Decode(&body)
	if body.Error != "severity must be one of: critical, warning, info" {
		t.Errorf("unexpected error: %q", body.Error)
	}
}

func TestPostAlerts_ValidationInvalidTimestamp(t *testing.T) {
	router := testRouter()
	alert := Alert{
		ID:        "a1",
		Severity:  "critical",
		Service:   "api",
		Group:     "backend",
		Timestamp: "not-a-date",
	}
	rr := makeRequestWithBody(t, router, http.MethodPost, "/alerts", alert)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	var body errorResponse
	json.NewDecoder(rr.Body).Decode(&body)
	if body.Error != "timestamp must be a valid ISO 8601 timestamp" {
		t.Errorf("unexpected error: %q", body.Error)
	}
}

func TestPostTest_ValidationApplied(t *testing.T) {
	router := testRouter()
	alert := Alert{
		ID:        "a1",
		Service:   "api",
		Group:     "backend",
		Timestamp: "2026-03-25T14:30:00Z",
	}
	rr := makeRequestWithBody(t, router, http.MethodPost, "/test", alert)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	var body errorResponse
	json.NewDecoder(rr.Body).Decode(&body)
	if body.Error != "severity is required" {
		t.Errorf("expected 'severity is required', got %q", body.Error)
	}
}

func TestPostReset(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()
	mux := newRouter(routeStore, alertStore, stubMatchFunc)

	routeStore.Put(sampleRoute("r1"))
	alertStore.Put(AlertRecord{Alert: Alert{ID: "a1", Severity: "critical", Service: "web"}})

	rr := makeRequest(t, mux, http.MethodPost, "/reset")

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var resp resetResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Status != "ok" {
		t.Errorf("expected status 'ok', got %q", resp.Status)
	}

	if routes := routeStore.List(); len(routes) != 0 {
		t.Errorf("expected 0 routes after reset, got %d", len(routes))
	}
	if alerts := alertStore.List(); len(alerts) != 0 {
		t.Errorf("expected 0 alerts after reset, got %d", len(alerts))
	}
}

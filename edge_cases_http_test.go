package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// --- 1. Invalid Input Validation ---

func TestEdgeCase_InvalidInputValidation(t *testing.T) {
	router := testRouter()

	t.Run("route missing id", func(t *testing.T) {
		route := Route{Target: Target{Type: "slack", Channel: "#c"}}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
		assertBadRequestError(t, rr, "id is required")
	})

	t.Run("route missing target.type", func(t *testing.T) {
		route := Route{ID: "r1", Target: Target{}}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
		assertBadRequestError(t, rr, "target.type is required")
	})

	t.Run("route invalid target.type sms", func(t *testing.T) {
		route := Route{ID: "r1", Target: Target{Type: "sms"}}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
		assertBadRequestError(t, rr, "target.type must be one of: slack, email, pagerduty, webhook")
	})

	t.Run("route slack missing channel", func(t *testing.T) {
		route := Route{ID: "r1", Target: Target{Type: "slack"}}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
		assertBadRequestError(t, rr, "target.channel is required for slack")
	})

	t.Run("route email missing address", func(t *testing.T) {
		route := Route{ID: "r1", Target: Target{Type: "email"}}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
		assertBadRequestError(t, rr, "target.address is required for email")
	})

	t.Run("route pagerduty missing service_key", func(t *testing.T) {
		route := Route{ID: "r1", Target: Target{Type: "pagerduty"}}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
		assertBadRequestError(t, rr, "target.service_key is required for pagerduty")
	})

	t.Run("route webhook missing url", func(t *testing.T) {
		route := Route{ID: "r1", Target: Target{Type: "webhook"}}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
		assertBadRequestError(t, rr, "target.url is required for webhook")
	})

	t.Run("route negative suppression_window_seconds", func(t *testing.T) {
		route := Route{
			ID:                       "r1",
			Target:                   Target{Type: "slack", Channel: "#c"},
			SuppressionWindowSeconds: -10,
		}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
		assertBadRequestError(t, rr, "suppression_window_seconds must not be negative")
	})

	t.Run("route active_hours missing timezone", func(t *testing.T) {
		route := Route{
			ID:     "r1",
			Target: Target{Type: "slack", Channel: "#c"},
			ActiveHours: &ActiveHours{
				Start: "09:00",
				End:   "17:00",
			},
		}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
		assertBadRequestError(t, rr, "active_hours.timezone is required")
	})

	t.Run("route active_hours invalid start format", func(t *testing.T) {
		route := Route{
			ID:     "r1",
			Target: Target{Type: "slack", Channel: "#c"},
			ActiveHours: &ActiveHours{
				Timezone: "America/New_York",
				Start:    "9am",
				End:      "17:00",
			},
		}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
		assertBadRequestError(t, rr, "active_hours.start must be in HH:MM format")
	})

	t.Run("route active_hours invalid IANA timezone", func(t *testing.T) {
		route := Route{
			ID:     "r1",
			Target: Target{Type: "slack", Channel: "#c"},
			ActiveHours: &ActiveHours{
				Timezone: "Mars/Olympus",
				Start:    "09:00",
				End:      "17:00",
			},
		}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/routes", route)
		assertBadRequestError(t, rr, "active_hours.timezone is not a valid IANA timezone")
	})

	// Alert validation
	t.Run("alert missing id", func(t *testing.T) {
		alert := Alert{Severity: "critical", Service: "api", Group: "backend", Timestamp: "2026-03-25T14:30:00Z"}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/alerts", alert)
		assertBadRequestError(t, rr, "id is required")
	})

	t.Run("alert missing severity", func(t *testing.T) {
		alert := Alert{ID: "a1", Service: "api", Group: "backend", Timestamp: "2026-03-25T14:30:00Z"}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/alerts", alert)
		assertBadRequestError(t, rr, "severity is required")
	})

	t.Run("alert missing service", func(t *testing.T) {
		alert := Alert{ID: "a1", Severity: "critical", Group: "backend", Timestamp: "2026-03-25T14:30:00Z"}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/alerts", alert)
		assertBadRequestError(t, rr, "service is required")
	})

	t.Run("alert missing group", func(t *testing.T) {
		alert := Alert{ID: "a1", Severity: "critical", Service: "api", Timestamp: "2026-03-25T14:30:00Z"}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/alerts", alert)
		assertBadRequestError(t, rr, "group is required")
	})

	t.Run("alert missing timestamp", func(t *testing.T) {
		alert := Alert{ID: "a1", Severity: "critical", Service: "api", Group: "backend"}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/alerts", alert)
		assertBadRequestError(t, rr, "timestamp is required")
	})

	t.Run("alert invalid severity debug", func(t *testing.T) {
		alert := Alert{ID: "a1", Severity: "debug", Service: "api", Group: "backend", Timestamp: "2026-03-25T14:30:00Z"}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/alerts", alert)
		assertBadRequestError(t, rr, "severity must be one of: critical, warning, info")
	})

	t.Run("alert invalid timestamp", func(t *testing.T) {
		alert := Alert{ID: "a1", Severity: "critical", Service: "api", Group: "backend", Timestamp: "not-a-date"}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/alerts", alert)
		assertBadRequestError(t, rr, "timestamp must be a valid ISO 8601 timestamp")
	})

	// POST /test uses same alert validation
	t.Run("test endpoint missing severity", func(t *testing.T) {
		alert := Alert{ID: "a1", Service: "api", Group: "backend", Timestamp: "2026-03-25T14:30:00Z"}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/test", alert)
		assertBadRequestError(t, rr, "severity is required")
	})

	t.Run("test endpoint invalid severity", func(t *testing.T) {
		alert := Alert{ID: "a1", Severity: "debug", Service: "api", Group: "backend", Timestamp: "2026-03-25T14:30:00Z"}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/test", alert)
		assertBadRequestError(t, rr, "severity must be one of: critical, warning, info")
	})

	t.Run("test endpoint invalid timestamp", func(t *testing.T) {
		alert := Alert{ID: "a1", Severity: "critical", Service: "api", Group: "backend", Timestamp: "not-a-date"}
		rr := makeRequestWithBody(t, router, http.MethodPost, "/test", alert)
		assertBadRequestError(t, rr, "timestamp must be a valid ISO 8601 timestamp")
	})
}

// --- 2. Alert Update Same ID ---

func TestEdgeCase_AlertUpdateSameID(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()
	matchFn := newMatchFunc(alertStore)

	// Create a route that matches all severities
	routeStore.Put(Route{
		ID:       "catch-all",
		Target:   Target{Type: "slack", Channel: "#alerts"},
		Priority: 1,
	})

	mux := newRouter(routeStore, alertStore, matchFn)

	// First alert: critical
	alert1 := Alert{
		ID: "a1", Severity: "critical", Service: "api",
		Group: "backend", Timestamp: "2026-03-25T14:30:00Z",
	}
	rr := makeRequestWithBody(t, mux, http.MethodPost, "/alerts", alert1)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	// Second alert with same ID: warning
	alert2 := Alert{
		ID: "a1", Severity: "warning", Service: "web",
		Group: "frontend", Timestamp: "2026-03-25T15:00:00Z",
	}
	rr = makeRequestWithBody(t, mux, http.MethodPost, "/alerts", alert2)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	// GET /alerts/a1 should reflect the updated data
	rr = makeRequest(t, mux, http.MethodGet, "/alerts/a1")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp alertResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.AlertID != "a1" {
		t.Errorf("expected alert_id a1, got %s", resp.AlertID)
	}
	// The second POST should have overwritten the first, so the match result
	// should reflect the second alert's evaluation
	if resp.RoutedTo == nil {
		t.Fatal("expected routed_to to be set")
	}
	if resp.RoutedTo.RouteID != "catch-all" {
		t.Errorf("expected routed to catch-all, got %s", resp.RoutedTo.RouteID)
	}
}

// --- 3. GET Alert 404 ---

func TestEdgeCase_GetAlertNotFound(t *testing.T) {
	mux := testRouter()
	rr := makeRequest(t, mux, http.MethodGet, "/alerts/nonexistent")

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}

	var resp errorResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error != "alert not found" {
		t.Errorf("expected error 'alert not found', got %q", resp.Error)
	}
}

// --- 4. List Alerts Filters & Total Count ---

func TestEdgeCase_ListAlertsFilters(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()

	// Seed alerts with different services, severities, and routed states
	alertStore.Put(AlertRecord{
		Alert: Alert{ID: "a1", Severity: "critical", Service: "api"},
		MatchResult: MatchResult{
			RoutedTo:      &RoutedTarget{RouteID: "r1", Target: Target{Type: "slack"}},
			MatchedRoutes: []string{"r1"},
		},
	})
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a2", Severity: "warning", Service: "api"},
		MatchResult: MatchResult{RoutedTo: nil, MatchedRoutes: []string{}},
	})
	alertStore.Put(AlertRecord{
		Alert: Alert{ID: "a3", Severity: "critical", Service: "web"},
		MatchResult: MatchResult{
			RoutedTo:      &RoutedTarget{RouteID: "r2", Target: Target{Type: "email"}},
			MatchedRoutes: []string{"r2"},
		},
	})
	alertStore.Put(AlertRecord{
		Alert:       Alert{ID: "a4", Severity: "info", Service: "web"},
		MatchResult: MatchResult{RoutedTo: nil, MatchedRoutes: []string{}},
	})

	mux := newRouter(routeStore, alertStore, stubMatchFunc)

	t.Run("filter by service", func(t *testing.T) {
		rr := makeRequest(t, mux, http.MethodGet, "/alerts?service=api")
		var resp listAlertsResponse
		json.NewDecoder(rr.Body).Decode(&resp)
		if resp.Total != 2 {
			t.Fatalf("expected total 2, got %d", resp.Total)
		}
		for _, a := range resp.Alerts {
			if a.AlertID != "a1" && a.AlertID != "a2" {
				t.Errorf("unexpected alert %s", a.AlertID)
			}
		}
	})

	t.Run("filter by severity", func(t *testing.T) {
		rr := makeRequest(t, mux, http.MethodGet, "/alerts?severity=critical")
		var resp listAlertsResponse
		json.NewDecoder(rr.Body).Decode(&resp)
		if resp.Total != 2 {
			t.Fatalf("expected total 2, got %d", resp.Total)
		}
		for _, a := range resp.Alerts {
			if a.AlertID != "a1" && a.AlertID != "a3" {
				t.Errorf("unexpected alert %s", a.AlertID)
			}
		}
	})

	t.Run("no filters returns all", func(t *testing.T) {
		rr := makeRequest(t, mux, http.MethodGet, "/alerts")
		var resp listAlertsResponse
		json.NewDecoder(rr.Body).Decode(&resp)
		if resp.Total != 4 {
			t.Fatalf("expected total 4, got %d", resp.Total)
		}
	})

	t.Run("combined filters intersection", func(t *testing.T) {
		rr := makeRequest(t, mux, http.MethodGet, "/alerts?service=api&severity=critical")
		var resp listAlertsResponse
		json.NewDecoder(rr.Body).Decode(&resp)
		if resp.Total != 1 {
			t.Fatalf("expected total 1, got %d", resp.Total)
		}
		if resp.Alerts[0].AlertID != "a1" {
			t.Errorf("expected a1, got %s", resp.Alerts[0].AlertID)
		}
	})

	t.Run("filter matches nothing", func(t *testing.T) {
		rr := makeRequest(t, mux, http.MethodGet, "/alerts?service=nonexistent")
		var resp listAlertsResponse
		json.NewDecoder(rr.Body).Decode(&resp)
		if resp.Total != 0 {
			t.Fatalf("expected total 0, got %d", resp.Total)
		}
		if len(resp.Alerts) != 0 {
			t.Errorf("expected empty alerts, got %d", len(resp.Alerts))
		}
	})
}

// --- 5. After Reset Everything Empty ---

func TestEdgeCase_ResetClearsAll(t *testing.T) {
	routeStore := NewRouteStore()
	alertStore := NewAlertStore()
	matchFn := newMatchFunc(alertStore)

	// Create a catch-all route
	routeStore.Put(Route{
		ID:       "catch-all",
		Target:   Target{Type: "slack", Channel: "#alerts"},
		Priority: 1,
	})

	mux := newRouter(routeStore, alertStore, matchFn)

	// Submit an alert (will be routed via the catch-all route)
	alert := Alert{
		ID: "a1", Severity: "critical", Service: "api",
		Group: "backend", Timestamp: "2026-03-25T14:30:00Z",
	}
	rr := makeRequestWithBody(t, mux, http.MethodPost, "/alerts", alert)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 creating alert, got %d", rr.Code)
	}

	// Verify stats has data
	rr = makeRequest(t, mux, http.MethodGet, "/stats")
	var stats statsResponse
	json.NewDecoder(rr.Body).Decode(&stats)
	if stats.TotalAlertsProcessed != 1 {
		t.Fatalf("expected 1 alert processed before reset, got %d", stats.TotalAlertsProcessed)
	}

	// POST /reset
	rr = makeRequest(t, mux, http.MethodPost, "/reset")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 for reset, got %d", rr.Code)
	}
	var resetResp resetResponse
	json.NewDecoder(rr.Body).Decode(&resetResp)
	if resetResp.Status != "ok" {
		t.Errorf("expected status 'ok', got %q", resetResp.Status)
	}

	// GET /routes → empty
	rr = makeRequest(t, mux, http.MethodGet, "/routes")
	var routesResp listRoutesResponse
	json.NewDecoder(rr.Body).Decode(&routesResp)
	if len(routesResp.Routes) != 0 {
		t.Errorf("expected 0 routes after reset, got %d", len(routesResp.Routes))
	}

	// GET /alerts → empty, total 0
	rr = makeRequest(t, mux, http.MethodGet, "/alerts")
	var alertsResp listAlertsResponse
	json.NewDecoder(rr.Body).Decode(&alertsResp)
	if alertsResp.Total != 0 {
		t.Errorf("expected total 0 after reset, got %d", alertsResp.Total)
	}
	if len(alertsResp.Alerts) != 0 {
		t.Errorf("expected 0 alerts after reset, got %d", len(alertsResp.Alerts))
	}

	// GET /stats → all zeros
	rr = makeRequest(t, mux, http.MethodGet, "/stats")
	var statsAfter statsResponse
	json.NewDecoder(rr.Body).Decode(&statsAfter)
	if statsAfter.TotalAlertsProcessed != 0 {
		t.Errorf("expected 0 alerts processed after reset, got %d", statsAfter.TotalAlertsProcessed)
	}
	if statsAfter.TotalRouted != 0 {
		t.Errorf("expected 0 routed after reset, got %d", statsAfter.TotalRouted)
	}
	if statsAfter.TotalSuppressed != 0 {
		t.Errorf("expected 0 suppressed after reset, got %d", statsAfter.TotalSuppressed)
	}
	if statsAfter.TotalUnrouted != 0 {
		t.Errorf("expected 0 unrouted after reset, got %d", statsAfter.TotalUnrouted)
	}
}

// --- Helper ---

func assertBadRequestError(t *testing.T, rr *httptest.ResponseRecorder, expectedError string) {
	t.Helper()
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", ct)
	}
	var body errorResponse
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.Error != expectedError {
		t.Errorf("expected error %q, got %q", expectedError, body.Error)
	}
}

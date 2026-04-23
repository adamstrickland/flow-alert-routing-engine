package main

import (
	"testing"
)

// --- 1. Glob Matching Edge Cases ---

func TestEdgeCase_GlobMatching(t *testing.T) {
	t.Run("prefix glob matches", func(t *testing.T) {
		if !matchWildcard("payment-*", "payment-api") {
			t.Error("expected payment-* to match payment-api")
		}
	})

	t.Run("suffix glob matches", func(t *testing.T) {
		if !matchWildcard("*-api", "payment-api") {
			t.Error("expected *-api to match payment-api")
		}
	})

	t.Run("mid-pattern glob matches", func(t *testing.T) {
		if !matchWildcard("pay*api", "payment-api") {
			t.Error("expected pay*api to match payment-api")
		}
	})

	t.Run("wrong prefix does not match", func(t *testing.T) {
		if matchWildcard("pry*api", "payment-api") {
			t.Error("expected pry*api NOT to match payment-api")
		}
	})

	t.Run("wrong suffix does not match", func(t *testing.T) {
		if matchWildcard("pay*foobar", "payment-api") {
			t.Error("expected pay*foobar NOT to match payment-api")
		}
	})

	t.Run("exact match without glob", func(t *testing.T) {
		if !matchWildcard("payment-api", "payment-api") {
			t.Error("expected exact match payment-api == payment-api")
		}
	})

	t.Run("completely different prefix does not match", func(t *testing.T) {
		if matchWildcard("billing-*", "payment-api") {
			t.Error("expected billing-* NOT to match payment-api")
		}
	})

	t.Run("matchService empty condition matches any service", func(t *testing.T) {
		alert := Alert{Service: "anything-goes"}
		cond := Conditions{Service: ""}
		if !matchService(alert, cond) {
			t.Error("expected empty service condition to match any alert service")
		}
	})

	t.Run("matchService non-empty uses glob", func(t *testing.T) {
		alert := Alert{Service: "payment-api"}
		cond := Conditions{Service: "payment-*"}
		if !matchService(alert, cond) {
			t.Error("expected payment-* to match payment-api via matchService")
		}
	})

	t.Run("matchService non-empty glob no match", func(t *testing.T) {
		alert := Alert{Service: "auth-api"}
		cond := Conditions{Service: "payment-*"}
		if matchService(alert, cond) {
			t.Error("expected payment-* NOT to match auth-api via matchService")
		}
	})
}

// --- 2. Route With No Conditions Matches All ---

func TestEdgeCase_NoConditionsMatchesAll(t *testing.T) {
	alertStore := NewAlertStore()
	matchFn := newMatchFunc(alertStore)

	catchAll := Route{
		ID:         "catch-all",
		Conditions: Conditions{},
		Target:     Target{Type: "webhook", URL: "https://example.com/hook"},
		Priority:   1,
	}

	alerts := []Alert{
		{
			ID: "a1", Severity: "critical", Service: "payment-api",
			Group: "backend", Timestamp: "2026-04-23T12:00:00Z",
			Labels: map[string]string{"env": "prod"},
		},
		{
			ID: "a2", Severity: "info", Service: "auth-service",
			Group: "frontend", Timestamp: "2026-04-23T03:00:00Z",
		},
		{
			ID: "a3", Severity: "warning", Service: "billing",
			Timestamp: "2026-04-23T23:59:59Z",
			Labels:    map[string]string{"region": "eu-west", "team": "infra"},
		},
	}

	for _, alert := range alerts {
		t.Run("matches_"+alert.ID, func(t *testing.T) {
			result := matchFn(alert, []Route{catchAll})
			if result.RoutedTo == nil {
				t.Fatalf("expected catch-all route to match alert %s", alert.ID)
			}
			if result.RoutedTo.RouteID != "catch-all" {
				t.Errorf("expected catch-all, got %s", result.RoutedTo.RouteID)
			}
			if len(result.MatchedRoutes) != 1 || result.MatchedRoutes[0] != "catch-all" {
				t.Errorf("expected matched_routes [catch-all], got %v", result.MatchedRoutes)
			}
		})
	}
}

// --- 3. Multiple Label Conditions ---

func TestEdgeCase_MultipleLabelConditions(t *testing.T) {
	t.Run("alert has all required labels plus extras", func(t *testing.T) {
		alert := Alert{Labels: map[string]string{
			"env": "prod", "region": "us-east", "team": "payments",
		}}
		cond := Conditions{Labels: map[string]string{
			"env": "prod", "region": "us-east",
		}}
		if !matchLabels(alert, cond) {
			t.Error("expected labels to match when alert has all required labels plus extras")
		}
	})

	t.Run("alert missing one required label", func(t *testing.T) {
		alert := Alert{Labels: map[string]string{
			"env": "prod",
		}}
		cond := Conditions{Labels: map[string]string{
			"env": "prod", "region": "us-east",
		}}
		if matchLabels(alert, cond) {
			t.Error("expected no match when alert is missing a required label")
		}
	})

	t.Run("alert has wrong value for required label", func(t *testing.T) {
		alert := Alert{Labels: map[string]string{
			"env": "staging", "region": "us-east",
		}}
		cond := Conditions{Labels: map[string]string{
			"env": "prod", "region": "us-east",
		}}
		if matchLabels(alert, cond) {
			t.Error("expected no match when alert has wrong value for a required label")
		}
	})

	t.Run("empty condition labels match all", func(t *testing.T) {
		alert := Alert{Labels: map[string]string{"env": "prod"}}
		cond := Conditions{Labels: map[string]string{}}
		if !matchLabels(alert, cond) {
			t.Error("expected empty condition labels to match all")
		}
	})

	t.Run("nil condition labels match all", func(t *testing.T) {
		alert := Alert{Labels: map[string]string{"env": "prod"}}
		cond := Conditions{}
		if !matchLabels(alert, cond) {
			t.Error("expected nil condition labels to match all")
		}
	})

	t.Run("alert with no labels and condition has labels", func(t *testing.T) {
		alert := Alert{Labels: nil}
		cond := Conditions{Labels: map[string]string{"env": "prod"}}
		if matchLabels(alert, cond) {
			t.Error("expected no match when alert has no labels but condition requires some")
		}
	})

	t.Run("alert with empty labels map and condition has labels", func(t *testing.T) {
		alert := Alert{Labels: map[string]string{}}
		cond := Conditions{Labels: map[string]string{"env": "prod"}}
		if matchLabels(alert, cond) {
			t.Error("expected no match when alert has empty labels but condition requires some")
		}
	})
}

// --- 4. Multiple Matching Routes / Priority ---

func TestEdgeCase_MultipleMatchingRoutesPriority(t *testing.T) {
	alertStore := NewAlertStore()
	matchFn := newMatchFunc(alertStore)

	routeLow := Route{
		ID:         "route-low",
		Conditions: Conditions{Severity: []string{"critical"}},
		Target:     Target{Type: "email", Address: "low@example.com"},
		Priority:   5,
	}
	routeMid := Route{
		ID:         "route-mid",
		Conditions: Conditions{Severity: []string{"critical"}},
		Target:     Target{Type: "slack", Channel: "#mid"},
		Priority:   10,
	}
	routeHigh := Route{
		ID:         "route-high",
		Conditions: Conditions{Severity: []string{"critical"}},
		Target:     Target{Type: "pagerduty", ServiceKey: "key123"},
		Priority:   15,
	}
	routeNoMatch := Route{
		ID:         "route-nomatch",
		Conditions: Conditions{Severity: []string{"info"}},
		Target:     Target{Type: "webhook", URL: "https://example.com"},
		Priority:   100,
	}

	allRoutes := []Route{routeLow, routeMid, routeHigh, routeNoMatch}

	alert := Alert{
		ID: "alert-1", Severity: "critical", Service: "payment-api",
		Group: "backend", Timestamp: "2026-04-23T12:00:00Z",
	}

	t.Run("highest priority route wins", func(t *testing.T) {
		result := matchFn(alert, allRoutes)
		if result.RoutedTo == nil {
			t.Fatal("expected routed_to to be set")
		}
		if result.RoutedTo.RouteID != "route-high" {
			t.Errorf("expected route-high (priority 15) to win, got %s", result.RoutedTo.RouteID)
		}
	})

	t.Run("all matching route IDs in MatchedRoutes", func(t *testing.T) {
		result := matchFn(alert, allRoutes)
		if len(result.MatchedRoutes) != 3 {
			t.Fatalf("expected 3 matched routes, got %d: %v", len(result.MatchedRoutes), result.MatchedRoutes)
		}
		// MatchedRoutes should be sorted by priority descending (high, mid, low)
		expected := []string{"route-high", "route-mid", "route-low"}
		for i, id := range expected {
			if result.MatchedRoutes[i] != id {
				t.Errorf("expected MatchedRoutes[%d] = %s, got %s", i, id, result.MatchedRoutes[i])
			}
		}
	})

	t.Run("evaluation details counts", func(t *testing.T) {
		result := matchFn(alert, allRoutes)
		if result.EvaluationDetails.RoutesMatched != 3 {
			t.Errorf("expected RoutesMatched == 3, got %d", result.EvaluationDetails.RoutesMatched)
		}
		if result.EvaluationDetails.TotalRoutesEvaluated != 4 {
			t.Errorf("expected TotalRoutesEvaluated == 4, got %d", result.EvaluationDetails.TotalRoutesEvaluated)
		}
		if result.EvaluationDetails.RoutesNotMatched != 1 {
			t.Errorf("expected RoutesNotMatched == 1, got %d", result.EvaluationDetails.RoutesNotMatched)
		}
	})

	t.Run("unrouted alert with no matching routes", func(t *testing.T) {
		noMatchAlert := Alert{
			ID: "alert-nomatch", Severity: "debug", Service: "unknown",
			Timestamp: "2026-04-23T12:00:00Z",
		}
		result := matchFn(noMatchAlert, allRoutes)
		if result.RoutedTo != nil {
			t.Error("expected RoutedTo to be nil for unrouted alert")
		}
		if len(result.MatchedRoutes) != 0 {
			t.Errorf("expected empty MatchedRoutes, got %v", result.MatchedRoutes)
		}
		if result.EvaluationDetails.RoutesMatched != 0 {
			t.Errorf("expected 0 RoutesMatched, got %d", result.EvaluationDetails.RoutesMatched)
		}
		if result.EvaluationDetails.TotalRoutesEvaluated != 4 {
			t.Errorf("expected TotalRoutesEvaluated == 4, got %d", result.EvaluationDetails.TotalRoutesEvaluated)
		}
	})
}

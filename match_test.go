package main

import (
	"testing"
	"time"
)

// --- Condition matcher unit tests ---

func TestMatchSeverity(t *testing.T) {
	t.Run("match", func(t *testing.T) {
		alert := Alert{Severity: "critical"}
		cond := Conditions{Severity: []string{"warning", "critical"}}
		if !matchSeverity(alert, cond) {
			t.Error("expected severity to match")
		}
	})

	t.Run("no match", func(t *testing.T) {
		alert := Alert{Severity: "info"}
		cond := Conditions{Severity: []string{"warning", "critical"}}
		if matchSeverity(alert, cond) {
			t.Error("expected severity not to match")
		}
	})

	t.Run("empty (omitted)", func(t *testing.T) {
		alert := Alert{Severity: "info"}
		cond := Conditions{}
		if !matchSeverity(alert, cond) {
			t.Error("expected empty severity to match all")
		}
	})
}

func TestMatchService(t *testing.T) {
	t.Run("exact match", func(t *testing.T) {
		alert := Alert{Service: "payment-api"}
		cond := Conditions{Service: "payment-api"}
		if !matchService(alert, cond) {
			t.Error("expected service to match")
		}
	})

	t.Run("wildcard match", func(t *testing.T) {
		alert := Alert{Service: "payment-api"}
		cond := Conditions{Service: "payment-*"}
		if !matchService(alert, cond) {
			t.Error("expected wildcard service to match")
		}
	})

	t.Run("no match", func(t *testing.T) {
		alert := Alert{Service: "auth-api"}
		cond := Conditions{Service: "payment-*"}
		if matchService(alert, cond) {
			t.Error("expected service not to match")
		}
	})

	t.Run("empty", func(t *testing.T) {
		alert := Alert{Service: "anything"}
		cond := Conditions{}
		if !matchService(alert, cond) {
			t.Error("expected empty service to match all")
		}
	})
}

func TestMatchGroup(t *testing.T) {
	t.Run("match", func(t *testing.T) {
		alert := Alert{Group: "backend"}
		cond := Conditions{Group: []string{"frontend", "backend"}}
		if !matchGroup(alert, cond) {
			t.Error("expected group to match")
		}
	})

	t.Run("no match", func(t *testing.T) {
		alert := Alert{Group: "infra"}
		cond := Conditions{Group: []string{"frontend", "backend"}}
		if matchGroup(alert, cond) {
			t.Error("expected group not to match")
		}
	})

	t.Run("empty", func(t *testing.T) {
		alert := Alert{Group: "anything"}
		cond := Conditions{}
		if !matchGroup(alert, cond) {
			t.Error("expected empty group to match all")
		}
	})
}

func TestMatchLabels(t *testing.T) {
	t.Run("all labels match", func(t *testing.T) {
		alert := Alert{Labels: map[string]string{"env": "prod", "region": "us-east-1", "team": "payments"}}
		cond := Conditions{Labels: map[string]string{"env": "prod", "region": "us-east-1"}}
		if !matchLabels(alert, cond) {
			t.Error("expected labels to match")
		}
	})

	t.Run("missing label", func(t *testing.T) {
		alert := Alert{Labels: map[string]string{"env": "prod"}}
		cond := Conditions{Labels: map[string]string{"env": "prod", "region": "us-east-1"}}
		if matchLabels(alert, cond) {
			t.Error("expected labels not to match when label missing")
		}
	})

	t.Run("wrong value", func(t *testing.T) {
		alert := Alert{Labels: map[string]string{"env": "staging", "region": "us-east-1"}}
		cond := Conditions{Labels: map[string]string{"env": "prod"}}
		if matchLabels(alert, cond) {
			t.Error("expected labels not to match with wrong value")
		}
	})

	t.Run("empty labels", func(t *testing.T) {
		alert := Alert{Labels: map[string]string{"env": "prod"}}
		cond := Conditions{}
		if !matchLabels(alert, cond) {
			t.Error("expected empty labels condition to match all")
		}
	})
}

func TestMatchWildcard(t *testing.T) {
	t.Run("exact", func(t *testing.T) {
		if !matchWildcard("payment-api", "payment-api") {
			t.Error("expected exact match")
		}
	})

	t.Run("prefix-*", func(t *testing.T) {
		if !matchWildcard("payment-*", "payment-api") {
			t.Error("expected prefix wildcard match")
		}
	})

	t.Run("suffix", func(t *testing.T) {
		if !matchWildcard("*-api", "payment-api") {
			t.Error("expected suffix wildcard match")
		}
	})

	t.Run("no match", func(t *testing.T) {
		if matchWildcard("payment-*", "auth-api") {
			t.Error("expected no match")
		}
	})
}

// --- Active hours tests ---

func TestIsWithinActiveHours(t *testing.T) {
	t.Run("within window", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "UTC", Start: "09:00", End: "17:00"}
		if !isWithinActiveHours("2026-04-23T12:00:00Z", ah) {
			t.Error("expected within active hours")
		}
	})

	t.Run("outside window", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "UTC", Start: "09:00", End: "17:00"}
		if isWithinActiveHours("2026-04-23T20:00:00Z", ah) {
			t.Error("expected outside active hours")
		}
	})

	t.Run("overnight window", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "UTC", Start: "22:00", End: "06:00"}
		// 23:00 should be within 22:00-06:00
		if !isWithinActiveHours("2026-04-23T23:00:00Z", ah) {
			t.Error("expected within overnight window")
		}
		// 03:00 should also be within 22:00-06:00
		if !isWithinActiveHours("2026-04-24T03:00:00Z", ah) {
			t.Error("expected within overnight window (early morning)")
		}
		// 10:00 should be outside 22:00-06:00
		if isWithinActiveHours("2026-04-23T10:00:00Z", ah) {
			t.Error("expected outside overnight window")
		}
	})

	t.Run("nil ActiveHours", func(t *testing.T) {
		if !isWithinActiveHours("2026-04-23T12:00:00Z", nil) {
			t.Error("expected nil active hours to match always")
		}
	})

	t.Run("invalid timezone", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "Invalid/Zone", Start: "09:00", End: "17:00"}
		if isWithinActiveHours("2026-04-23T12:00:00Z", ah) {
			t.Error("expected invalid timezone to fail closed (return false)")
		}
	})
}

// --- Integration tests for newMatchFunc ---

func TestMatch_SingleRoute(t *testing.T) {
	alertStore := NewAlertStore()
	matchFn := newMatchFunc(alertStore)

	route := Route{
		ID:         "route-1",
		Conditions: Conditions{Severity: []string{"critical"}, Service: "payment-api"},
		Target:     Target{Type: "slack", Channel: "#oncall"},
		Priority:   10,
	}

	alert := Alert{
		ID: "alert-1", Severity: "critical", Service: "payment-api",
		Group: "backend", Timestamp: "2026-04-23T12:00:00Z",
	}

	result := matchFn(alert, []Route{route})

	if result.RoutedTo == nil {
		t.Fatal("expected routed_to to be set")
	}
	if result.RoutedTo.RouteID != "route-1" {
		t.Errorf("expected route-1, got %s", result.RoutedTo.RouteID)
	}
	if len(result.MatchedRoutes) != 1 || result.MatchedRoutes[0] != "route-1" {
		t.Errorf("expected matched_routes [route-1], got %v", result.MatchedRoutes)
	}
	if result.EvaluationDetails.TotalRoutesEvaluated != 1 {
		t.Errorf("expected 1 total evaluated, got %d", result.EvaluationDetails.TotalRoutesEvaluated)
	}
	if result.EvaluationDetails.RoutesMatched != 1 {
		t.Errorf("expected 1 matched, got %d", result.EvaluationDetails.RoutesMatched)
	}
}

func TestMatch_PriorityOrdering(t *testing.T) {
	alertStore := NewAlertStore()
	matchFn := newMatchFunc(alertStore)

	lowPri := Route{
		ID:         "low-pri",
		Conditions: Conditions{Severity: []string{"critical"}},
		Target:     Target{Type: "email", Address: "low@example.com"},
		Priority:   5,
	}
	highPri := Route{
		ID:         "high-pri",
		Conditions: Conditions{Severity: []string{"critical"}},
		Target:     Target{Type: "slack", Channel: "#urgent"},
		Priority:   20,
	}

	alert := Alert{
		ID: "alert-1", Severity: "critical", Service: "payment-api",
		Timestamp: "2026-04-23T12:00:00Z",
	}

	result := matchFn(alert, []Route{lowPri, highPri})

	if result.RoutedTo == nil {
		t.Fatal("expected routed_to to be set")
	}
	if result.RoutedTo.RouteID != "high-pri" {
		t.Errorf("expected high-pri to win, got %s", result.RoutedTo.RouteID)
	}
	if len(result.MatchedRoutes) != 2 {
		t.Errorf("expected 2 matched routes, got %d", len(result.MatchedRoutes))
	}
}

func TestMatch_Unrouted(t *testing.T) {
	alertStore := NewAlertStore()
	matchFn := newMatchFunc(alertStore)

	route := Route{
		ID:         "route-1",
		Conditions: Conditions{Severity: []string{"critical"}},
		Target:     Target{Type: "slack", Channel: "#oncall"},
		Priority:   10,
	}

	alert := Alert{
		ID: "alert-1", Severity: "info", Service: "payment-api",
		Timestamp: "2026-04-23T12:00:00Z",
	}

	result := matchFn(alert, []Route{route})

	if result.RoutedTo != nil {
		t.Error("expected routed_to to be nil")
	}
	if result.Suppressed {
		t.Error("expected suppressed false")
	}
	if result.MatchedRoutes == nil {
		t.Fatal("expected matched_routes to be non-nil empty slice")
	}
	if len(result.MatchedRoutes) != 0 {
		t.Errorf("expected 0 matched routes, got %d", len(result.MatchedRoutes))
	}
	if result.EvaluationDetails.RoutesMatched != 0 {
		t.Errorf("expected 0 matched, got %d", result.EvaluationDetails.RoutesMatched)
	}
}

func TestMatch_ActiveHoursFiltering(t *testing.T) {
	alertStore := NewAlertStore()
	matchFn := newMatchFunc(alertStore)

	route := Route{
		ID:         "route-1",
		Conditions: Conditions{Severity: []string{"critical"}},
		Target:     Target{Type: "slack", Channel: "#oncall"},
		Priority:   10,
		ActiveHours: &ActiveHours{
			Timezone: "UTC",
			Start:    "09:00",
			End:      "17:00",
		},
	}

	// Alert at 20:00 UTC - outside active hours
	alert := Alert{
		ID: "alert-1", Severity: "critical", Service: "payment-api",
		Timestamp: "2026-04-23T20:00:00Z",
	}

	result := matchFn(alert, []Route{route})

	if result.RoutedTo != nil {
		t.Error("expected route to be excluded by active hours")
	}
	if len(result.MatchedRoutes) != 0 {
		t.Errorf("expected 0 matched routes, got %d", len(result.MatchedRoutes))
	}
}

func TestMatch_Suppression(t *testing.T) {
	alertStore := NewAlertStore()
	matchFn := newMatchFunc(alertStore)

	route := Route{
		ID:                       "route-1",
		Conditions:               Conditions{Severity: []string{"critical"}},
		Target:                   Target{Type: "slack", Channel: "#oncall"},
		Priority:                 10,
		SuppressionWindowSeconds: 300,
	}

	// Store a previous alert that was routed through this route
	alertStore.Put(AlertRecord{
		Alert: Alert{
			ID: "prev-alert", Severity: "critical", Service: "payment-api",
			Timestamp: "2026-04-23T12:00:00Z",
		},
		MatchResult: MatchResult{
			RoutedTo:      &RoutedTarget{RouteID: "route-1", Target: route.Target},
			Suppressed:    false,
			MatchedRoutes: []string{"route-1"},
		},
	})

	// New alert 2 minutes later (within 300s window)
	alert := Alert{
		ID: "alert-1", Severity: "critical", Service: "payment-api",
		Timestamp: "2026-04-23T12:02:00Z",
	}

	result := matchFn(alert, []Route{route})

	if !result.Suppressed {
		t.Error("expected alert to be suppressed")
	}
	if result.SuppressionReason == "" {
		t.Error("expected suppression reason to be set")
	}
	if result.RoutedTo == nil {
		t.Fatal("expected routed_to to still be set")
	}
	if result.RoutedTo.RouteID != "route-1" {
		t.Errorf("expected route-1, got %s", result.RoutedTo.RouteID)
	}
	if !result.EvaluationDetails.SuppressionApplied {
		t.Error("expected suppression_applied true")
	}

	// Verify suppression reason format
	alertTime, _ := time.Parse(time.RFC3339, alert.Timestamp)
	suppressUntil := alertTime.Add(time.Duration(route.SuppressionWindowSeconds) * time.Second)
	expectedReason := "Alert for service 'payment-api' on route 'route-1' suppressed until " + suppressUntil.Format(time.RFC3339)
	if result.SuppressionReason != expectedReason {
		t.Errorf("expected reason %q, got %q", expectedReason, result.SuppressionReason)
	}
}

func TestMatch_SuppressionExpired(t *testing.T) {
	alertStore := NewAlertStore()
	matchFn := newMatchFunc(alertStore)

	route := Route{
		ID:                       "route-1",
		Conditions:               Conditions{Severity: []string{"critical"}},
		Target:                   Target{Type: "slack", Channel: "#oncall"},
		Priority:                 10,
		SuppressionWindowSeconds: 300,
	}

	// Store a previous alert that was routed through this route
	alertStore.Put(AlertRecord{
		Alert: Alert{
			ID: "prev-alert", Severity: "critical", Service: "payment-api",
			Timestamp: "2026-04-23T12:00:00Z",
		},
		MatchResult: MatchResult{
			RoutedTo:      &RoutedTarget{RouteID: "route-1", Target: route.Target},
			Suppressed:    false,
			MatchedRoutes: []string{"route-1"},
		},
	})

	// New alert 10 minutes later (outside 300s window)
	alert := Alert{
		ID: "alert-1", Severity: "critical", Service: "payment-api",
		Timestamp: "2026-04-23T12:10:00Z",
	}

	result := matchFn(alert, []Route{route})

	if result.Suppressed {
		t.Error("expected alert NOT to be suppressed (window expired)")
	}
	if result.RoutedTo == nil {
		t.Fatal("expected routed_to to be set")
	}
	if result.RoutedTo.RouteID != "route-1" {
		t.Errorf("expected route-1, got %s", result.RoutedTo.RouteID)
	}
}

func TestMatch_OmittedConditionsMatchAll(t *testing.T) {
	alertStore := NewAlertStore()
	matchFn := newMatchFunc(alertStore)

	// Route with completely empty conditions should match any alert
	route := Route{
		ID:         "catch-all",
		Conditions: Conditions{},
		Target:     Target{Type: "webhook", URL: "https://example.com/hook"},
		Priority:   1,
	}

	alert := Alert{
		ID: "alert-1", Severity: "warning", Service: "random-service",
		Group: "something", Timestamp: "2026-04-23T12:00:00Z",
		Labels: map[string]string{"env": "prod"},
	}

	result := matchFn(alert, []Route{route})

	if result.RoutedTo == nil {
		t.Fatal("expected catch-all route to match")
	}
	if result.RoutedTo.RouteID != "catch-all" {
		t.Errorf("expected catch-all, got %s", result.RoutedTo.RouteID)
	}
}

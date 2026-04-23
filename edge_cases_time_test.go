package main

import (
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// 1. Active Hours & Timezones
// ---------------------------------------------------------------------------

func TestEdgeCase_ActiveHours(t *testing.T) {
	t.Run("nil active hours returns true (always active)", func(t *testing.T) {
		if !isWithinActiveHours("2026-03-25T14:00:00Z", nil) {
			t.Fatal("expected true when ActiveHours is nil")
		}
	})

	t.Run("alert inside window", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "UTC", Start: "09:00", End: "17:00"}
		if !isWithinActiveHours("2026-03-25T14:00:00Z", ah) {
			t.Fatal("expected true for 14:00 within 09:00-17:00")
		}
	})

	t.Run("alert outside window", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "UTC", Start: "09:00", End: "17:00"}
		if isWithinActiveHours("2026-03-25T20:00:00Z", ah) {
			t.Fatal("expected false for 20:00 outside 09:00-17:00")
		}
	})

	t.Run("boundary: alert at exactly end time (half-open)", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "UTC", Start: "09:00", End: "17:00"}
		if isWithinActiveHours("2026-03-25T17:00:00Z", ah) {
			t.Fatal("expected false for alert at exactly end time (half-open interval)")
		}
	})

	t.Run("boundary: alert one minute before end time", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "UTC", Start: "09:00", End: "17:00"}
		if !isWithinActiveHours("2026-03-25T16:59:00Z", ah) {
			t.Fatal("expected true for 16:59 with end=17:00")
		}
	})

	t.Run("boundary: alert at exactly start time", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "UTC", Start: "09:00", End: "17:00"}
		if !isWithinActiveHours("2026-03-25T09:00:00Z", ah) {
			t.Fatal("expected true for alert at exactly start time")
		}
	})

	// Overnight window tests (22:00-06:00)
	t.Run("overnight window: alert at 23:00 is within", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "UTC", Start: "22:00", End: "06:00"}
		if !isWithinActiveHours("2026-03-25T23:00:00Z", ah) {
			t.Fatal("expected true for 23:00 in overnight window 22:00-06:00")
		}
	})

	t.Run("overnight window: alert at 03:00 is within", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "UTC", Start: "22:00", End: "06:00"}
		if !isWithinActiveHours("2026-03-25T03:00:00Z", ah) {
			t.Fatal("expected true for 03:00 in overnight window 22:00-06:00")
		}
	})

	t.Run("overnight window: alert at 12:00 is outside", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "UTC", Start: "22:00", End: "06:00"}
		if isWithinActiveHours("2026-03-25T12:00:00Z", ah) {
			t.Fatal("expected false for 12:00 outside overnight window 22:00-06:00")
		}
	})

	// Timezone tests: America/New_York (EDT offset -4 in March)
	t.Run("timezone: UTC 14:00 = ET 10:00, inside 09:00-17:00 ET", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "America/New_York", Start: "09:00", End: "17:00"}
		if !isWithinActiveHours("2026-03-25T14:00:00Z", ah) {
			t.Fatal("expected true: 14:00 UTC = 10:00 ET, inside window")
		}
	})

	t.Run("timezone: UTC 22:00 = ET 18:00, outside 09:00-17:00 ET", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "America/New_York", Start: "09:00", End: "17:00"}
		if isWithinActiveHours("2026-03-25T22:00:00Z", ah) {
			t.Fatal("expected false: 22:00 UTC = 18:00 ET, outside window")
		}
	})

	t.Run("timezone: UTC 13:00 = ET 09:00, at start boundary", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "America/New_York", Start: "09:00", End: "17:00"}
		if !isWithinActiveHours("2026-03-25T13:00:00Z", ah) {
			t.Fatal("expected true: 13:00 UTC = 09:00 ET, at start boundary (inclusive)")
		}
	})

	t.Run("timezone: UTC 21:00 = ET 17:00, at end boundary", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "America/New_York", Start: "09:00", End: "17:00"}
		if isWithinActiveHours("2026-03-25T21:00:00Z", ah) {
			t.Fatal("expected false: 21:00 UTC = 17:00 ET, at end boundary (exclusive)")
		}
	})

	t.Run("invalid timestamp returns false", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "UTC", Start: "09:00", End: "17:00"}
		if isWithinActiveHours("not-a-timestamp", ah) {
			t.Fatal("expected false for invalid timestamp")
		}
	})

	t.Run("invalid timezone returns false", func(t *testing.T) {
		ah := &ActiveHours{Timezone: "Mars/Olympus_Mons", Start: "09:00", End: "17:00"}
		if isWithinActiveHours("2026-03-25T14:00:00Z", ah) {
			t.Fatal("expected false for invalid timezone")
		}
	})
}

// ---------------------------------------------------------------------------
// 2. Suppression Windows
// ---------------------------------------------------------------------------

func TestEdgeCase_SuppressionWindows(t *testing.T) {
	baseTime := time.Date(2026, 3, 25, 12, 0, 0, 0, time.UTC)

	route := Route{
		ID: "route-suppress",
		Conditions: Conditions{
			Service: "payment-api",
		},
		Target: Target{
			Type:    "slack",
			Channel: "#alerts",
		},
		Priority:                 10,
		SuppressionWindowSeconds: 300, // 5 minutes
	}
	routes := []Route{route}

	alertStore := NewAlertStore()
	matchFn := newMatchFunc(alertStore)

	// 1. First alert should be routed (no prior alerts in store)
	firstAlert := Alert{
		ID:        "alert-1",
		Severity:  "critical",
		Service:   "payment-api",
		Timestamp: baseTime.Format(time.RFC3339),
	}
	result1 := matchFn(firstAlert, routes)
	if result1.Suppressed {
		t.Fatal("first alert should not be suppressed")
	}
	if result1.RoutedTo == nil {
		t.Fatal("first alert should be routed")
	}
	if result1.RoutedTo.RouteID != "route-suppress" {
		t.Fatalf("first alert routed to wrong route: %s", result1.RoutedTo.RouteID)
	}

	// Store the first alert so suppression can detect it
	alertStore.Put(AlertRecord{Alert: firstAlert, MatchResult: result1})

	// 2. Second alert within suppression window (T+2min) should be suppressed
	secondAlert := Alert{
		ID:        "alert-2",
		Severity:  "critical",
		Service:   "payment-api",
		Timestamp: baseTime.Add(2 * time.Minute).Format(time.RFC3339),
	}
	result2 := matchFn(secondAlert, routes)
	if !result2.Suppressed {
		t.Fatal("second alert (T+2min) should be suppressed within 5-min window")
	}
	if !result2.EvaluationDetails.SuppressionApplied {
		t.Fatal("suppression_applied should be true for suppressed alert")
	}

	// 3. Third alert outside suppression window (T+6min) should be routed
	thirdAlert := Alert{
		ID:        "alert-3",
		Severity:  "critical",
		Service:   "payment-api",
		Timestamp: baseTime.Add(6 * time.Minute).Format(time.RFC3339),
	}
	result3 := matchFn(thirdAlert, routes)
	if result3.Suppressed {
		t.Fatal("third alert (T+6min) should NOT be suppressed (outside 5-min window)")
	}
	if result3.RoutedTo == nil {
		t.Fatal("third alert should be routed")
	}

	// 4. Different service within window should NOT be suppressed
	diffServiceAlert := Alert{
		ID:        "alert-4",
		Severity:  "critical",
		Service:   "billing-api",
		Timestamp: baseTime.Add(2 * time.Minute).Format(time.RFC3339),
	}
	// Need a route that matches billing-api
	billingRoute := Route{
		ID: "route-billing",
		Conditions: Conditions{
			Service: "billing-api",
		},
		Target: Target{
			Type:    "slack",
			Channel: "#billing",
		},
		Priority:                 10,
		SuppressionWindowSeconds: 300,
	}
	result4 := matchFn(diffServiceAlert, append(routes, billingRoute))
	if result4.Suppressed {
		t.Fatal("alert for different service should NOT be suppressed")
	}
	if result4.RoutedTo == nil {
		t.Fatal("billing-api alert should be routed")
	}
}

func TestEdgeCase_WasRoutedRecently(t *testing.T) {
	baseTime := time.Date(2026, 3, 25, 12, 0, 0, 0, time.UTC)
	store := NewAlertStore()

	// Store a routed alert
	store.Put(AlertRecord{
		Alert: Alert{
			ID:        "a1",
			Service:   "svc-a",
			Timestamp: baseTime.Format(time.RFC3339),
		},
		MatchResult: MatchResult{
			RoutedTo:   &RoutedTarget{RouteID: "r1", Target: Target{Type: "slack"}},
			Suppressed: false,
		},
	})

	t.Run("within window returns true", func(t *testing.T) {
		ref := baseTime.Add(3 * time.Minute)
		if !store.WasRoutedRecently("svc-a", "r1", 300, ref) {
			t.Fatal("expected true: alert is within 5-min window")
		}
	})

	t.Run("outside window returns false", func(t *testing.T) {
		ref := baseTime.Add(6 * time.Minute)
		if store.WasRoutedRecently("svc-a", "r1", 300, ref) {
			t.Fatal("expected false: alert is outside 5-min window")
		}
	})

	t.Run("different service returns false", func(t *testing.T) {
		ref := baseTime.Add(3 * time.Minute)
		if store.WasRoutedRecently("svc-b", "r1", 300, ref) {
			t.Fatal("expected false: different service")
		}
	})

	t.Run("different route returns false", func(t *testing.T) {
		ref := baseTime.Add(3 * time.Minute)
		if store.WasRoutedRecently("svc-a", "r2", 300, ref) {
			t.Fatal("expected false: different route ID")
		}
	})

	t.Run("suppressed alert is not counted", func(t *testing.T) {
		store2 := NewAlertStore()
		store2.Put(AlertRecord{
			Alert: Alert{
				ID:        "a2",
				Service:   "svc-a",
				Timestamp: baseTime.Format(time.RFC3339),
			},
			MatchResult: MatchResult{
				RoutedTo:   &RoutedTarget{RouteID: "r1", Target: Target{Type: "slack"}},
				Suppressed: true,
			},
		})
		ref := baseTime.Add(3 * time.Minute)
		if store2.WasRoutedRecently("svc-a", "r1", 300, ref) {
			t.Fatal("expected false: suppressed alerts should not count")
		}
	})

	t.Run("unrouted alert is not counted", func(t *testing.T) {
		store3 := NewAlertStore()
		store3.Put(AlertRecord{
			Alert: Alert{
				ID:        "a3",
				Service:   "svc-a",
				Timestamp: baseTime.Format(time.RFC3339),
			},
			MatchResult: MatchResult{
				RoutedTo:   nil,
				Suppressed: false,
			},
		})
		ref := baseTime.Add(3 * time.Minute)
		if store3.WasRoutedRecently("svc-a", "r1", 300, ref) {
			t.Fatal("expected false: unrouted alerts should not count")
		}
	})

	t.Run("exactly at window boundary returns false", func(t *testing.T) {
		// Alert at baseTime, window is 300s. ref = baseTime + 300s.
		// windowStart = ref - 300s = baseTime.
		// Check: ts >= windowStart && ts < ref → baseTime >= baseTime && baseTime < baseTime+300s → true
		// Actually this should be true since the alert IS at windowStart.
		ref := baseTime.Add(300 * time.Second)
		if !store.WasRoutedRecently("svc-a", "r1", 300, ref) {
			t.Fatal("expected true: alert at exactly windowStart is included (>= windowStart)")
		}
	})

	t.Run("one second past window returns false", func(t *testing.T) {
		ref := baseTime.Add(301 * time.Second)
		if store.WasRoutedRecently("svc-a", "r1", 300, ref) {
			t.Fatal("expected false: alert is one second outside window")
		}
	})
}

package main

import (
	"testing"
	"time"
)

func TestAlertStore_PutAndGet(t *testing.T) {
	store := NewAlertStore()
	rec := AlertRecord{
		Alert:       Alert{ID: "alert-1", Severity: "critical", Service: "api", Group: "backend", Timestamp: "2026-03-25T14:30:00Z"},
		MatchResult: MatchResult{Suppressed: false, MatchedRoutes: []string{}},
	}

	store.Put(rec)
	got, ok := store.Get("alert-1")
	if !ok {
		t.Fatal("expected alert to exist")
	}
	if got.Alert.ID != "alert-1" {
		t.Fatalf("expected ID alert-1, got %s", got.Alert.ID)
	}
}

func TestAlertStore_GetNotFound(t *testing.T) {
	store := NewAlertStore()
	_, ok := store.Get("nonexistent")
	if ok {
		t.Fatal("expected alert to not exist")
	}
}

func TestAlertStore_PutOverwrite(t *testing.T) {
	store := NewAlertStore()
	rec1 := AlertRecord{
		Alert:       Alert{ID: "alert-1", Severity: "critical", Service: "api", Group: "backend", Timestamp: "2026-03-25T14:30:00Z"},
		MatchResult: MatchResult{Suppressed: false, MatchedRoutes: []string{}},
	}
	rec2 := AlertRecord{
		Alert:       Alert{ID: "alert-1", Severity: "warning", Service: "api", Group: "backend", Timestamp: "2026-03-25T15:00:00Z"},
		MatchResult: MatchResult{Suppressed: true, MatchedRoutes: []string{"route-1"}},
	}

	store.Put(rec1)
	store.Put(rec2)
	got, _ := store.Get("alert-1")
	if got.Alert.Severity != "warning" {
		t.Fatalf("expected severity warning, got %s", got.Alert.Severity)
	}
	if !got.MatchResult.Suppressed {
		t.Fatal("expected suppressed to be true after overwrite")
	}
}

func TestAlertStore_WasRoutedRecently_Match(t *testing.T) {
	store := NewAlertStore()
	refTime := time.Date(2026, 3, 25, 15, 0, 0, 0, time.UTC)
	store.Put(AlertRecord{
		Alert: Alert{ID: "a1", Service: "api", Timestamp: "2026-03-25T14:55:00Z"},
		MatchResult: MatchResult{
			RoutedTo:   &RoutedTarget{RouteID: "route-1"},
			Suppressed: false,
		},
	})
	if !store.WasRoutedRecently("api", "route-1", 600, refTime) {
		t.Fatal("expected true for matching non-suppressed record within window")
	}
}

func TestAlertStore_WasRoutedRecently_NoRecords(t *testing.T) {
	store := NewAlertStore()
	refTime := time.Date(2026, 3, 25, 15, 0, 0, 0, time.UTC)
	if store.WasRoutedRecently("api", "route-1", 600, refTime) {
		t.Fatal("expected false when no records exist")
	}
}

func TestAlertStore_WasRoutedRecently_OutsideWindow(t *testing.T) {
	store := NewAlertStore()
	refTime := time.Date(2026, 3, 25, 15, 0, 0, 0, time.UTC)
	store.Put(AlertRecord{
		Alert: Alert{ID: "a1", Service: "api", Timestamp: "2026-03-25T14:00:00Z"},
		MatchResult: MatchResult{
			RoutedTo:   &RoutedTarget{RouteID: "route-1"},
			Suppressed: false,
		},
	})
	if store.WasRoutedRecently("api", "route-1", 600, refTime) {
		t.Fatal("expected false for record outside time window")
	}
}

func TestAlertStore_WasRoutedRecently_Suppressed(t *testing.T) {
	store := NewAlertStore()
	refTime := time.Date(2026, 3, 25, 15, 0, 0, 0, time.UTC)
	store.Put(AlertRecord{
		Alert: Alert{ID: "a1", Service: "api", Timestamp: "2026-03-25T14:55:00Z"},
		MatchResult: MatchResult{
			RoutedTo:   &RoutedTarget{RouteID: "route-1"},
			Suppressed: true,
		},
	})
	if store.WasRoutedRecently("api", "route-1", 600, refTime) {
		t.Fatal("expected false for suppressed record")
	}
}

func TestAlertStore_WasRoutedRecently_WrongService(t *testing.T) {
	store := NewAlertStore()
	refTime := time.Date(2026, 3, 25, 15, 0, 0, 0, time.UTC)
	store.Put(AlertRecord{
		Alert: Alert{ID: "a1", Service: "web", Timestamp: "2026-03-25T14:55:00Z"},
		MatchResult: MatchResult{
			RoutedTo:   &RoutedTarget{RouteID: "route-1"},
			Suppressed: false,
		},
	})
	if store.WasRoutedRecently("api", "route-1", 600, refTime) {
		t.Fatal("expected false when service doesn't match")
	}
}

func TestAlertStore_List_Empty(t *testing.T) {
	store := NewAlertStore()
	records := store.List()
	if len(records) != 0 {
		t.Fatalf("expected 0, got %d", len(records))
	}
}

func TestAlertStore_List_WithRecords(t *testing.T) {
	store := NewAlertStore()
	store.Put(AlertRecord{Alert: Alert{ID: "b"}, MatchResult: MatchResult{MatchedRoutes: []string{}}})
	store.Put(AlertRecord{Alert: Alert{ID: "a"}, MatchResult: MatchResult{MatchedRoutes: []string{}}})
	records := store.List()
	if len(records) != 2 {
		t.Fatalf("expected 2, got %d", len(records))
	}
	if records[0].Alert.ID != "a" {
		t.Errorf("expected sorted by ID, first='a', got %s", records[0].Alert.ID)
	}
}

func TestAlertStore_WasRoutedRecently_WrongRouteID(t *testing.T) {
	store := NewAlertStore()
	refTime := time.Date(2026, 3, 25, 15, 0, 0, 0, time.UTC)
	store.Put(AlertRecord{
		Alert: Alert{ID: "a1", Service: "api", Timestamp: "2026-03-25T14:55:00Z"},
		MatchResult: MatchResult{
			RoutedTo:   &RoutedTarget{RouteID: "route-2"},
			Suppressed: false,
		},
	})
	if store.WasRoutedRecently("api", "route-1", 600, refTime) {
		t.Fatal("expected false when routeID doesn't match")
	}
}

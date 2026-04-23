package main

import "testing"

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

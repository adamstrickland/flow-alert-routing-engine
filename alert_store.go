package main

import (
	"sort"
	"sync"
	"time"
)

// AlertStore is a concurrency-safe in-memory store for alert records.
type AlertStore struct {
	mu     sync.RWMutex
	alerts map[string]AlertRecord
}

func NewAlertStore() *AlertStore {
	return &AlertStore{alerts: make(map[string]AlertRecord)}
}

// Put inserts or replaces an alert record.
func (s *AlertStore) Put(rec AlertRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alerts[rec.Alert.ID] = rec
}

// Reset removes all alert records.
func (s *AlertStore) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alerts = make(map[string]AlertRecord)
}

// Get retrieves an alert record by ID.
func (s *AlertStore) Get(id string) (AlertRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.alerts[id]
	return rec, ok
}

// List returns all alert records sorted by alert ID.
func (s *AlertStore) List() []AlertRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]AlertRecord, 0, len(s.alerts))
	for _, rec := range s.alerts {
		out = append(out, rec)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Alert.ID < out[j].Alert.ID
	})
	return out
}

// WasRoutedRecently returns true if any stored alert for the given service was
// routed (not suppressed) through the specified route within windowSeconds
// before refTime.
func (s *AlertStore) WasRoutedRecently(service, routeID string, windowSeconds int, refTime time.Time) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	windowStart := refTime.Add(-time.Duration(windowSeconds) * time.Second)

	for _, rec := range s.alerts {
		if rec.Alert.Service != service {
			continue
		}
		if rec.MatchResult.Suppressed {
			continue
		}
		if rec.MatchResult.RoutedTo == nil {
			continue
		}
		if rec.MatchResult.RoutedTo.RouteID != routeID {
			continue
		}
		ts, err := time.Parse(time.RFC3339, rec.Alert.Timestamp)
		if err != nil {
			continue
		}
		// Check ts is in [windowStart, refTime)
		if !ts.Before(windowStart) && ts.Before(refTime) {
			return true
		}
	}
	return false
}

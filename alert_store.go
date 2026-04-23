package main

import "sync"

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

// Get retrieves an alert record by ID.
func (s *AlertStore) Get(id string) (AlertRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.alerts[id]
	return rec, ok
}

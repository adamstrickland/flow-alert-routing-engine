package main

import "sync"

// RouteStore is a concurrency-safe in-memory store for routes.
type RouteStore struct {
	mu     sync.RWMutex
	routes map[string]Route
}

func NewRouteStore() *RouteStore {
	return &RouteStore{routes: make(map[string]Route)}
}

// Put inserts or replaces a route. Returns true if the route was newly created.
func (s *RouteStore) Put(route Route) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.routes[route.ID]
	s.routes[route.ID] = route
	return !exists
}

// List returns all routes.
func (s *RouteStore) List() []Route {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Route, 0, len(s.routes))
	for _, r := range s.routes {
		out = append(out, r)
	}
	return out
}

// Reset removes all routes.
func (s *RouteStore) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.routes = make(map[string]Route)
}

// Delete removes a route by ID. Returns true if the route existed.
func (s *RouteStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.routes[id]
	if exists {
		delete(s.routes, id)
	}
	return exists
}

package main

import "net/http"

func newRouter(store *RouteStore) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /routes", handleCreateRoute(store))
	mux.HandleFunc("GET /routes", handleListRoutes(store))
	mux.HandleFunc("DELETE /routes/{id}", handleDeleteRoute(store))
	mux.HandleFunc("POST /alerts", notImplemented)
	mux.HandleFunc("GET /alerts/{id}", notImplemented)
	mux.HandleFunc("GET /alerts", notImplemented)
	mux.HandleFunc("GET /stats", notImplemented)
	mux.HandleFunc("POST /test", notImplemented)
	mux.HandleFunc("POST /reset", notImplemented)

	return mux
}

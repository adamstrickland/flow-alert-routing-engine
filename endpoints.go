package main

import "net/http"

func newRouter(routeStore *RouteStore, alertStore *AlertStore, matchFn MatchFunc) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /routes", handleCreateRoute(routeStore))
	mux.HandleFunc("GET /routes", handleListRoutes(routeStore))
	mux.HandleFunc("DELETE /routes/{id}", handleDeleteRoute(routeStore))
	mux.HandleFunc("POST /alerts", handleCreateAlert(alertStore, routeStore, matchFn))
	mux.HandleFunc("GET /alerts/{id}", handleGetAlert(alertStore))
	mux.HandleFunc("GET /alerts", handleListAlerts(alertStore))
	mux.HandleFunc("GET /stats", handleGetStats(alertStore))
	mux.HandleFunc("POST /test", handleTestAlert(routeStore, matchFn))
	mux.HandleFunc("POST /reset", handleReset(routeStore, alertStore))

	return mux
}

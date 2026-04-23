package main

import "net/http"

func newRouter() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /routes", notImplemented)
	mux.HandleFunc("GET /routes", notImplemented)
	mux.HandleFunc("DELETE /routes/{id}", notImplemented)
	mux.HandleFunc("POST /alerts", notImplemented)
	mux.HandleFunc("GET /alerts/{id}", notImplemented)
	mux.HandleFunc("GET /alerts", notImplemented)
	mux.HandleFunc("GET /stats", notImplemented)
	mux.HandleFunc("POST /test", notImplemented)
	mux.HandleFunc("POST /reset", notImplemented)

	return mux
}

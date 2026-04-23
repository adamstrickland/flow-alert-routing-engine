package main

import (
	"encoding/json"
	"net/http"
)

type errorResponse struct {
	Error string `json:"error"`
}

type createRouteResponse struct {
	ID      string `json:"id"`
	Created bool   `json:"created"`
}

type listRoutesResponse struct {
	Routes []Route `json:"routes"`
}

type deleteRouteResponse struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

func notImplemented(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	json.NewEncoder(w).Encode(errorResponse{Error: "not implemented"})
}

func handleCreateRoute(store *RouteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var route Route
		if err := json.NewDecoder(r.Body).Decode(&route); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(errorResponse{Error: "invalid JSON"})
			return
		}

		created := store.Put(route)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(createRouteResponse{ID: route.ID, Created: created})
	}
}

func handleListRoutes(store *RouteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		routes := store.List()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(listRoutesResponse{Routes: routes})
	}
}

func handleDeleteRoute(store *RouteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		deleted := store.Delete(id)

		w.Header().Set("Content-Type", "application/json")
		if !deleted {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(errorResponse{Error: "route not found"})
			return
		}

		json.NewEncoder(w).Encode(deleteRouteResponse{ID: id, Deleted: true})
	}
}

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

type alertResponse struct {
	AlertID           string            `json:"alert_id"`
	RoutedTo          *RoutedTarget     `json:"routed_to"`
	Suppressed        bool              `json:"suppressed"`
	SuppressionReason string            `json:"suppression_reason,omitempty"`
	MatchedRoutes     []string          `json:"matched_routes"`
	EvaluationDetails EvaluationDetails `json:"evaluation_details"`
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

func handleCreateAlert(alertStore *AlertStore, routeStore *RouteStore, matchFn MatchFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var alert Alert
		if err := json.NewDecoder(r.Body).Decode(&alert); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(errorResponse{Error: "invalid JSON"})
			return
		}

		result := matchFn(alert, routeStore.List())

		alertStore.Put(AlertRecord{Alert: alert, MatchResult: result})

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(alertResponse{
			AlertID:           alert.ID,
			RoutedTo:          result.RoutedTo,
			Suppressed:        result.Suppressed,
			SuppressionReason: result.SuppressionReason,
			MatchedRoutes:     result.MatchedRoutes,
			EvaluationDetails: result.EvaluationDetails,
		})
	}
}

func handleTestAlert(routeStore *RouteStore, matchFn MatchFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var alert Alert
		if err := json.NewDecoder(r.Body).Decode(&alert); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(errorResponse{Error: "invalid JSON"})
			return
		}

		result := matchFn(alert, routeStore.List())

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(alertResponse{
			AlertID:           alert.ID,
			RoutedTo:          result.RoutedTo,
			Suppressed:        result.Suppressed,
			SuppressionReason: result.SuppressionReason,
			MatchedRoutes:     result.MatchedRoutes,
			EvaluationDetails: result.EvaluationDetails,
		})
	}
}

func handleGetAlert(alertStore *AlertStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		rec, ok := alertStore.Get(id)
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(errorResponse{Error: "alert not found"})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(alertResponse{
			AlertID:           rec.Alert.ID,
			RoutedTo:          rec.MatchResult.RoutedTo,
			Suppressed:        rec.MatchResult.Suppressed,
			SuppressionReason: rec.MatchResult.SuppressionReason,
			MatchedRoutes:     rec.MatchResult.MatchedRoutes,
			EvaluationDetails: rec.MatchResult.EvaluationDetails,
		})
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

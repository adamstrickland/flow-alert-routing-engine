package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

type listAlertsResponse struct {
	Alerts []alertResponse `json:"alerts"`
	Total  int             `json:"total"`
}

type routeStatsEntry struct {
	TotalMatched    int `json:"total_matched"`
	TotalRouted     int `json:"total_routed"`
	TotalSuppressed int `json:"total_suppressed"`
}

type statsResponse struct {
	TotalAlertsProcessed int                        `json:"total_alerts_processed"`
	TotalRouted          int                        `json:"total_routed"`
	TotalSuppressed      int                        `json:"total_suppressed"`
	TotalUnrouted        int                        `json:"total_unrouted"`
	BySeverity           map[string]int             `json:"by_severity"`
	ByRoute              map[string]routeStatsEntry `json:"by_route"`
	ByService            map[string]int             `json:"by_service"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(errorResponse{Error: msg})
}

func decodeJSON(r io.Reader, v any) string {
	if err := json.NewDecoder(r).Decode(v); err != nil {
		var ute *json.UnmarshalTypeError
		if errors.As(err, &ute) {
			return fmt.Sprintf("%s must be %s", ute.Field, friendlyType(ute.Type.Kind().String()))
		}
		return "invalid JSON"
	}
	return ""
}

func friendlyType(kind string) string {
	switch kind {
	case "int", "int8", "int16", "int32", "int64":
		return "an integer"
	case "float32", "float64":
		return "a number"
	case "string":
		return "a string"
	case "bool":
		return "a boolean"
	default:
		return kind
	}
}

func notImplemented(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	json.NewEncoder(w).Encode(errorResponse{Error: "not implemented"})
}

func handleCreateRoute(store *RouteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var route Route
		if errMsg := decodeJSON(r.Body, &route); errMsg != "" {
			writeError(w, http.StatusBadRequest, errMsg)
			return
		}
		if errMsg := validateRoute(route); errMsg != "" {
			writeError(w, http.StatusBadRequest, errMsg)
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
		if errMsg := decodeJSON(r.Body, &alert); errMsg != "" {
			writeError(w, http.StatusBadRequest, errMsg)
			return
		}
		if errMsg := validateAlert(alert); errMsg != "" {
			writeError(w, http.StatusBadRequest, errMsg)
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
		if errMsg := decodeJSON(r.Body, &alert); errMsg != "" {
			writeError(w, http.StatusBadRequest, errMsg)
			return
		}
		if errMsg := validateAlert(alert); errMsg != "" {
			writeError(w, http.StatusBadRequest, errMsg)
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

func handleListAlerts(alertStore *AlertStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		records := alertStore.List()
		q := r.URL.Query()

		filtered := make([]AlertRecord, 0, len(records))
		for _, rec := range records {
			if v := q.Get("service"); v != "" && rec.Alert.Service != v {
				continue
			}
			if v := q.Get("severity"); v != "" && rec.Alert.Severity != v {
				continue
			}
			if v := q.Get("routed"); v != "" {
				isRouted := len(rec.MatchResult.MatchedRoutes) > 0
				if (v == "true") != isRouted {
					continue
				}
			}
			if v := q.Get("suppressed"); v != "" {
				if (v == "true") != rec.MatchResult.Suppressed {
					continue
				}
			}
			filtered = append(filtered, rec)
		}

		alerts := make([]alertResponse, len(filtered))
		for i, rec := range filtered {
			alerts[i] = alertResponse{
				AlertID:           rec.Alert.ID,
				RoutedTo:          rec.MatchResult.RoutedTo,
				Suppressed:        rec.MatchResult.Suppressed,
				SuppressionReason: rec.MatchResult.SuppressionReason,
				MatchedRoutes:     rec.MatchResult.MatchedRoutes,
				EvaluationDetails: rec.MatchResult.EvaluationDetails,
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(listAlertsResponse{Alerts: alerts, Total: len(alerts)})
	}
}

func handleGetStats(alertStore *AlertStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		records := alertStore.List()

		stats := statsResponse{
			BySeverity: make(map[string]int),
			ByRoute:    make(map[string]routeStatsEntry),
			ByService:  make(map[string]int),
		}
		stats.TotalAlertsProcessed = len(records)

		for _, rec := range records {
			stats.BySeverity[rec.Alert.Severity]++
			stats.ByService[rec.Alert.Service]++

			for _, routeID := range rec.MatchResult.MatchedRoutes {
				entry := stats.ByRoute[routeID]
				entry.TotalMatched++
				if rec.MatchResult.Suppressed {
					entry.TotalSuppressed++
				} else if rec.MatchResult.RoutedTo != nil && rec.MatchResult.RoutedTo.RouteID == routeID {
					entry.TotalRouted++
				}
				stats.ByRoute[routeID] = entry
			}

			if rec.MatchResult.Suppressed {
				stats.TotalSuppressed++
			} else if rec.MatchResult.RoutedTo != nil {
				stats.TotalRouted++
			} else {
				stats.TotalUnrouted++
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats)
	}
}

type resetResponse struct {
	Status string `json:"status"`
}

func handleReset(routeStore *RouteStore, alertStore *AlertStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		routeStore.Reset()
		alertStore.Reset()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resetResponse{Status: "ok"})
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

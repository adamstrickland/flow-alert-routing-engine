package main

import (
	"fmt"
	"path"
	"sort"
	"time"
)

// stubMatchFunc is the default match function that returns unrouted for all alerts.
// It will be replaced by real route matching in a future implementation.
func stubMatchFunc(alert Alert, routes []Route) MatchResult {
	return MatchResult{
		RoutedTo:      nil,
		Suppressed:    false,
		MatchedRoutes: []string{},
		EvaluationDetails: EvaluationDetails{
			TotalRoutesEvaluated: len(routes),
			RoutesMatched:        0,
			RoutesNotMatched:     len(routes),
			SuppressionApplied:   false,
		},
	}
}

// newMatchFunc returns a MatchFunc that evaluates alerts against routes using
// the provided AlertStore for suppression checks.
func newMatchFunc(alertStore *AlertStore) MatchFunc {
	return func(alert Alert, routes []Route) MatchResult {
		var matched []Route

		for _, route := range routes {
			if !matchSeverity(alert, route.Conditions) {
				continue
			}
			if !matchService(alert, route.Conditions) {
				continue
			}
			if !matchGroup(alert, route.Conditions) {
				continue
			}
			if !matchLabels(alert, route.Conditions) {
				continue
			}
			if !isWithinActiveHours(alert.Timestamp, route.ActiveHours) {
				continue
			}
			matched = append(matched, route)
		}

		// Sort by priority descending
		sort.Slice(matched, func(i, j int) bool {
			return matched[i].Priority > matched[j].Priority
		})

		matchedIDs := make([]string, len(matched))
		for i, r := range matched {
			matchedIDs[i] = r.ID
		}

		// No matches: return unrouted
		if len(matched) == 0 {
			return MatchResult{
				RoutedTo:      nil,
				Suppressed:    false,
				MatchedRoutes: []string{},
				EvaluationDetails: EvaluationDetails{
					TotalRoutesEvaluated: len(routes),
					RoutesMatched:        0,
					RoutesNotMatched:     len(routes),
					SuppressionApplied:   false,
				},
			}
		}

		winner := matched[0]
		result := MatchResult{
			RoutedTo: &RoutedTarget{
				RouteID: winner.ID,
				Target:  winner.Target,
			},
			Suppressed:    false,
			MatchedRoutes: matchedIDs,
			EvaluationDetails: EvaluationDetails{
				TotalRoutesEvaluated: len(routes),
				RoutesMatched:        len(matched),
				RoutesNotMatched:     len(routes) - len(matched),
				SuppressionApplied:   false,
			},
		}

		// Check suppression
		if winner.SuppressionWindowSeconds > 0 {
			alertTime, err := time.Parse(time.RFC3339, alert.Timestamp)
			if err == nil && alertStore.WasRoutedRecently(alert.Service, winner.ID, winner.SuppressionWindowSeconds, alertTime) {
				suppressUntil := alertTime.Add(time.Duration(winner.SuppressionWindowSeconds) * time.Second)
				result.Suppressed = true
				result.SuppressionReason = fmt.Sprintf("Alert for service '%s' on route '%s' suppressed until %s", alert.Service, winner.ID, suppressUntil.Format(time.RFC3339))
				result.EvaluationDetails.SuppressionApplied = true
			}
		}

		return result
	}
}

// matchSeverity returns true if the alert's severity is in the condition's severity list,
// or if the condition's severity list is empty (match all).
func matchSeverity(alert Alert, cond Conditions) bool {
	if len(cond.Severity) == 0 {
		return true
	}
	for _, s := range cond.Severity {
		if alert.Severity == s {
			return true
		}
	}
	return false
}

// matchService returns true if the alert's service matches the condition's service pattern,
// or if the condition's service is empty (match all).
func matchService(alert Alert, cond Conditions) bool {
	if cond.Service == "" {
		return true
	}
	return matchWildcard(cond.Service, alert.Service)
}

// matchGroup returns true if the alert's group is in the condition's group list,
// or if the condition's group list is empty (match all).
func matchGroup(alert Alert, cond Conditions) bool {
	if len(cond.Group) == 0 {
		return true
	}
	for _, g := range cond.Group {
		if alert.Group == g {
			return true
		}
	}
	return false
}

// matchLabels returns true if every key/value in the condition's labels exists in the alert's labels,
// or if the condition's labels are empty/nil (match all).
func matchLabels(alert Alert, cond Conditions) bool {
	if len(cond.Labels) == 0 {
		return true
	}
	for k, v := range cond.Labels {
		if alert.Labels[k] != v {
			return false
		}
	}
	return true
}

// matchWildcard uses path.Match for platform-independent glob matching.
// Returns false on error.
func matchWildcard(pattern, value string) bool {
	matched, err := path.Match(pattern, value)
	if err != nil {
		return false
	}
	return matched
}

// isWithinActiveHours checks if the alert timestamp falls within the route's active hours.
// Returns true if ah is nil (always active). Returns false on any parse errors (fail-closed).
func isWithinActiveHours(alertTimestamp string, ah *ActiveHours) bool {
	if ah == nil {
		return true
	}

	alertTime, err := time.Parse(time.RFC3339, alertTimestamp)
	if err != nil {
		return false
	}

	loc, err := time.LoadLocation(ah.Timezone)
	if err != nil {
		return false
	}

	localTime := alertTime.In(loc)

	startParts, err := time.Parse("15:04", ah.Start)
	if err != nil {
		return false
	}
	endParts, err := time.Parse("15:04", ah.End)
	if err != nil {
		return false
	}

	y, m, d := localTime.Date()
	startTime := time.Date(y, m, d, startParts.Hour(), startParts.Minute(), 0, 0, loc)
	endTime := time.Date(y, m, d, endParts.Hour(), endParts.Minute(), 0, 0, loc)

	if startTime.Before(endTime) {
		// Normal window: start < end (e.g. 09:00-17:00)
		return !localTime.Before(startTime) && localTime.Before(endTime)
	}

	// Overnight window: start > end (e.g. 22:00-06:00)
	// Alert is within if it's >= start OR < end
	return !localTime.Before(startTime) || localTime.Before(endTime)
}

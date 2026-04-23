package main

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

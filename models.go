package main

// Route defines an alert routing rule.
type Route struct {
	ID                       string      `json:"id"`
	Conditions               Conditions  `json:"conditions"`
	Target                   Target      `json:"target"`
	Priority                 int         `json:"priority"`
	SuppressionWindowSeconds int         `json:"suppression_window_seconds,omitempty"`
	ActiveHours              *ActiveHours `json:"active_hours,omitempty"`
}

type Conditions struct {
	Severity []string          `json:"severity,omitempty"`
	Group    []string          `json:"group,omitempty"`
	Labels   map[string]string `json:"labels,omitempty"`
	Service  string            `json:"service,omitempty"`
}

type Target struct {
	Type       string            `json:"type"`
	Channel    string            `json:"channel,omitempty"`
	Address    string            `json:"address,omitempty"`
	ServiceKey string            `json:"service_key,omitempty"`
	URL        string            `json:"url,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
}

type ActiveHours struct {
	Timezone string `json:"timezone"`
	Start    string `json:"start"`
	End      string `json:"end"`
}

// Alert represents an incoming alert to be evaluated and routed.
type Alert struct {
	ID          string            `json:"id"`
	Severity    string            `json:"severity"`
	Service     string            `json:"service"`
	Group       string            `json:"group"`
	Description string            `json:"description,omitempty"`
	Timestamp   string            `json:"timestamp"`
	Labels      map[string]string `json:"labels,omitempty"`
}

// MatchResult holds the outcome of evaluating an alert against all routes.
type MatchResult struct {
	RoutedTo          *RoutedTarget     `json:"routed_to"`
	Suppressed        bool              `json:"suppressed"`
	SuppressionReason string            `json:"suppression_reason,omitempty"`
	MatchedRoutes     []string          `json:"matched_routes"`
	EvaluationDetails EvaluationDetails `json:"evaluation_details"`
}

// RoutedTarget identifies which route and target an alert was sent to.
type RoutedTarget struct {
	RouteID string `json:"route_id"`
	Target  Target `json:"target"`
}

// EvaluationDetails contains statistics about route evaluation.
type EvaluationDetails struct {
	TotalRoutesEvaluated int  `json:"total_routes_evaluated"`
	RoutesMatched        int  `json:"routes_matched"`
	RoutesNotMatched     int  `json:"routes_not_matched"`
	SuppressionApplied   bool `json:"suppression_applied"`
}

// AlertRecord bundles an alert with its evaluation result for storage.
type AlertRecord struct {
	Alert       Alert
	MatchResult MatchResult
}

// MatchFunc evaluates an alert against a set of routes.
type MatchFunc func(Alert, []Route) MatchResult

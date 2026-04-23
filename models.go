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

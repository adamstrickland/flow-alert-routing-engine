package main

import "testing"

func TestValidateRoute(t *testing.T) {
	tests := []struct {
		name    string
		route   Route
		wantErr string
	}{
		{
			name: "valid route",
			route: Route{
				ID:         "route-1",
				Conditions: Conditions{Severity: []string{"critical"}},
				Target:     Target{Type: "slack", Channel: "#oncall"},
				Priority:   10,
			},
			wantErr: "",
		},
		{
			name: "missing id",
			route: Route{
				Target:   Target{Type: "slack", Channel: "#oncall"},
				Priority: 10,
			},
			wantErr: "id is required",
		},
		{
			name: "missing target type",
			route: Route{
				ID:       "route-1",
				Priority: 10,
			},
			wantErr: "target.type is required",
		},
		{
			name: "invalid target type",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "sms"},
				Priority: 10,
			},
			wantErr: "target.type must be one of: slack, email, pagerduty, webhook",
		},
		{
			name: "slack missing channel",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "slack"},
				Priority: 10,
			},
			wantErr: "target.channel is required for slack",
		},
		{
			name: "email missing address",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "email"},
				Priority: 10,
			},
			wantErr: "target.address is required for email",
		},
		{
			name: "pagerduty missing service_key",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "pagerduty"},
				Priority: 10,
			},
			wantErr: "target.service_key is required for pagerduty",
		},
		{
			name: "webhook missing url",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "webhook"},
				Priority: 10,
			},
			wantErr: "target.url is required for webhook",
		},
		{
			name: "negative suppression_window_seconds",
			route: Route{
				ID:                       "route-1",
				Target:                   Target{Type: "slack", Channel: "#oncall"},
				Priority:                 10,
				SuppressionWindowSeconds: -1,
			},
			wantErr: "suppression_window_seconds must not be negative",
		},
		{
			name: "active_hours missing timezone",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "slack", Channel: "#oncall"},
				Priority: 10,
				ActiveHours: &ActiveHours{
					Start: "09:00",
					End:   "17:00",
				},
			},
			wantErr: "active_hours.timezone is required",
		},
		{
			name: "active_hours missing start",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "slack", Channel: "#oncall"},
				Priority: 10,
				ActiveHours: &ActiveHours{
					Timezone: "America/New_York",
					End:      "17:00",
				},
			},
			wantErr: "active_hours.start is required",
		},
		{
			name: "active_hours missing end",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "slack", Channel: "#oncall"},
				Priority: 10,
				ActiveHours: &ActiveHours{
					Timezone: "America/New_York",
					Start:    "09:00",
				},
			},
			wantErr: "active_hours.end is required",
		},
		{
			name: "active_hours invalid timezone",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "slack", Channel: "#oncall"},
				Priority: 10,
				ActiveHours: &ActiveHours{
					Timezone: "Not/A_Timezone",
					Start:    "09:00",
					End:      "17:00",
				},
			},
			wantErr: "active_hours.timezone is not a valid IANA timezone",
		},
		{
			name: "active_hours invalid start format",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "slack", Channel: "#oncall"},
				Priority: 10,
				ActiveHours: &ActiveHours{
					Timezone: "America/New_York",
					Start:    "9:00",
					End:      "17:00",
				},
			},
			wantErr: "active_hours.start must be in HH:MM format",
		},
		{
			name: "active_hours invalid end format",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "slack", Channel: "#oncall"},
				Priority: 10,
				ActiveHours: &ActiveHours{
					Timezone: "America/New_York",
					Start:    "09:00",
					End:      "25:00",
				},
			},
			wantErr: "active_hours.end must be in HH:MM format",
		},
		{
			name: "valid with active_hours",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "slack", Channel: "#oncall"},
				Priority: 10,
				ActiveHours: &ActiveHours{
					Timezone: "America/New_York",
					Start:    "09:00",
					End:      "17:00",
				},
			},
			wantErr: "",
		},
		{
			name: "valid with zero priority",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "slack", Channel: "#oncall"},
				Priority: 0,
			},
			wantErr: "",
		},
		{
			name: "valid webhook with headers",
			route: Route{
				ID:       "route-1",
				Target:   Target{Type: "webhook", URL: "https://example.com/hook", Headers: map[string]string{"Authorization": "Bearer token"}},
				Priority: 5,
			},
			wantErr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validateRoute(tt.route)
			if got != tt.wantErr {
				t.Errorf("validateRoute() = %q, want %q", got, tt.wantErr)
			}
		})
	}
}

func TestValidateAlert(t *testing.T) {
	tests := []struct {
		name    string
		alert   Alert
		wantErr string
	}{
		{
			name: "valid alert",
			alert: Alert{
				ID:        "alert-1",
				Severity:  "critical",
				Service:   "payment-api",
				Group:     "backend",
				Timestamp: "2026-03-25T14:30:00Z",
			},
			wantErr: "",
		},
		{
			name:    "missing id",
			alert:   Alert{Severity: "critical", Service: "api", Group: "backend", Timestamp: "2026-03-25T14:30:00Z"},
			wantErr: "id is required",
		},
		{
			name:    "missing severity",
			alert:   Alert{ID: "a1", Service: "api", Group: "backend", Timestamp: "2026-03-25T14:30:00Z"},
			wantErr: "severity is required",
		},
		{
			name:    "missing service",
			alert:   Alert{ID: "a1", Severity: "critical", Group: "backend", Timestamp: "2026-03-25T14:30:00Z"},
			wantErr: "service is required",
		},
		{
			name:    "missing group",
			alert:   Alert{ID: "a1", Severity: "critical", Service: "api", Timestamp: "2026-03-25T14:30:00Z"},
			wantErr: "group is required",
		},
		{
			name:    "missing timestamp",
			alert:   Alert{ID: "a1", Severity: "critical", Service: "api", Group: "backend"},
			wantErr: "timestamp is required",
		},
		{
			name:    "invalid severity",
			alert:   Alert{ID: "a1", Severity: "debug", Service: "api", Group: "backend", Timestamp: "2026-03-25T14:30:00Z"},
			wantErr: "severity must be one of: critical, warning, info",
		},
		{
			name:    "invalid timestamp",
			alert:   Alert{ID: "a1", Severity: "critical", Service: "api", Group: "backend", Timestamp: "not-a-date"},
			wantErr: "timestamp must be a valid ISO 8601 timestamp",
		},
		{
			name:    "invalid timestamp partial date",
			alert:   Alert{ID: "a1", Severity: "critical", Service: "api", Group: "backend", Timestamp: "2026-03-25"},
			wantErr: "timestamp must be a valid ISO 8601 timestamp",
		},
		{
			name: "valid RFC3339Nano timestamp",
			alert: Alert{
				ID:        "a1",
				Severity:  "info",
				Service:   "api",
				Group:     "backend",
				Timestamp: "2026-03-25T14:30:00.123456789Z",
			},
			wantErr: "",
		},
		{
			name: "valid with optional fields",
			alert: Alert{
				ID:          "a1",
				Severity:    "warning",
				Service:     "api",
				Group:       "backend",
				Description: "something broke",
				Timestamp:   "2026-03-25T14:30:00Z",
				Labels:      map[string]string{"env": "prod"},
			},
			wantErr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validateAlert(tt.alert)
			if got != tt.wantErr {
				t.Errorf("validateAlert() = %q, want %q", got, tt.wantErr)
			}
		})
	}
}

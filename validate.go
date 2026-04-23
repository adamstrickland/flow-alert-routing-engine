package main

import (
	"regexp"
	"time"
)

var validSeverities = map[string]bool{
	"critical": true,
	"warning":  true,
	"info":     true,
}

var validTargetTypes = map[string]bool{
	"slack":     true,
	"email":     true,
	"pagerduty": true,
	"webhook":   true,
}

var hhmmRegex = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

func validateRoute(r Route) string {
	if r.ID == "" {
		return "id is required"
	}
	if r.Target.Type == "" {
		return "target.type is required"
	}
	if msg := validateTarget(r.Target); msg != "" {
		return msg
	}
	if r.SuppressionWindowSeconds < 0 {
		return "suppression_window_seconds must not be negative"
	}
	if r.ActiveHours != nil {
		if msg := validateActiveHours(r.ActiveHours); msg != "" {
			return msg
		}
	}
	return ""
}

func validateTarget(t Target) string {
	if !validTargetTypes[t.Type] {
		return "target.type must be one of: slack, email, pagerduty, webhook"
	}
	switch t.Type {
	case "slack":
		if t.Channel == "" {
			return "target.channel is required for slack"
		}
	case "email":
		if t.Address == "" {
			return "target.address is required for email"
		}
	case "pagerduty":
		if t.ServiceKey == "" {
			return "target.service_key is required for pagerduty"
		}
	case "webhook":
		if t.URL == "" {
			return "target.url is required for webhook"
		}
	}
	return ""
}

func validateActiveHours(ah *ActiveHours) string {
	if ah.Timezone == "" {
		return "active_hours.timezone is required"
	}
	if ah.Start == "" {
		return "active_hours.start is required"
	}
	if ah.End == "" {
		return "active_hours.end is required"
	}
	if _, err := time.LoadLocation(ah.Timezone); err != nil {
		return "active_hours.timezone is not a valid IANA timezone"
	}
	if !hhmmRegex.MatchString(ah.Start) {
		return "active_hours.start must be in HH:MM format"
	}
	if !hhmmRegex.MatchString(ah.End) {
		return "active_hours.end must be in HH:MM format"
	}
	return ""
}

func validateAlert(a Alert) string {
	if a.ID == "" {
		return "id is required"
	}
	if a.Severity == "" {
		return "severity is required"
	}
	if a.Service == "" {
		return "service is required"
	}
	if a.Group == "" {
		return "group is required"
	}
	if a.Timestamp == "" {
		return "timestamp is required"
	}
	if !validSeverities[a.Severity] {
		return "severity must be one of: critical, warning, info"
	}
	if _, err := time.Parse(time.RFC3339, a.Timestamp); err != nil {
		if _, err := time.Parse(time.RFC3339Nano, a.Timestamp); err != nil {
			return "timestamp must be a valid ISO 8601 timestamp"
		}
	}
	return ""
}

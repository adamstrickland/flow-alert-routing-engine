# 003.2-create-get-alert

## Requirements

Build out the create and get API endpoints for Alerts.

`POST /alerts` should accept a JSON body with the alert definition (see details
below), return a 200 and one of three response variants.

Alerts should be evaluated and then stored (again, an in memory store is fine).
Alerts may be accessed after the fact by ID and listed, with optional filters
supplied (the listing functionality will be implemented separately).

Route matching will be implemented separately, for now we can implement a
stubbed function. Implement tests that exercise the different response variants
(below; matched, suppressed, unrouted).

When an alert has matched one or more routes, the response should look like:

```json
{
  "alert_id": "alert-1234",
  "routed_to": {
    "route_id": "route-1",
    "target": {
      "type": "slack",
      "channel": "#backend-oncall"
    }
  },
  "suppressed": false,
  "matched_routes": ["route-1", "route-3"],
  "evaluation_details": {
    "total_routes_evaluated": 5,
    "routes_matched": 2,
    "routes_not_matched": 3,
    "suppression_applied": false
  }
}
```

In the case that an alert has matched, but the route itself is suppressed (this
could happen if the alert's timestamp is outside the route's active hours, or
if the same service has already been routed through this route within the
suppression window), the response should look like:

```json
{
  "alert_id": "alert-1234",
  "routed_to": {
    "route_id": "route-1",
    "target": {
      "type": "slack",
      "channel": "#backend-oncall"
    }
  },
  "suppressed": true,
  "suppression_reason": "Alert for service 'payment-api' on route 'route-1' suppressed until 2026-03-25T14:35:00Z",
  "matched_routes": ["route-1"],
  "evaluation_details": {
    "total_routes_evaluated": 5,
    "routes_matched": 1,
    "routes_not_matched": 4,
    "suppression_applied": true
  }
}
```

If no routes were matched, the response is unrouted:

```json
{
  "alert_id": "alert-1234",
  "routed_to": null,
  "suppressed": false,
  "matched_routes": [],
  "evaluation_details": {
    "total_routes_evaluated": 5,
    "routes_matched": 0,
    "routes_not_matched": 5,
    "suppression_applied": false
  }
}
```

`GET /alerts/{id}` should return a 200 and the alert in the same structure as
the POST response body.

## Details

An Alert has the following structure:

```json
{
  "id": "alert-1234",
  "severity": "critical",
  "service": "payment-api",
  "group": "backend",
  "description": "Latency p99 > 2s for 5 minutes",
  "timestamp": "2026-03-25T14:30:00Z",
  "labels": {
    "region": "us-east-1",
    "environment": "production",
    "team": "payments"
  }
}
```

### Fields

- `id` (string, required): Unique alert identifier. Re-submitting the same ID
  updates the existing alert.
- `severity` (string, required): One of critical, warning, info.
- `service` (string, required): The originating service name.
- `group` (string, required): Logical grouping (e.g., backend, frontend, infrastructure).
- `description` (string, optional): Human-readable description.
- `timestamp` (string, required): ISO 8601 timestamp.
- `labels` (object, optional): Arbitrary key-value string pairs.

# 003.1-route-matching

## Requirements

The system has 2 primitives, Routes and Alerts. Routes are stored in memory.
When Alerts are sent to the API, the system must evaluate if the alert meets
one or more of the stored Routes according to the matching logic and then act
on the Alert accordingly.

## Details

### Evaluation Flow

When an alert is submitted:

1. Evaluate all routing configurations against the alert.
1. Collect all matching routes.
1. If active_hours is set on a route, check whether the alert's timestamp falls
   within the active window (in the specified timezone). If not, the route does
   not match.
1. Order matching routes by priority (descending).
1. The highest priority matching route is the one that "wins" — this is the
   route that produces the notification.
1. If the winning route has a suppression window, check if the same service has
   already been routed through this specific route within the window. If so,
   suppress (no notification produced, but record the suppression).
1. If no routes match, the alert is recorded as "unrouted."

**Important**: Only the single highest-priority matching route produces a
notification. Lower-priority matches are recorded as "evaluated but not
selected."

### Matching Rules

An alert matches a route's conditions if _all_ specified condition fields match:

- `severity`: The alert's severity must be in the route's list of severities.
- `service`: The alert's service must be in the route's list of services. Note
  that the route's service value(s) can include wildcard patterns (e.g.,
  "payment-*" matches "payment-api" and "payment-worker").
- `group`: The alert's group must be in the route's list of groups.
- `labels`: _Every_ key-value pair in the route's labels configuration must
  exist in the alert's labels. The alert may have additional labels not
  mentioned in the condition.

If a condition field is omitted, it matches all values for that field (i.e.,
it's not filtered on).

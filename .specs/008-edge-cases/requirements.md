# 008-edge-cases

## Requirements

Set up tests to validate the edge cases below. For each case, derive the expected behavior and create a test; fix and iterate. Tests should pass before moving on the the next case. Can work in parallel with worktrees if desired.

## Details

### Edge Cases

- Ensure that glob matching (leading and trailing) for service names works as expected. For example, a route with `service: "payment-*"` should match an alert with `service: "payment-api"`, and a route with `service: "*-api"` should also match that alert, but a route with `service: "pay*api"` should not.
- Ensure that invalid input (see ./.specs/007-validation.md) is properly rejected with a 400 and appropriate error message.
- Ensure that an alert that matches multiple routes is routed to the highest priority one; unrouted alerts return null; and matched_routes and evaluation_details counts are correct.
- Ensure that all multiple label conditions are matched correctly; extra labels on the alert are fine; missing or wrong label values mean no match.
- Ensure suppression windows are handled correctly. An alert is matched against a route. Inside the route's suppression window, another alert is submitted; it should be suppressed. A third alert sent after the suppression window should be routed again. An alert that matches a different service within the same window should not be suppressed.
- Ensure active hours and timezones are handled correctly. Alerts with timestamps that fall inside and outside a route's active hours window should be handled correctly. Validate that boundary times are also handled correctly (e.g., an alert at 17:00 should not match a route with end time 17:00, but an alert at 16:59 should). Validate that timezones are handled correctly by testing with routes in different timezones and alerts with timestamps in UTC.
- Update an alert with the same ID should update the resulting record.
- GETting an alert by ID should 404 if not missing; validate that listing alerts with and without filters selects the correct records, and that the total count in the payload accurately reflects the data returned.
- A route with no condiotoins matches all alerts.
- Multiple matching routes with different priorities are evaluated correctly (i.e. only the highes is selected), but all three appear in `matched_routes`.
- After reset, all routes alerts and stats are all empty.

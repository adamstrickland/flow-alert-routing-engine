# 004-list-alerts

## Requirements

The API needs to support an endpoint that lists the alerts in the system. The
endoint for this is `GET /alerts`. It should return a 200, with a response body
along the lines of:

```json
{
  "alerts": [
    ... alert result objects ...
  ],
  "total": 42
}
```

where `total` is the number of alerts in the array.

The endpoint can take an optional set of filters as query parameters, e.g. `GET
/alerts?service=payment-api&severity=critical`. The supported filters are:

- `service`: filter by service name (exact match)
- `severity`: filter by severity (exact match)
- `routed` (boolean): if `true`, only return alerts that were routed to at
  least one route; if `false`, only return unrouted alerts
- `suppressed` (boolean): if `true`, only return alerts that were suppressed;
  if `false`, only return non-suppressed alerts

All query params are optional, and if multiple are provided, they should be
combined with AND logic (i.e., only return alerts that match all provided
filters).

The API also needs to support a `GET /stats` endpoint. This returns a 200 an
aggregate summary of the alerts in the system. The response body should look
like:

```json
{
  "total_alerts_processed": 150,
  "total_routed": 120,
  "total_suppressed": 18,
  "total_unrouted": 12,
  "by_severity": {
    "critical": 30,
    "warning": 80,
    "info": 40
  },
  "by_route": {
    "route-1": {
      "total_matched": 45,
      "total_routed": 40,
      "total_suppressed": 5
    }
  },
  "by_service": {
    "payment-api": 25,
    "user-service": 18
  }
}

```

# 002-route-crud

## Requirements

Build out the create, list and delete API endpoints for Routes.

Routes can be stored in memory. We will need to access them by ID, and also
list them with some optional filters; these features will be implemented later,
but they're being called out here in case it makes a difference how to store
them. We will be using the routes to evaluate alerts submitted to another API
endpoint, so again having a way to find the routes that match a given alert
will be required.

`POST /routes` should accept a JSON body with the route definition (see details below) and create a new route. It should return 201 Created, with a simple response body:

```json
{
  "id": "route-1",
  "created": true
}
```

If the route already exists, it should be replaced with the new definition, and the response should be:

```json
{
  "id": "route-1",
  "created": false
}
```

`GET /routes` should return a 200 and the list of routes as JSON, e.g.

```json
{ 
  "routes": [
    ... route definition ...
  ]
}
```

`DELETE /routes/{id}` should delete the route with the given ID. If the route is successfully deleted, return 200 with body:

```json
{
  "id": "route-1",
  "deleted": true
}
```

If the route with the given ID does not exist, return 404 with body:

```json
{
  "error": "route not found"
}
```

## Details

A route looks like this:

```json
{
  "id": "route-1",
  "conditions": {
    "severity": ["critical", "warning"],
    "group": ["backend"],
    "labels": {
      "environment": "production"
    }
  },
  "target": {
    "type": "slack",
    "channel": "#backend-oncall"
  },
  "priority": 10,
  "suppression_window_seconds": 300,
  "active_hours": {
    "timezone": "America/New_York",
    "start": "09:00",
    "end": "17:00"
  }
}
```

### Field descriptions

#### Route fields

- `id` (string, required): Unique route identifier.
- `conditions` (object, required): Matching criteria; see structure below.
- `target` (object, required): Where to route. Has type (one of slack, email,
    pagerduty, webhook) and type-specific fields (see below).
- `priority` (integer, required): Higher number = higher priority. When multiple
    routes match, the highest priority route wins.
- `suppression_window_seconds` (integer, optional, default 0): After an alert
    matches this route, suppress duplicate alerts for the same service on this
    route for this many seconds. Duplicates are determined by matching service — if
    an alert with the same service has already been routed through this route
    within the window, suppress it.
- `active_hours` (object, optional): If present, this route only matches during
    the specified time window. If absent, the route is always active. See structure
    following.

#### Conditions object fields

- `severity` (array of strings, optional): If present, the alert's severity must
    match one of these values for the route to match.
- `group` (array of strings, optional): If present, the alert's group must
    match one of these values for the route to match.
- `labels` (object of string key-value pairs, optional): If present, the alert
  must have match all listed key-value pairs in its labels for the route to match.
  The alert can have additional labels beyond those specified here, but must have
  at least the ones specified.
- `service` (string, optional): If present, the alert's service must match this
  value for the route to match. Note: this will be implemented later, but the value
  can include a wildcard (e.g. "backend-*") to match multiple services.

#### Active hours object fields

- `timezone` (string, required if active_hours is present): IANA timezone name (e.g.
  "America/New_York").
- `start` (string, required if active_hours is present): Daily start time in
  24-hour "HH:MM" format (e.g. "09:00").
- `end` (string, required if active_hours is present): Daily end time in
  24-hour "HH:MM" format (e.g. "17:00"). The end time is exclusive, so in this
  example the route would be active until 4:59:59.

#### Target type fields

`slack`: requires `channel` (string)
`email`: requires `address` (string)
`pagerduty`: requires `service_key` (string)
`webhook`: requires `url` (string) and optional `headers` (object of string
key-value pairs)

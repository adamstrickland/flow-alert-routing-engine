# 007-validation

## Requirements

Implement validation in the `POST /alerts`, `POST /test` and `POST /routes` endpoints such that a 400 is returned along with an `{"error": "..."}` payload for any of the following cases (as appropriate for the endpoint):

- Missing required fields on alerts or routes. (see
  ../002-route-creation/requirements.md and
  ../004-create-get-alert/requirements.md for required fields).
- Invalid severity values (must be one of critical, warning, info).
- Invalid target.type values (see ../002-route-creation/requirements.md for
  valid types).
- Invalid active_hours format (start/end must be HH:MM, timezone must be a
  valid IANA timezone).
- Invalid ISO 8601 timestamps.
- priority not being an integer.
- suppression_window_seconds being negative.

# 001-scaffold

## Requirements

Create the scaffold for a Go API. The code should compile to a single
executable that takes an optional -port argument (default to 8080).
The app should listen on that port and run until terminated.

The Go module should be `github.com/adamstrickland/flow`.

The list of endpoints to scaffold:
- POST /routes
- GET /routes
- DELETE /routes/{id}
- POST /alerts
- GET /alerts/{id}
- GET /alerts
- GET stats
- POST /test
- POST /reset

All endpoints should accept and return JSON. Initially, all will return 501 Not
Implemented. No authentication/authorization is required.

Set up a _test.go file for each source file. Scaffold a test function for each
endpoint; they can be marked as skipped for now.

Include a Dockerfile that builds the application and exposes the appropriate
port.

Include a Justfile with some basic commands that will build the project (i.e.
compile the binary and build the docker image), run it, and run tests.

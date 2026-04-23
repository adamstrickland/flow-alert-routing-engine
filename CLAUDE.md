# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Development Commands

```bash
just build          # Compile Go binary to 'flow'
just run [ARGS]     # Run locally (default port 8080, override with -port)
just test [ARGS]    # Run all tests (go test -v ./...)
just clean          # Remove build artifacts
just docker-build   # Build Docker image tagged 'flow'
just build-all      # Build binary + Docker image
```

Run a single test: `go test -v -run TestName ./...`

## Architecture

Single-binary Go HTTP service (stdlib only, zero external dependencies) for routing alerts to targets based on configurable rules. Flat package layout — all source in the root `main` package.

**Request flow:** `main.go` (flag parsing, server startup) → `endpoints.go` (Go 1.22+ method+path routing) → `handlers.go` (request/response logic) → `store.go` (in-memory storage with `sync.RWMutex`)

**Key files:**
- `models.go` — Domain types: `Route`, `Conditions`, `Target`, `ActiveHours`
- `store.go` — `RouteStore` with `Put`/`List`/`Delete`, thread-safe via RWMutex
- `handlers.go` — HTTP handlers + JSON response types (`errorResponse`, `createRouteResponse`, etc.)
- `endpoints.go` — Route registration using `POST /routes`, `GET /routes/{id}` pattern syntax

**Unimplemented endpoints** return 501 with JSON error body via `notImplemented()`.

## Testing Conventions

- Tests use `net/http/httptest` with helpers: `makeRequest()`, `makeRequestWithBody()`, `testRouter()`, `sampleRoute()`
- `assertNotImplemented()` verifies 501 responses with correct JSON structure
- Each test creates a fresh router/store for isolation
- Assertions check status code, content-type header, and decoded response body

## Specs & Plans

- `.specs/` — Feature specifications organized by phase (001-scaffold, 002-route-crud, 003.x-*)
- `docs/plans/` — Detailed implementation plans
- `.docs/PLAN.md` — High-level feature roadmap

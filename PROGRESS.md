# Progress

## Current Focus

All [Milestone 4 tasks](docs/plans/001-implementation-plan.md) are complete. The final delivery gate passed with opt-in OpenTelemetry tracing.

## Milestone 0 — Bootstrap

- [x] 0.1 Module, process skeleton and Compose
- [x] Milestone 0 gate

## Milestone 1 — Migrations, domain and repository

- [x] 1.1 Schema and domain
- [x] 1.2 Atomic writes and reads
- [x] Milestone 1 gate

## Milestone 2 — Claim, pace, deliver and recover

- [x] 2.1 Priority claim and cancellation
- [x] 2.2 Rate limiter and webhook
- [x] 2.3 Fenced attempt lifecycle, DLQ and shutdown
- [x] Milestone 2 gate

## Milestone 3 — HTTP and operations

- [x] 3.1 Create and batch endpoints
- [x] 3.2 Status, cancellation and list
- [x] 3.3 Readiness, metrics and correlation
- [x] Milestone 3 gate

## Milestone 4 — Delivery gate and time-boxed bonuses

- [x] 4.1 Required Compose smoke and README
- [x] 4.2 Optional scheduling
- [x] 4.3 Optional templates
- [x] 4.4 Optional CI
- [x] 4.5 Optional DLQ inspection/replay
- [x] 4.6 Optional WebSocket status
- [x] 4.7 Optional OpenTelemetry
- [x] Final gate

### Task 4.1 verification

- A forced empty Docker port mapping reproduced the PostgreSQL fixture failure. Bounded polling resolved it, and `go test -race -count=1 ./...` passed.
- The opt-in Compose smoke passed against the mock provider, including the README API examples, worker restart and cancellation, and API and worker metrics. The webhook README example was exercised against a local HTTP 202 stand-in. Both Compose projects were stopped with their PostgreSQL volumes preserved.
- The burst test passed. Three benchmark samples of 1,000 notifications per channel on an Apple M3 Pro with Docker Desktop sustained 62.8–77.6 accepted attempts per second per channel and peaked at 81 in a rolling second.
- `go vet ./...` passed. `golangci-lint run ./...` reported three existing unchecked connection closes in `internal/api/handlers_test.go` and `internal/api/ops_test.go`.

### Final gate verification

- Scheduling and template tests failed for the missing behavior before implementation and passed after it. They cover eligibility at the requested time, cancellation while waiting, single-pass substitution, batch atomicity, and idempotent replay.
- The uncached race suite, `go vet ./...`, `golangci-lint run ./...` with zero issues, and `actionlint .github/workflows/ci.yml` passed. The workflow also passed under `act` on a local Docker-backed Ubuntu runner with Go 1.25.14 and disposable PostgreSQL 17. The GitHub-hosted run is pending.
- The Compose smoke passed again after migration 002 preserved all 15 existing notification rows. The scheduling and template README examples passed against the mock, and the webhook example passed against a local HTTP 202 stand-in. Both project volumes were retained.
- The burst test passed. Three samples of 1,000 notifications per channel on an Apple M3 Pro with Docker Desktop sustained 60.4–75.0 accepted attempts per second per channel and peaked at 81 in a rolling second.

### Tasks 4.5 and 4.6 verification

- The new unit and PostgreSQL integration tests failed before implementation and passed afterward. They cover dead-letter cursor ordering, concurrent idempotent replay, rollback on commit failure, a fresh attempt budget, preserved history, and refusal of ambiguous delivery. The streaming tests cover committed updates, rollback suppression, reconnect snapshots, slow-client write deadlines, disconnect cleanup, and graceful shutdown.
- With Go 1.25.14 on Linux and PostgreSQL 17, `go test -race -count=1 ./...`, `go vet ./...`, and `golangci-lint run ./...` passed with zero warnings or lint issues. Graphify refreshed the code graph and retained every existing SQL node.
- The Compose smoke and README API examples passed. A real worker delivered a DLQ replacement while the WebSocket reported `pending`, `processing`, and `delivered`. Stopping the API closed the active socket with code `1001`. The webhook example passed against a local HTTP 202 stand-in, and the Compose data volume was retained.
- Three benchmark samples of 1,000 notifications per channel on an Apple M3 Pro with Docker Desktop sustained 70.1–75.9 accepted attempts per second per channel and peaked at 81 in a rolling second.

### Task 4.7 and final gate verification

- The tracing tests failed before implementation and passed afterward. They verify the W3C parent chain through HTTP acceptance, PostgreSQL enqueue and attempts, worker delivery, and the webhook. They also cover idempotent retry, span redaction, outcome labels, disabled export, and OTLP export on shutdown.
- With Go 1.25.14 on Linux and PostgreSQL 17, `go test -race -count=1 ./...`, `go vet ./...`, and `golangci-lint run ./...` passed with zero warnings or lint issues. Graphify refreshed the code graph and retained the existing SQL nodes.
- The default Compose smoke passed with export disabled. With export enabled, a local OTLP receiver captured the API, worker, and mock provider in one trace. A WebSocket upgrade succeeded with tracing active, and the webhook example passed against a local HTTP 202 stand-in. The Compose data volume was retained.
- Three benchmark samples of 1,000 notifications per channel on an Apple M3 Pro with Docker Desktop sustained 67.9–75.9 accepted attempts per second per channel and peaked at 80 in a rolling second.

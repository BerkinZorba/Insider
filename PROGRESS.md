# Progress

## Current Focus

Milestone 4.1 is complete. The final delivery gate remains open. See [the implementation plan](docs/plans/001-implementation-plan.md) for the remaining checks.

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
- [ ] 4.2 Optional scheduling
- [ ] 4.3 Optional templates
- [ ] 4.4 Optional CI
- [ ] 4.5 Optional DLQ inspection/replay
- [ ] 4.6 Optional WebSocket status
- [ ] 4.7 Optional OpenTelemetry
- [ ] Final gate

### Task 4.1 verification

- A forced empty Docker port mapping reproduced the PostgreSQL fixture failure. Bounded polling resolved it, and `go test -race -count=1 ./...` passed.
- The opt-in Compose smoke passed against the mock provider, including the README API examples, worker restart and cancellation, and API and worker metrics. The webhook README example was exercised against a local HTTP 202 stand-in. Both Compose projects were stopped with their PostgreSQL volumes preserved.
- The burst test passed. Three benchmark samples of 1,000 notifications per channel on an Apple M3 Pro with Docker Desktop sustained 62.8–77.6 accepted attempts per second per channel and peaked at 81 in a rolling second.
- `go vet ./...` passed. `golangci-lint run ./...` reported three existing unchecked connection closes in `internal/api/handlers_test.go` and `internal/api/ops_test.go`.

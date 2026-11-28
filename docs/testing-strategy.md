# Testing strategy

Use table-driven unit tests with fake clocks and RNG, PostgreSQL integration tests with real migrations, then one Compose smoke. Keep paid or external calls out of automated tests. `internal/testsupport/postgres.go` starts a pinned PostgreSQL 17 test container per integration package when `TEST_DATABASE_URL` is absent. Use unique disposable DBs with either path. Fail clearly if neither works. Never run down migrations against application data.

## Run & check

- Iteration: run the active task's targeted race test red, implement, rerun green, run `go vet ./...`, then `graphify update .` and mark the task in `PROGRESS.md`.
- Milestone gate: `go test -race ./...`, then vet and graph refresh. With Docker running, the single test command includes all unit and PostgreSQL integration tests. Compose-only smoke opts in with `RUN_COMPOSE_SMOKE=1`, and its milestone gate sets it explicitly. Integration tests fail for missing DB prerequisites instead of silently passing.
- Lint: `go vet ./... && golangci-lint run ./...`. Use a golangci-lint release supporting the pinned Go version.
- Throughput: `go test ./internal/queue/... -run '^TestBurstDispatch$' -count=1` then `go test ./internal/queue/... -run '^$' -bench '^BenchmarkBurstDispatch$' -benchtime=1x -count=3`. The benchmark drives a burst of 1,000 per channel through two workers against a local fast stub and reports accepted attempts/s per channel plus the maximum rolling one-second count. The test checks complete drain, unique accepts and <=100 in every half-open one-second window on each channel, including a restart. Timestamp at admission/write and collect mock requests as a cross-check. Report sustained throughput from the benchmark with host and sample size. Use the deterministic gate for correctness.

| Level | Test file | Required assertions |
|---|---|---|
| Unit | `internal/domain/validation_test.go` | Required fields, allowed enum values, UTF-8 and NUL, Unicode code-point lengths 160/10,000/200, boundary +1, SMS format, bare email, push whitespace. |
| Unit | `internal/domain/state_test.go` | Exhaustively assert allowed transitions, no transitions out of terminal states, cancellation eligibility, scheduled/due and lease-recovery rules. |
| Unit | `internal/domain/idempotency_test.go` | Typed canonical SHA-256 stable across JSON key order/whitespace, sensitive to changed content and batch item order, operation scope separate. |
| Unit | `internal/ratelimit/bucket_test.go` | Capacity one, 10 ms refill, no idle burst, 100 starts at 0–990 ms, first start of next window at 1 s, channel isolation and conservative failover blackout. |
| Unit | `internal/delivery/retry_test.go` | Fixed RNG endpoints for equal jitter, exponential growth and 30 s cap, Retry-After delta/date with 15 min cap, invalid/past header, five total attempts. |
| Unit/HTTP | `internal/delivery/webhook_test.go` | Local `httptest.Server` checks exact JSON and POST, 202 acceptance, 500/429 transient, 400 permanent, malformed 202/drop after write unknown, expired context/no redirect/no duplicate POST. |
| Integration | `internal/repository/migrations_test.go` | Up/down/up on an empty DB, clean version, enums/indexes, reject invalid constraints, migration failure prevents app readiness. |
| Integration | `internal/repository/notifications_test.go` | 1,000 inserts with stable order, rollback injected row failure, concurrent identical-key replay, different hash conflict, terminal batch counts and keyset tie-break. |
| Integration | `internal/queue/worker_test.go` | Concurrent workers claim distinct rows, available-only priority order, token fencing, cancel/claim race, retry exhaustion with one failed DLQ entry, and expired lease before and after recording a send. |
| Integration | `internal/queue/burst_test.go` | Two workers against one DB, three independent rate lanes, persisted pacing across worker replacement, no duplicate in-flight dispatch, drain burst; report measured throughput. |
| HTTP/contract | `internal/api/handlers_test.go`, `internal/api/contract_test.go` | All eight OpenAPI operations, request/response status and shape, batch sizes 0/1/1,000/1,001, invalid member index, key replay after status change, cancellation 200/409/404, list filter binding and no duplicate page items. |
| HTTP/ops | `internal/api/ops_test.go` | Health 200/503, per-channel queue depth, counter and latency families, correlation ID propagation, and no private payloads in JSON logs. |
| E2E | `internal/e2e/compose_test.go` | Compose healthy, create then poll to delivered, batch counts, cancel during delayed eligibility, real API/worker metric surfaces, migration ordering and persisted state. |
| Optional | Milestone 4 checks | Test delayed delivery and cancel, template rendering and validation, DLQ replay safety, live status reconnect, and spans only if the feature ships. |

Manual assessment smoke uses a user-created webhook.site URL with a configured 202 response and synthetic data. Verify its captured payload and the matching API status. The default Compose test provider makes the E2E reproducible without internet.

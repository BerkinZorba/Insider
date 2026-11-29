# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 85 files · ~45,000 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 7 file(s) not represented in the graph (top: (none) 6, .toml 1)

## Summary
- 773 nodes · 2713 edges · 64 communities (33 shown, 31 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 225 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `ed3ded73`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- worker_test.go
- 001_init.up.sql
- Claim
- Progress
- services
- worker_test.go
- Worker
- bootstrap_test.sh
- api
- provider-mock/main.go
- worker
- testing.T
- compose_test.go
- context.Context
- time.Time
- CreateInput
- environment
- .Send
- github.com/BerkinZorba/Insider
- with
- migrate
- db
- migrate
- provider-mock
- Milestone 4: Delivery Gate and Bonuses
- createAtomically
- Channel
- spaceReader
- ValidationError
- Status
- ValidateCreate
- 002_templates.up.sql
- .Send
- 001-implementation-plan.md
- Notification system architecture
- Insider One Notification System Implementation Plan
- PostgreSQL schema
- Milestone 4 — Delivery gate and time-boxed bonuses

## God Nodes (most connected - your core abstractions)
1. `Channel` - 41 edges
2. `NewHandler()` - 40 edges
3. `Notification` - 29 edges
4. `serve()` - 25 edges
5. `requestProblem` - 24 edges
6. `CreateInput` - 21 edges
7. `StartPostgres()` - 21 edges
8. `invalidRequest()` - 20 edges
9. `Status` - 19 edges
10. `assertAPIError()` - 19 edges

## Surprising Connections (you probably didn't know these)
- `Milestone 1 — Migrations, domain and repository` --references--> `Notification`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `CreateInput`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Channel`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Status`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `run()` --calls--> `Open()`  [EXTRACTED]
  cmd/api/main.go → internal/repository/postgres.go

## Import Cycles
- 2-file cycle: `internal/observability/tracing_test.go -> internal/repository/attempts.go -> internal/observability/tracing_test.go`
- 2-file cycle: `internal/observability/tracing_test.go -> internal/repository/notifications.go -> internal/observability/tracing_test.go`
- 2-file cycle: `internal/observability/tracing_test.go -> internal/queue/worker.go -> internal/observability/tracing_test.go`
- 2-file cycle: `internal/observability/tracing_test.go -> internal/repository/idempotency.go -> internal/observability/tracing_test.go`
- 2-file cycle: `internal/api/router.go -> internal/observability/tracing_test.go -> internal/api/router.go`
- 2-file cycle: `internal/delivery/webhook.go -> internal/observability/tracing_test.go -> internal/delivery/webhook.go`
- 2-file cycle: `internal/observability/tracing_test.go -> internal/repository/dlq.go -> internal/observability/tracing_test.go`
- 3-file cycle: `internal/delivery/webhook.go -> internal/observability/tracing_test.go -> internal/queue/burst_test.go -> internal/delivery/webhook.go`
- 3-file cycle: `internal/observability/tracing_test.go -> internal/queue/burst_test.go -> internal/repository/attempts.go -> internal/observability/tracing_test.go`
- 3-file cycle: `internal/observability/tracing_test.go -> internal/queue/burst_test.go -> internal/repository/idempotency.go -> internal/observability/tracing_test.go`
- 3-file cycle: `internal/observability/tracing_test.go -> internal/queue/burst_test.go -> internal/repository/notifications.go -> internal/observability/tracing_test.go`
- 3-file cycle: `internal/api/router.go -> internal/repository/attempts.go -> internal/observability/tracing_test.go -> internal/api/router.go`
- 3-file cycle: `internal/api/pagination.go -> internal/repository/attempts.go -> internal/observability/tracing_test.go -> internal/api/pagination.go`
- 3-file cycle: `internal/api/handlers_test.go -> internal/repository/attempts.go -> internal/observability/tracing_test.go -> internal/api/handlers_test.go`
- 3-file cycle: `internal/observability/tracing_test.go -> internal/queue/worker.go -> internal/repository/attempts.go -> internal/observability/tracing_test.go`
- 3-file cycle: `internal/observability/tracing_test.go -> internal/queue/worker_test.go -> internal/repository/attempts.go -> internal/observability/tracing_test.go`
- 3-file cycle: `internal/api/contract_test.go -> internal/repository/attempts.go -> internal/observability/tracing_test.go -> internal/api/contract_test.go`
- 3-file cycle: `internal/api/errors.go -> internal/repository/attempts.go -> internal/observability/tracing_test.go -> internal/api/errors.go`
- 3-file cycle: `internal/api/live_test.go -> internal/repository/attempts.go -> internal/observability/tracing_test.go -> internal/api/live_test.go`
- 3-file cycle: `internal/api/ops_test.go -> internal/repository/attempts.go -> internal/observability/tracing_test.go -> internal/api/ops_test.go`

## Communities (64 total, 31 thin omitted)

### Community 0 - "worker_test.go"
Cohesion: 0.11
Nodes (39): tracingRepository(), BenchmarkBurstDispatch(), checkWindow(), runBurst(), TestBurstDispatch(), waitForBurst(), checkLease(), claimForTest() (+31 more)

### Community 1 - "001_init.up.sql"
Cohesion: 0.16
Nodes (19): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+11 more)

### Community 2 - "Claim"
Cohesion: 0.18
Nodes (11): metricsSender, Attempt, AttemptResult, Claim, EndDBSpan(), StartDBSpan(), WaitForClaim(), attemptDestination() (+3 more)

### Community 3 - "Progress"
Cohesion: 0.18
Nodes (11): OpenAPI Contract, Architecture Specification, Testing Strategy, Implementation Plan, Schema Specification, Current Focus, Milestone 0 — Bootstrap, Milestone 1 — Migrations, domain and repository (+3 more)

### Community 4 - "services"
Cohesion: 0.20
Nodes (9): services, volumes, db-data, x-app, build, image, pull_policy, stop_grace_period (+1 more)

### Community 5 - "worker_test.go"
Cohesion: 0.11
Nodes (4): errorResponse, healthResponse, listCursorToken, Outcome

### Community 6 - "Worker"
Cohesion: 0.07
Nodes (25): main(), run(), main(), run(), main(), run(), fixedSource, TestLiveStatusSlowClientBoundsBuffer() (+17 more)

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "api"
Cohesion: 0.29
Nodes (7): build, command, image, ports, pull_policy, stop_grace_period, api

### Community 10 - "provider-mock/main.go"
Cohesion: 0.07
Nodes (45): createHandler, createPayload, dlqHandler, Handler, liveHandler, liveRepository, notificationHandler, notificationPageResponse (+37 more)

### Community 11 - "worker"
Cohesion: 0.29
Nodes (7): worker, build, command, expose, image, pull_policy, stop_grace_period

### Community 12 - "testing.T"
Cohesion: 0.07
Nodes (73): assertContractResponse(), loadContract(), TestContractCreate(), TestContractNotifications(), TestContractOperations(), connectMilestonePostgres(), execMilestoneSQL(), TestContractDLQ() (+65 more)

### Community 14 - "compose_test.go"
Cohesion: 0.25
Nodes (12): notification, checkMetric(), checkWorkerMetrics(), docker(), request(), requestJSON(), requireJSON(), run() (+4 more)

### Community 15 - "context.Context"
Cohesion: 0.09
Nodes (13): Dependencies, dlqRepository, notificationRepository, notificationStoreStub, Priority, notificationStoreStub, Notification, BatchStatus (+5 more)

### Community 16 - "time.Time"
Cohesion: 0.20
Nodes (13): listRequest, encodeListCursor(), encodePageCursor(), formatCursorTime(), listFilterDigest(), ParseScheduledAt(), ScheduleForStorage(), ValidateSchedule() (+5 more)

### Community 19 - "CreateInput"
Cohesion: 0.16
Nodes (16): createRepository, canonicalNotification, canonicalize(), hashCanonical(), HashCreate(), HashCreateBatch(), TestIdempotencyHashSeparatesOperationsAndBatchOrder(), TestIdempotencyHashUsesTypedInput() (+8 more)

### Community 20 - "environment"
Cohesion: 0.40
Nodes (6): environment, DATABASE_URL, OTEL_EXPORTER_OTLP_ENDPOINT, PROVIDER_URL, environment, environment

### Community 21 - ".Send"
Cohesion: 0.33
Nodes (3): burstChannelTrace, burstSender, burstTrace

### Community 23 - "with"
Cohesion: 0.10
Nodes (20): env, runs-on, steps, timeout-minutes, GOTOOLCHAIN, jobs, checks, name (+12 more)

### Community 25 - "migrate"
Cohesion: 0.29
Nodes (7): condition, db, command, depends_on, image, volumes, migrate

### Community 27 - "db"
Cohesion: 0.17
Nodes (12): environment, healthcheck, image, volumes, POSTGRES_DB, POSTGRES_PASSWORD, POSTGRES_USER, interval (+4 more)

### Community 28 - "migrate"
Cohesion: 0.33
Nodes (6): depends_on, migrate, provider-mock, condition, condition, depends_on

### Community 29 - "provider-mock"
Cohesion: 0.29
Nodes (7): build, command, expose, image, pull_policy, stop_grace_period, provider-mock

### Community 40 - "createAtomically"
Cohesion: 0.80
Nodes (4): createAtomically(), finalizeReservation(), reserveOrReplay(), createOperation

### Community 41 - "Channel"
Cohesion: 0.13
Nodes (16): templateHandler, templateRepository, Channel, acquirePermit(), assertBlocked(), dbTime(), nextTime(), openLimiters() (+8 more)

### Community 47 - "Status"
Cohesion: 0.19
Nodes (6): Milestone 1 — Migrations, domain and repository, Status, CanTransition(), TestTransitions(), StatusStream, statusEvent

### Community 50 - "ValidateCreate"
Cohesion: 0.18
Nodes (16): templatePart, parseTemplate(), RenderTemplate(), TestTemplateRendering(), ValidateTemplate(), ValidTemplateVariable(), channelContentLimit(), contentTooLong() (+8 more)

### Community 58 - ".Send"
Cohesion: 0.18
Nodes (6): Result, Webhook, acceptanceID(), readFinalResponse(), responseResult(), Tracer()

### Community 59 - "001-implementation-plan.md"
Cohesion: 0.25
Nodes (5): graphify, Project Commands, Token & Workflow Rules, Run & check, Testing strategy

### Community 60 - "Notification system architecture"
Cohesion: 0.25
Nodes (7): Dispatch and failures, Notification system architecture, Queue and lifecycle, Runtime and telemetry, Scope and stack, Go 1.25, PostgreSQL 17

### Community 61 - "Insider One Notification System Implementation Plan"
Cohesion: 0.33
Nodes (6): Global constraints and execution, Insider One Notification System Implementation Plan, Milestone 0 — Bootstrap, Milestone 2 — Claim, pace, deliver and recover, Milestone 3 — HTTP and operations, Milestone 4 — Required delivery gate and time-boxed bonuses

### Community 62 - "PostgreSQL schema"
Cohesion: 0.40
Nodes (4): `001_init.up.sql` and `001_init.down.sql`, Optional migration, PostgreSQL schema, State transitions and atomic writes

### Community 63 - "Milestone 4 — Delivery gate and time-boxed bonuses"
Cohesion: 0.40
Nodes (5): Final gate verification, Milestone 4 — Delivery gate and time-boxed bonuses, Task 4.1 verification, Task 4.7 and final gate verification, Tasks 4.5 and 4.6 verification

## Knowledge Gaps
- **9 isolated node(s):** `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25`, `PostgreSQL 17`, `OpenAPI Contract` (+4 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 187 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **31 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Milestone 1 — Migrations, domain and repository` connect `Status` to `Channel`, `CreateInput`, `Insider One Notification System Implementation Plan`, `context.Context`?**
  _High betweenness centrality (0.087) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Channel` (e.g. with `Milestone 1 — Migrations, domain and repository` and `TestValidationRejectsInvalidFields()`) actually correct?**
  _`Channel` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _9 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `worker_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1130952380952381 - nodes in this community are weakly interconnected._
- **Why does `Insider One Notification System Implementation Plan` connect `Insider One Notification System Implementation Plan` to `001-implementation-plan.md`, `Status`?**
  _High betweenness centrality (0.086) - this node is a cross-community bridge._
- **Are the 33 inferred relationships involving `NewHandler()` (e.g. with `TestContractCreate()` and `TestContractNotifications()`) actually correct?**
  _`NewHandler()` has 33 INFERRED edges - model-reasoned connections that need verification._
- **Should `worker_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.11132966168371361 - nodes in this community are weakly interconnected._
# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 57 files · ~29,664 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 8 file(s) not represented in the graph (top: (none) 7, .toml 1)

## Summary
- 508 nodes · 1665 edges · 28 communities (22 shown, 6 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 118 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `5ce90218`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- testing.T
- spaceReader
- context.Context
- Progress
- services
- worker_test.go
- Notification
- bootstrap_test.sh
- api
- create.go
- worker
- testing.T
- ValidationError
- time.Time
- .Send
- Insider One Notification System Implementation Plan
- createAtomically
- CreateInput
- github.com/BerkinZorba/Insider
- migrate
- Channel
- db
- migrate
- provider-mock
- healthcheck

## God Nodes (most connected - your core abstractions)
1. `Notification` - 26 edges
2. `Channel` - 25 edges
3. `NewHandler()` - 22 edges
4. `requestProblem` - 20 edges
5. `CreateInput` - 20 edges
6. `serve()` - 16 edges
7. `Claim` - 16 edges
8. `StartPostgres()` - 16 edges
9. `openQueueTest()` - 15 edges
10. `assertAPIError()` - 14 edges

## Surprising Connections (you probably didn't know these)
- `Milestone 2 — Claim, pace, deliver and recover` --references--> `Claim`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Channel`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `CreateInput`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Notification`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Status`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Notification Lifecycle Flow** — internal_domain_notification, internal_queue_worker, internal_delivery_webhook [EXTRACTED 0.90]

## Communities (28 total, 6 thin omitted)

### Community 0 - "testing.T"
Cohesion: 0.10
Nodes (48): spaceReader, assertContractResponse(), loadContract(), TestContractCreate(), TestContractNotifications(), assertAPIError(), assertReplay(), assertUnavailable() (+40 more)

### Community 1 - "spaceReader"
Cohesion: 0.26
Nodes (14): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+6 more)

### Community 2 - "context.Context"
Cohesion: 0.17
Nodes (11): AttemptOutcome, Attempt, AttemptResult, Claim, checkLease(), WaitForClaim(), attemptDestination(), execFenced() (+3 more)

### Community 3 - "Progress"
Cohesion: 0.07
Nodes (23): graphify, Project Commands, Token & Workflow Rules, Dispatch and failures, Notification system architecture, Queue and lifecycle, Runtime and telemetry, Scope and stack (+15 more)

### Community 4 - "services"
Cohesion: 0.22
Nodes (8): services, volumes, db-data, x-app, build, image, pull_policy, x-database-url

### Community 6 - "Notification"
Cohesion: 0.15
Nodes (11): Dependencies, notificationRepository, notificationStoreStub, Milestone 1 — Migrations, domain and repository, Notification, Status, CanTransition(), TestTransitions() (+3 more)

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "api"
Cohesion: 0.25
Nodes (8): build, command, environment, image, ports, pull_policy, DATABASE_URL, api

### Community 10 - "create.go"
Cohesion: 0.11
Nodes (30): createHandler, createPayload, errorResponse, notificationHandler, requestProblem, acceptNotification(), decodeBatch(), decodeNotification() (+22 more)

### Community 11 - "worker"
Cohesion: 0.25
Nodes (8): PROVIDER_URL, worker, build, command, environment, expose, image, pull_policy

### Community 12 - "testing.T"
Cohesion: 0.11
Nodes (37): main(), run(), main(), run(), Webhook, NewWebhook(), BenchmarkBurstDispatch(), checkWindow() (+29 more)

### Community 15 - "time.Time"
Cohesion: 0.36
Nodes (9): listRequest, decodeListCursor(), encodeListCursor(), formatCursorTime(), listFilterDigest(), ceilMicrosecond(), ListCursor, ListFilter (+1 more)

### Community 16 - ".Send"
Cohesion: 0.24
Nodes (4): Result, readFinalResponse(), responseResult(), sendFunc

### Community 18 - "Insider One Notification System Implementation Plan"
Cohesion: 0.33
Nodes (6): Global constraints and execution, Insider One Notification System Implementation Plan, Milestone 0 — Bootstrap, Milestone 2 — Claim, pace, deliver and recover, Milestone 3 — HTTP and operations, Milestone 4 — Required delivery gate and time-boxed bonuses

### Community 19 - "createAtomically"
Cohesion: 0.80
Nodes (4): createAtomically(), finalizeReservation(), reserveOrReplay(), createOperation

### Community 21 - "CreateInput"
Cohesion: 0.20
Nodes (11): createRepository, canonicalize(), hashCanonical(), HashCreate(), HashCreateBatch(), TestIdempotencyHashSeparatesOperationsAndBatchOrder(), TestIdempotencyHashUsesTypedInput(), CreateInput (+3 more)

### Community 25 - "migrate"
Cohesion: 0.29
Nodes (7): condition, db, command, depends_on, image, volumes, migrate

### Community 26 - "Channel"
Cohesion: 0.06
Nodes (32): notificationPageResponse, notificationResponse, fixedSource, canonicalNotification, Delay(), retryAfterDelay(), TestDelayEqualJitter(), TestDelayRetryAfter() (+24 more)

### Community 27 - "db"
Cohesion: 0.29
Nodes (7): environment, image, volumes, POSTGRES_DB, POSTGRES_PASSWORD, POSTGRES_USER, db

### Community 28 - "migrate"
Cohesion: 0.33
Nodes (6): depends_on, migrate, provider-mock, condition, condition, depends_on

### Community 29 - "provider-mock"
Cohesion: 0.33
Nodes (6): build, command, expose, image, pull_policy, provider-mock

### Community 30 - "healthcheck"
Cohesion: 0.40
Nodes (5): healthcheck, interval, retries, test, timeout

## Knowledge Gaps
- **4 isolated node(s):** `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25`, `PostgreSQL 17`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 114 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **6 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Insider One Notification System Implementation Plan` connect `Insider One Notification System Implementation Plan` to `Progress`, `Notification`?**
  _High betweenness centrality (0.103) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Channel` (e.g. with `Milestone 1 — Migrations, domain and repository` and `TestValidationRejectsInvalidFields()`) actually correct?**
  _`Channel` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _4 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.09661016949152543 - nodes in this community are weakly interconnected._
- **Why does `Milestone 1 — Migrations, domain and repository` connect `Notification` to `Insider One Notification System Implementation Plan`, `Channel`, `CreateInput`?**
  _High betweenness centrality (0.092) - this node is a cross-community bridge._
- **Should `Progress` be split into smaller, more focused modules?**
  _Cohesion score 0.07142857142857142 - nodes in this community are weakly interconnected._
- **Why does `Channel` connect `Channel` to `context.Context`, `worker_test.go`, `Notification`, `create.go`, `testing.T`, `time.Time`, `CreateInput`?**
  _High betweenness centrality (0.055) - this node is a cross-community bridge._
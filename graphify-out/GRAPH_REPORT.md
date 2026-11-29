# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 48 files · ~23,470 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 7 file(s) not represented in the graph (top: (none) 6, .toml 1)

## Summary
- 385 nodes · 1033 edges · 31 communities (17 shown, 14 thin omitted)
- Extraction: 96% EXTRACTED · 4% INFERRED · 0% AMBIGUOUS · INFERRED: 46 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `4a477486`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- 001_init.up.sql
- testing.T
- Progress
- services
- worker_test.go
- Delay
- bootstrap_test.sh
- api
- Notification
- worker
- StartPostgres
- time.Time
- github.com/BerkinZorba/Insider
- migrate
- context.Context
- db
- migrate
- provider-mock
- healthcheck

## God Nodes (most connected - your core abstractions)
1. `Channel` - 20 edges
2. `Notification` - 18 edges
3. `Claim` - 16 edges
4. `Postgres` - 15 edges
5. `StartPostgres()` - 15 edges
6. `runBurst()` - 14 edges
7. `openQueueTest()` - 14 edges
8. `startTestWorker()` - 13 edges
9. `TestWorkerShutdown()` - 12 edges
10. `Permit` - 12 edges

## Surprising Connections (you probably didn't know these)
- `Milestone 2 — Claim, pace, deliver and recover` --references--> `Claim`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Channel`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Notification`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Priority`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `CreateInput`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Notification Lifecycle Flow** — internal_domain_notification, internal_queue_worker, internal_delivery_webhook [EXTRACTED 0.90]

## Communities (31 total, 14 thin omitted)

### Community 1 - "001_init.up.sql"
Cohesion: 0.26
Nodes (14): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+6 more)

### Community 2 - "testing.T"
Cohesion: 0.12
Nodes (31): openWebhook(), TestWebhookHTTPS(), TestWebhookResponseDecisions(), TestWebhookTransportFailures(), TestWebhookWriteHandoffAndAcceptance(), CanTransition(), TestTransitions(), acquirePermit() (+23 more)

### Community 3 - "Progress"
Cohesion: 0.06
Nodes (29): graphify, Project Commands, Token & Workflow Rules, Dispatch and failures, Notification system architecture, Queue and lifecycle, Runtime and telemetry, Scope and stack (+21 more)

### Community 4 - "services"
Cohesion: 0.22
Nodes (8): services, volumes, db-data, x-app, build, image, pull_policy, x-database-url

### Community 6 - "Delay"
Cohesion: 0.22
Nodes (7): fixedSource, Delay(), retryAfterDelay(), TestDelayEqualJitter(), TestDelayRetryAfter(), TestBucketRollingWindowAndIdleCapacity(), waitForToken()

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "api"
Cohesion: 0.25
Nodes (8): build, command, environment, image, ports, pull_policy, DATABASE_URL, api

### Community 10 - "Notification"
Cohesion: 0.10
Nodes (13): acceptNotification(), acceptanceID(), Result, Webhook, NewWebhook(), readFinalResponse(), responseResult(), Notification (+5 more)

### Community 11 - "worker"
Cohesion: 0.25
Nodes (8): PROVIDER_URL, worker, build, command, environment, expose, image, pull_policy

### Community 12 - "StartPostgres"
Cohesion: 0.13
Nodes (28): BenchmarkBurstDispatch(), checkWindow(), runBurst(), TestBurstDispatch(), waitForBurst(), claimForTest(), closeOnExit(), expireClaim() (+20 more)

### Community 21 - "time.Time"
Cohesion: 0.12
Nodes (21): Milestone 1 — Migrations, domain and repository, canonicalNotification, Priority, canonicalize(), hashCanonical(), HashCreate(), HashCreateBatch(), TestIdempotencyHashSeparatesOperationsAndBatchOrder() (+13 more)

### Community 25 - "migrate"
Cohesion: 0.29
Nodes (7): condition, db, command, depends_on, image, volumes, migrate

### Community 26 - "context.Context"
Cohesion: 0.10
Nodes (25): main(), run(), AttemptOutcome, Attempt, AttemptResult, Channel, Claim, Sender (+17 more)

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 103 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **14 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Insider One Notification System Implementation Plan` connect `Progress` to `time.Time`?**
  _High betweenness centrality (0.117) - this node is a cross-community bridge._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _4 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.11861861861861862 - nodes in this community are weakly interconnected._
- **Why does `Milestone 1 — Migrations, domain and repository` connect `time.Time` to `Notification`, `context.Context`, `Progress`?**
  _High betweenness centrality (0.099) - this node is a cross-community bridge._
- **Should `Progress` be split into smaller, more focused modules?**
  _Cohesion score 0.06060606060606061 - nodes in this community are weakly interconnected._
- **Why does `Channel` connect `context.Context` to `testing.T`, `worker_test.go`, `Notification`, `StartPostgres`, `time.Time`?**
  _High betweenness centrality (0.058) - this node is a cross-community bridge._
- **Should `worker_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.11892583120204604 - nodes in this community are weakly interconnected._
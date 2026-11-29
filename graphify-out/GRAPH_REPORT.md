# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 45 files · ~18,784 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 7 file(s) not represented in the graph (top: (none) 6, .toml 1)

## Summary
- 324 nodes · 713 edges · 25 communities (11 shown, 14 thin omitted)
- Extraction: 96% EXTRACTED · 4% INFERRED · 0% AMBIGUOUS · INFERRED: 30 edges (avg confidence: 0.87)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `9f78cdef`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- 001_init.up.sql
- testing.T
- Progress
- services
- webhook.go
- go_pkg_time
- bootstrap_test.sh
- api
- worker_test.go
- context.Context
- github.com/BerkinZorba/Insider
- worker_test.go
- domain/idempotency.go

## God Nodes (most connected - your core abstractions)
1. `Channel` - 14 edges
2. `Notification` - 13 edges
3. `notifications` - 12 edges
4. `Permit` - 10 edges
5. `Claim` - 9 edges
6. `Postgres` - 9 edges
7. `TestMigrations()` - 9 edges
8. `createAtomically()` - 9 edges
9. `openWebhook()` - 8 edges
10. `openQueueTest()` - 8 edges

## Surprising Connections (you probably didn't know these)
- `Milestone 2 — Claim, pace, deliver and recover` --references--> `Claim`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Priority`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Channel`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `CreateInput`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Notification`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Notification Lifecycle Flow** — internal_domain_notification, internal_queue_worker, internal_delivery_webhook [EXTRACTED 0.90]

## Communities (25 total, 14 thin omitted)

### Community 1 - "001_init.up.sql"
Cohesion: 0.26
Nodes (14): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+6 more)

### Community 2 - "testing.T"
Cohesion: 0.21
Nodes (19): acquirePermit(), assertBlocked(), dbTime(), nextTime(), openLimiters(), TestPostgresPermits(), NewPostgres(), checkBatchRollback() (+11 more)

### Community 3 - "Progress"
Cohesion: 0.06
Nodes (29): graphify, Project Commands, Token & Workflow Rules, Dispatch and failures, Notification system architecture, Queue and lifecycle, Runtime and telemetry, Scope and stack (+21 more)

### Community 4 - "services"
Cohesion: 0.06
Nodes (33): condition, environment, healthcheck, image, volumes, db, POSTGRES_DB, POSTGRES_PASSWORD (+25 more)

### Community 5 - "webhook.go"
Cohesion: 0.07
Nodes (13): acceptNotification(), Outcome, Result, Webhook, acceptanceID(), NewWebhook(), readFinalResponse(), responseResult() (+5 more)

### Community 6 - "go_pkg_time"
Cohesion: 0.12
Nodes (11): fixedSource, Delay(), retryAfterDelay(), TestDelayEqualJitter(), TestDelayRetryAfter(), TestBucketRollingWindowAndIdleCapacity(), waitForToken(), discardSession() (+3 more)

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "api"
Cohesion: 0.10
Nodes (22): build, command, depends_on, environment, image, ports, pull_policy, migrate (+14 more)

### Community 12 - "worker_test.go"
Cohesion: 0.15
Nodes (7): checkConstraints(), checkMigrationVersion(), checkSchema(), migrationRunner(), migrationRunnerAt(), TestMigrations(), StartPostgres()

### Community 21 - "context.Context"
Cohesion: 0.10
Nodes (28): Milestone 1 — Migrations, domain and repository, Priority, Channel, Claim, CreateInput, Notification, Status, checkLease() (+20 more)

### Community 26 - "domain/idempotency.go"
Cohesion: 0.23
Nodes (11): canonicalNotification, canonicalize(), hashCanonical(), HashCreate(), HashCreateBatch(), TestIdempotencyHashSeparatesOperationsAndBatchOrder(), TestIdempotencyHashUsesTypedInput(), createAtomically() (+3 more)

## Knowledge Gaps
- **4 isolated node(s):** `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25`, `PostgreSQL 17`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 103 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **14 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Insider One Notification System Implementation Plan` connect `Progress` to `context.Context`?**
  _High betweenness centrality (0.127) - this node is a cross-community bridge._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _4 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Progress` be split into smaller, more focused modules?**
  _Cohesion score 0.06060606060606061 - nodes in this community are weakly interconnected._
- **Why does `Milestone 1 — Migrations, domain and repository` connect `context.Context` to `Progress`?**
  _High betweenness centrality (0.109) - this node is a cross-community bridge._
- **Should `services` be split into smaller, more focused modules?**
  _Cohesion score 0.058823529411764705 - nodes in this community are weakly interconnected._
- **Why does `Notification` connect `context.Context` to `webhook.go`?**
  _High betweenness centrality (0.053) - this node is a cross-community bridge._
- **Should `webhook.go` be split into smaller, more focused modules?**
  _Cohesion score 0.06765327695560254 - nodes in this community are weakly interconnected._
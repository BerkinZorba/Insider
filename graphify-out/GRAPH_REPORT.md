# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 38 files · ~15,180 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 7 file(s) not represented in the graph (top: (none) 6, .toml 1)

## Summary
- 260 nodes · 501 edges · 27 communities (10 shown, 17 thin omitted)
- Extraction: 97% EXTRACTED · 3% INFERRED · 0% AMBIGUOUS · INFERRED: 14 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1bdad6c9`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- 001_init.up.sql
- notifications_test.go
- Progress
- services
- internal/delivery/webhook.go
- provider-mock/main.go
- bootstrap_test.sh
- Postgres
- api
- healthcheck
- worker_test.go
- context.Context
- github.com/BerkinZorba/Insider
- internal/ratelimit/bucket.go
- domain/idempotency.go

## God Nodes (most connected - your core abstractions)
1. `notifications` - 12 edges
2. `Notification` - 10 edges
3. `Postgres` - 9 edges
4. `TestMigrations()` - 9 edges
5. `createAtomically()` - 9 edges
6. `Claim` - 8 edges
7. `TestClaim()` - 8 edges
8. `openQueueTest()` - 8 edges
9. `api` - 8 edges
10. `worker` - 8 edges

## Surprising Connections (you probably didn't know these)
- `TestMigrations()` --calls--> `Open()`  [INFERRED]
  internal/repository/migrations_test.go → internal/repository/postgres.go
- `TestCreateAndReadNotifications()` --calls--> `Open()`  [INFERRED]
  internal/repository/notifications_test.go → internal/repository/postgres.go
- `canonicalNotification` --references--> `Priority`  [EXTRACTED]
  internal/domain/idempotency.go → internal/domain/notification.go
- `TestClaim()` --calls--> `WaitForClaim()`  [EXTRACTED]
  internal/queue/worker_test.go → internal/queue/worker.go
- `TestTransitions()` --calls--> `CanTransition()`  [INFERRED]
  internal/domain/state_test.go → internal/domain/state.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Notification Lifecycle Flow** — internal_domain_notification, internal_queue_worker, internal_delivery_webhook [EXTRACTED 0.90]

## Communities (27 total, 17 thin omitted)

### Community 1 - "001_init.up.sql"
Cohesion: 0.26
Nodes (14): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+6 more)

### Community 2 - "notifications_test.go"
Cohesion: 0.20
Nodes (18): checkConstraints(), checkMigrationVersion(), checkSchema(), migrationRunner(), migrationRunnerAt(), TestMigrations(), checkBatchRollback(), checkBatchStatus() (+10 more)

### Community 3 - "Progress"
Cohesion: 0.06
Nodes (30): graphify, Project Commands, Token & Workflow Rules, Dispatch and failures, Notification system architecture, Queue and lifecycle, Runtime and telemetry, Scope and stack (+22 more)

### Community 4 - "services"
Cohesion: 0.09
Nodes (21): condition, db, command, depends_on, image, volumes, build, command (+13 more)

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "Postgres"
Cohesion: 0.15
Nodes (8): openQueueTest(), queueTestID(), seedNotification(), TestCancelRace(), TestClaim(), Open(), StartPostgres(), Postgres

### Community 10 - "api"
Cohesion: 0.10
Nodes (22): build, command, depends_on, environment, image, ports, pull_policy, migrate (+14 more)

### Community 11 - "healthcheck"
Cohesion: 0.17
Nodes (12): environment, healthcheck, image, volumes, POSTGRES_DB, POSTGRES_PASSWORD, POSTGRES_USER, interval (+4 more)

### Community 21 - "context.Context"
Cohesion: 0.12
Nodes (24): Priority, Channel, Claim, CreateInput, Notification, Status, checkLease(), WaitForClaim() (+16 more)

### Community 26 - "domain/idempotency.go"
Cohesion: 0.33
Nodes (7): canonicalNotification, canonicalize(), hashCanonical(), HashCreate(), HashCreateBatch(), TestIdempotencyHashSeparatesOperationsAndBatchOrder(), TestIdempotencyHashUsesTypedInput()

## Knowledge Gaps
- **6 isolated node(s):** `github.com/BerkinZorba/Insider`, `GOWORK`, `internal/ratelimit/bucket.go`, `Go 1.25`, `PostgreSQL 17` (+1 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 93 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **17 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `services` connect `services` to `api`, `healthcheck`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `internal/ratelimit/bucket.go` to the rest of the system?**
  _6 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Progress` be split into smaller, more focused modules?**
  _Cohesion score 0.058823529411764705 - nodes in this community are weakly interconnected._
- **Why does `db` connect `healthcheck` to `services`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `services` be split into smaller, more focused modules?**
  _Cohesion score 0.09090909090909091 - nodes in this community are weakly interconnected._
- **Why does `worker` connect `api` to `services`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._
- **Should `Postgres` be split into smaller, more focused modules?**
  _Cohesion score 0.14619883040935672 - nodes in this community are weakly interconnected._
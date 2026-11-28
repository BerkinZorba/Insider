# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 35 files · ~13,196 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 7 file(s) not represented in the graph (top: (none) 6, .toml 1)

## Summary
- 241 nodes · 413 edges · 23 communities (12 shown, 11 thin omitted)
- Extraction: 97% EXTRACTED · 3% INFERRED · 0% AMBIGUOUS · INFERRED: 11 edges (avg confidence: 0.86)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `d2bc0b31`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Insider
- 001_init.up.sql
- notifications_test.go
- Progress
- services
- PostgreSQL schema
- provider-mock/main.go
- bootstrap_test.sh
- CreateInput
- api
- healthcheck
- migrations_test.go
- notifications.go
- github.com/BerkinZorba/Insider

## God Nodes (most connected - your core abstractions)
1. `notifications` - 12 edges
2. `Postgres` - 10 edges
3. `CreateInput` - 10 edges
4. `createAtomically()` - 9 edges
5. `Notification` - 9 edges
6. `TestMigrations()` - 9 edges
7. `api` - 8 edges
8. `worker` - 8 edges
9. `Progress` - 7 edges
10. `HashCreate()` - 7 edges

## Surprising Connections (you probably didn't know these)
- `TestCreateAndReadNotifications()` --calls--> `migrationRunner()`  [INFERRED]
  internal/repository/notifications_test.go → internal/repository/migrations_test.go
- `TestCreateAndReadNotifications()` --calls--> `Open()`  [INFERRED]
  internal/repository/notifications_test.go → internal/repository/postgres.go
- `TestMigrations()` --calls--> `Open()`  [INFERRED]
  internal/repository/migrations_test.go → internal/repository/postgres.go
- `TestIdempotencyHashSeparatesOperationsAndBatchOrder()` --calls--> `HashCreate()`  [INFERRED]
  internal/domain/idempotency_test.go → internal/domain/idempotency.go
- `TestIdempotencyHashUsesTypedInput()` --calls--> `HashCreate()`  [INFERRED]
  internal/domain/idempotency_test.go → internal/domain/idempotency.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Notification Lifecycle Flow** — internal_domain_notification, internal_queue_worker, internal_delivery_webhook [EXTRACTED 0.90]

## Communities (23 total, 11 thin omitted)

### Community 0 - "Insider"
Cohesion: 0.25
Nodes (7): Dispatch and failures, Notification system architecture, Queue and lifecycle, Runtime and telemetry, Scope and stack, Go 1.25, PostgreSQL 17

### Community 1 - "001_init.up.sql"
Cohesion: 0.26
Nodes (14): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+6 more)

### Community 2 - "notifications_test.go"
Cohesion: 0.22
Nodes (14): CanTransition(), TestTransitions(), checkBatchRollback(), checkBatchStatus(), checkConcurrentIdempotency(), checkCreateGetAndReplay(), checkItemIDs(), checkListFiltersAndSeek() (+6 more)

### Community 3 - "Progress"
Cohesion: 0.08
Nodes (23): graphify, Project Commands, Token & Workflow Rules, Global constraints and execution, Insider One Notification System Implementation Plan, Milestone 0 — Bootstrap, Milestone 1 — Migrations, domain and repository, Milestone 2 — Claim, pace, deliver and recover (+15 more)

### Community 4 - "services"
Cohesion: 0.09
Nodes (21): condition, db, command, depends_on, image, volumes, build, command (+13 more)

### Community 5 - "PostgreSQL schema"
Cohesion: 0.67
Nodes (3): internal/delivery/webhook.go, internal/queue/worker.go, internal/ratelimit/bucket.go

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "CreateInput"
Cohesion: 0.22
Nodes (10): canonicalNotification, CreateInput, Notification, Priority, canonicalize(), hashCanonical(), HashCreate(), HashCreateBatch() (+2 more)

### Community 10 - "api"
Cohesion: 0.10
Nodes (22): build, command, depends_on, environment, image, ports, pull_policy, migrate (+14 more)

### Community 11 - "healthcheck"
Cohesion: 0.17
Nodes (12): environment, healthcheck, image, volumes, POSTGRES_DB, POSTGRES_PASSWORD, POSTGRES_USER, interval (+4 more)

### Community 12 - "migrations_test.go"
Cohesion: 0.13
Nodes (8): checkConstraints(), checkMigrationVersion(), checkSchema(), migrationRunner(), migrationRunnerAt(), TestMigrations(), StartPostgres(), Postgres

### Community 21 - "notifications.go"
Cohesion: 0.11
Nodes (16): createAtomically(), finalizeReservation(), reserveOrReplay(), ceilMicrosecond(), newID(), scanNotification(), Open(), AcceptedBatch (+8 more)

## Knowledge Gaps
- **6 isolated node(s):** `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25`, `PostgreSQL 17`, `internal/delivery/webhook.go` (+1 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 94 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **11 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `services` connect `services` to `api`, `healthcheck`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _6 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Progress` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `db` connect `healthcheck` to `services`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `services` be split into smaller, more focused modules?**
  _Cohesion score 0.09090909090909091 - nodes in this community are weakly interconnected._
- **Why does `worker` connect `api` to `services`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `api` be split into smaller, more focused modules?**
  _Cohesion score 0.09523809523809523 - nodes in this community are weakly interconnected._
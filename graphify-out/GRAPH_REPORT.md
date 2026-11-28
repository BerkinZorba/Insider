# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 30 files · ~9,455 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 7 file(s) not represented in the graph (top: (none) 6, .toml 1)

## Summary
- 186 nodes · 227 edges · 23 communities (11 shown, 12 thin omitted)
- Extraction: 98% EXTRACTED · 2% INFERRED · 0% AMBIGUOUS · INFERRED: 4 edges (avg confidence: 0.88)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `2e304cd0`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Insider
- 001_init.up.sql
- Insider One Notification System Implementation Plan
- Progress
- services
- PostgreSQL schema
- provider-mock/main.go
- bootstrap_test.sh
- notification.go
- api
- healthcheck
- migrations_test.go
- repository/postgres.go
- github.com/BerkinZorba/Insider

## God Nodes (most connected - your core abstractions)
1. `notifications` - 12 edges
2. `TestMigrations()` - 9 edges
3. `api` - 8 edges
4. `worker` - 8 edges
5. `Insider One Notification System Implementation Plan` - 7 edges
6. `Progress` - 7 edges
7. `services` - 6 edges
8. `provider-mock` - 6 edges
9. `Notification` - 5 edges
10. `Postgres` - 5 edges

## Surprising Connections (you probably didn't know these)
- `TestMigrations()` --calls--> `Open()`  [INFERRED]
  internal/repository/migrations_test.go → internal/repository/postgres.go
- `TestTransitions()` --calls--> `CanTransition()`  [INFERRED]
  internal/domain/state_test.go → internal/domain/state.go
- `CanTransition()` --references--> `Status`  [EXTRACTED]
  internal/domain/state.go → internal/domain/notification.go
- `TestMigrations()` --calls--> `StartPostgres()`  [EXTRACTED]
  internal/repository/migrations_test.go → internal/testsupport/postgres.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Notification Lifecycle Flow** — internal_domain_notification, internal_queue_worker, internal_delivery_webhook [EXTRACTED 0.90]

## Communities (23 total, 12 thin omitted)

### Community 0 - "Insider"
Cohesion: 0.25
Nodes (7): Dispatch and failures, Notification system architecture, Queue and lifecycle, Runtime and telemetry, Scope and stack, Go 1.25, PostgreSQL 17

### Community 1 - "001_init.up.sql"
Cohesion: 0.26
Nodes (14): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+6 more)

### Community 2 - "Insider One Notification System Implementation Plan"
Cohesion: 0.29
Nodes (7): Current Focus, Milestone 0 — Bootstrap, Milestone 1 — Migrations, domain and repository, Milestone 2 — Claim, pace, deliver and recover, Milestone 3 — HTTP and operations, Milestone 4 — Delivery gate and time-boxed bonuses, Progress

### Community 3 - "Progress"
Cohesion: 0.11
Nodes (16): graphify, Project Commands, Token & Workflow Rules, Global constraints and execution, Insider One Notification System Implementation Plan, Milestone 0 — Bootstrap, Milestone 1 — Migrations, domain and repository, Milestone 2 — Claim, pace, deliver and recover (+8 more)

### Community 4 - "services"
Cohesion: 0.09
Nodes (21): condition, db, command, depends_on, image, volumes, build, command (+13 more)

### Community 5 - "PostgreSQL schema"
Cohesion: 0.67
Nodes (3): internal/delivery/webhook.go, internal/queue/worker.go, internal/ratelimit/bucket.go

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "notification.go"
Cohesion: 0.33
Nodes (7): Channel, CreateInput, Notification, Priority, Status, CanTransition(), TestTransitions()

### Community 10 - "api"
Cohesion: 0.10
Nodes (22): build, command, depends_on, environment, image, ports, pull_policy, migrate (+14 more)

### Community 11 - "healthcheck"
Cohesion: 0.17
Nodes (12): environment, healthcheck, image, volumes, POSTGRES_DB, POSTGRES_PASSWORD, POSTGRES_USER, interval (+4 more)

### Community 12 - "migrations_test.go"
Cohesion: 0.12
Nodes (8): checkConstraints(), checkMigrationVersion(), checkSchema(), migrationRunner(), migrationRunnerAt(), TestMigrations(), StartPostgres(), Postgres

## Knowledge Gaps
- **6 isolated node(s):** `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25`, `PostgreSQL 17`, `internal/delivery/webhook.go` (+1 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 94 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **12 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `services` connect `services` to `api`, `healthcheck`?**
  _High betweenness centrality (0.069) - this node is a cross-community bridge._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _6 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Progress` be split into smaller, more focused modules?**
  _Cohesion score 0.10526315789473684 - nodes in this community are weakly interconnected._
- **Why does `db` connect `healthcheck` to `services`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `services` be split into smaller, more focused modules?**
  _Cohesion score 0.09090909090909091 - nodes in this community are weakly interconnected._
- **Why does `worker` connect `api` to `services`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Should `api` be split into smaller, more focused modules?**
  _Cohesion score 0.09523809523809523 - nodes in this community are weakly interconnected._
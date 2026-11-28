# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 22 files · ~6,386 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 8 file(s) not represented in the graph (top: (none) 7, .toml 1)

## Summary
- 123 nodes · 116 edges · 23 communities (11 shown, 12 thin omitted)
- Extraction: 98% EXTRACTED · 2% INFERRED · 0% AMBIGUOUS · INFERRED: 2 edges (avg confidence: 0.9)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `88ea3fac`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Insider
- AGENTS.md
- Insider One Notification System Implementation Plan
- Progress
- services
- PostgreSQL schema
- provider-mock/main.go
- bootstrap_test.sh
- internal/domain/notification.go
- api
- healthcheck
- worker
- migrate
- internal/repository/postgres.go
- github.com/BerkinZorba/Insider

## God Nodes (most connected - your core abstractions)
1. `api` - 8 edges
2. `worker` - 8 edges
3. `Insider One Notification System Implementation Plan` - 7 edges
4. `Progress` - 7 edges
5. `services` - 6 edges
6. `provider-mock` - 6 edges
7. `db` - 5 edges
8. `healthcheck` - 5 edges
9. `migrate` - 5 edges
10. `Notification system architecture` - 5 edges

## Surprising Connections (you probably didn't know these)
- None detected - all connections are within the same source files.

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Notification Lifecycle Flow** — internal_domain_notification, internal_queue_worker, internal_delivery_webhook [EXTRACTED 0.90]

## Communities (23 total, 12 thin omitted)

### Community 0 - "Insider"
Cohesion: 0.25
Nodes (7): Dispatch and failures, Notification system architecture, Queue and lifecycle, Runtime and telemetry, Scope and stack, Go 1.25, PostgreSQL 17

### Community 1 - "AGENTS.md"
Cohesion: 0.29
Nodes (7): Global constraints and execution, Insider One Notification System Implementation Plan, Milestone 0 — Bootstrap, Milestone 1 — Migrations, domain and repository, Milestone 2 — Claim, pace, deliver and recover, Milestone 3 — HTTP and operations, Milestone 4 — Required delivery gate and time-boxed bonuses

### Community 2 - "Insider One Notification System Implementation Plan"
Cohesion: 0.29
Nodes (7): Current Focus, Milestone 0 — Bootstrap, Milestone 1 — Migrations, domain and repository, Milestone 2 — Claim, pace, deliver and recover, Milestone 3 — HTTP and operations, Milestone 4 — Delivery gate and time-boxed bonuses, Progress

### Community 3 - "Progress"
Cohesion: 0.17
Nodes (9): graphify, Project Commands, Token & Workflow Rules, `001_init.up.sql` and `001_init.down.sql`, Optional migration, PostgreSQL schema, State transitions and atomic writes, Run & check (+1 more)

### Community 4 - "services"
Cohesion: 0.13
Nodes (14): build, command, expose, image, pull_policy, services, provider-mock, volumes (+6 more)

### Community 5 - "PostgreSQL schema"
Cohesion: 0.67
Nodes (3): internal/delivery/webhook.go, internal/queue/worker.go, internal/ratelimit/bucket.go

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 10 - "api"
Cohesion: 0.17
Nodes (12): build, command, depends_on, image, ports, pull_policy, migrate, provider-mock (+4 more)

### Community 11 - "healthcheck"
Cohesion: 0.17
Nodes (12): environment, healthcheck, image, volumes, POSTGRES_DB, POSTGRES_PASSWORD, POSTGRES_USER, interval (+4 more)

### Community 12 - "worker"
Cohesion: 0.20
Nodes (10): environment, DATABASE_URL, PROVIDER_URL, worker, build, command, environment, expose (+2 more)

### Community 13 - "migrate"
Cohesion: 0.29
Nodes (7): condition, db, command, depends_on, image, volumes, migrate

## Knowledge Gaps
- **8 isolated node(s):** `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25`, `PostgreSQL 17`, `internal/delivery/webhook.go` (+3 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 82 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **12 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `services` connect `services` to `api`, `healthcheck`, `worker`, `migrate`?**
  _High betweenness centrality (0.160) - this node is a cross-community bridge._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _8 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `services` be split into smaller, more focused modules?**
  _Cohesion score 0.13333333333333333 - nodes in this community are weakly interconnected._
- **Why does `db` connect `healthcheck` to `services`?**
  _High betweenness centrality (0.071) - this node is a cross-community bridge._
- **Why does `worker` connect `worker` to `api`, `services`?**
  _High betweenness centrality (0.070) - this node is a cross-community bridge._
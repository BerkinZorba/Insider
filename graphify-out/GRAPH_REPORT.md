# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 63 files · ~35,323 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 7 file(s) not represented in the graph (top: (none) 6, .toml 1)

## Summary
- 592 nodes · 1940 edges · 40 communities (25 shown, 15 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 142 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `a7bd493c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- testing.T
- 001_init.up.sql
- .Send
- Progress
- services
- worker_test.go
- context.Context
- bootstrap_test.sh
- api
- provider-mock/main.go
- worker
- StartPostgres
- compose_test.go
- .dispatch
- Delay
- Claim
- DeliveryMetrics
- time.Time
- github.com/jackc/pgx/v5/pgxpool.Pool
- github.com/BerkinZorba/Insider
- Channel
- migrate
- log/slog.Logger
- db
- migrate
- provider-mock
- healthcheck
- Milestone 4: Delivery Gate and Bonuses

## God Nodes (most connected - your core abstractions)
1. `Channel` - 32 edges
2. `NewHandler()` - 29 edges
3. `Notification` - 27 edges
4. `serve()` - 21 edges
5. `requestProblem` - 20 edges
6. `CreateInput` - 20 edges
7. `StartPostgres()` - 20 edges
8. `Claim` - 16 edges
9. `assertAPIError()` - 15 edges
10. `openQueueTest()` - 15 edges

## Surprising Connections (you probably didn't know these)
- `Milestone 2 — Claim, pace, deliver and recover` --references--> `Claim`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Channel`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `CreateInput`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Status`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Notification`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go

## Import Cycles
- None detected.

## Communities (40 total, 15 thin omitted)

### Community 0 - "testing.T"
Cohesion: 0.09
Nodes (57): spaceReader, assertContractResponse(), loadContract(), TestContractCreate(), TestContractNotifications(), TestContractOperations(), assertAPIError(), assertReplay() (+49 more)

### Community 1 - "001_init.up.sql"
Cohesion: 0.26
Nodes (14): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+6 more)

### Community 2 - ".Send"
Cohesion: 0.13
Nodes (8): acceptanceID(), Result, Webhook, readFinalResponse(), responseResult(), burstChannelTrace, burstSender, burstTrace

### Community 3 - "Progress"
Cohesion: 0.05
Nodes (35): graphify, Project Commands, Token & Workflow Rules, OpenAPI Contract, Architecture Specification, Dispatch and failures, Notification system architecture, Queue and lifecycle (+27 more)

### Community 4 - "services"
Cohesion: 0.22
Nodes (8): services, volumes, db-data, x-app, build, image, pull_policy, x-database-url

### Community 5 - "worker_test.go"
Cohesion: 0.10
Nodes (5): errorResponse, healthResponse, Outcome, ValidationError, TestStartPostgresWaitsForPublishedPort()

### Community 6 - "context.Context"
Cohesion: 0.18
Nodes (3): notificationRepository, notificationStoreStub, Worker

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "api"
Cohesion: 0.25
Nodes (8): build, command, environment, image, ports, pull_policy, DATABASE_URL, api

### Community 10 - "provider-mock/main.go"
Cohesion: 0.09
Nodes (37): createHandler, createPayload, listCursorToken, listRequest, notificationHandler, operationsHandler, requestProblem, acceptNotification() (+29 more)

### Community 11 - "worker"
Cohesion: 0.25
Nodes (8): PROVIDER_URL, worker, build, command, environment, expose, image, pull_policy

### Community 12 - "StartPostgres"
Cohesion: 0.10
Nodes (39): run(), NewWebhook(), BenchmarkBurstDispatch(), checkWindow(), runBurst(), TestBurstDispatch(), waitForBurst(), NewWorker() (+31 more)

### Community 14 - "compose_test.go"
Cohesion: 0.28
Nodes (12): notification, checkMetric(), checkWorkerMetrics(), docker(), request(), requestJSON(), requireJSON(), run() (+4 more)

### Community 15 - ".dispatch"
Cohesion: 0.23
Nodes (6): metricsSender, Attempt, AttemptResult, attemptDestination(), execFenced(), lockClaim()

### Community 16 - "Delay"
Cohesion: 0.22
Nodes (7): fixedSource, Delay(), retryAfterDelay(), TestDelayEqualJitter(), TestDelayRetryAfter(), TestBucketRollingWindowAndIdleCapacity(), waitForToken()

### Community 18 - "Claim"
Cohesion: 0.29
Nodes (5): Claim, checkLease(), WaitForClaim(), Postgres, ClaimStore

### Community 20 - "time.Time"
Cohesion: 0.07
Nodes (37): createRepository, notificationPageResponse, notificationResponse, notificationStoreStub, Milestone 1 — Migrations, domain and repository, canonicalNotification, canonicalize(), hashCanonical() (+29 more)

### Community 21 - "github.com/jackc/pgx/v5/pgxpool.Pool"
Cohesion: 0.36
Nodes (7): acquirePermit(), assertBlocked(), dbTime(), nextTime(), openLimiters(), TestPostgresPermits(), NewPostgres()

### Community 23 - "Channel"
Cohesion: 0.31
Nodes (5): Channel, discardSession(), Postgres, lane, Permit

### Community 25 - "migrate"
Cohesion: 0.29
Nodes (7): condition, db, command, depends_on, image, volumes, migrate

### Community 26 - "log/slog.Logger"
Cohesion: 0.29
Nodes (6): Dependencies, main(), run(), main(), NewLogger(), NotificationLogger()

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
- **9 isolated node(s):** `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25`, `PostgreSQL 17`, `OpenAPI Contract` (+4 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 138 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **15 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Insider One Notification System Implementation Plan` connect `Progress` to `time.Time`?**
  _High betweenness centrality (0.104) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Channel` (e.g. with `Milestone 1 — Migrations, domain and repository` and `TestValidationRejectsInvalidFields()`) actually correct?**
  _`Channel` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _9 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.09324009324009325 - nodes in this community are weakly interconnected._
- **Why does `Milestone 1 — Migrations, domain and repository` connect `time.Time` to `Progress`, `Channel`?**
  _High betweenness centrality (0.094) - this node is a cross-community bridge._
- **Are the 24 inferred relationships involving `NewHandler()` (e.g. with `TestContractCreate()` and `TestContractNotifications()`) actually correct?**
  _`NewHandler()` has 24 INFERRED edges - model-reasoned connections that need verification._
- **Should `.Send` be split into smaller, more focused modules?**
  _Cohesion score 0.13450292397660818 - nodes in this community are weakly interconnected._
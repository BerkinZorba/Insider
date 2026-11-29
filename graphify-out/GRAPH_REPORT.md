# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 61 files · ~31,669 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 7 file(s) not represented in the graph (top: (none) 6, .toml 1)

## Summary
- 563 nodes · 1842 edges · 32 communities (25 shown, 7 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 138 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `f1964aee`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- testing.T
- 001_init.up.sql
- notifications_test.go
- Progress
- services
- worker_test.go
- Notification
- bootstrap_test.sh
- api
- provider-mock/main.go
- worker
- StartPostgres
- api/doc.go
- pagination.go
- .Send
- context.Context
- createAtomically
- time.Time
- time.Time
- github.com/BerkinZorba/Insider
- DeliveryMetrics
- migrate
- context.Context
- db
- migrate
- provider-mock
- healthcheck
- Milestone 4: Delivery Gate and Bonuses

## God Nodes (most connected - your core abstractions)
1. `Channel` - 32 edges
2. `NewHandler()` - 28 edges
3. `Notification` - 27 edges
4. `requestProblem` - 20 edges
5. `serve()` - 20 edges
6. `CreateInput` - 20 edges
7. `StartPostgres()` - 17 edges
8. `Claim` - 16 edges
9. `openQueueTest()` - 15 edges
10. `assertAPIError()` - 14 edges

## Surprising Connections (you probably didn't know these)
- `Milestone 2 — Claim, pace, deliver and recover` --references--> `Claim`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Channel`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Notification`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Status`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `CreateInput`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go

## Import Cycles
- None detected.

## Communities (32 total, 7 thin omitted)

### Community 0 - "testing.T"
Cohesion: 0.07
Nodes (62): spaceReader, assertContractResponse(), loadContract(), TestContractCreate(), TestContractNotifications(), TestContractOperations(), assertAPIError(), assertReplay() (+54 more)

### Community 1 - "001_init.up.sql"
Cohesion: 0.26
Nodes (14): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+6 more)

### Community 2 - "notifications_test.go"
Cohesion: 0.16
Nodes (11): Attempt, AttemptResult, Claim, checkLease(), WaitForClaim(), attemptDestination(), execFenced(), lockClaim() (+3 more)

### Community 3 - "Progress"
Cohesion: 0.05
Nodes (34): graphify, Project Commands, Token & Workflow Rules, OpenAPI Contract, Architecture Specification, Dispatch and failures, Notification system architecture, Queue and lifecycle (+26 more)

### Community 4 - "services"
Cohesion: 0.22
Nodes (8): services, volumes, db-data, x-app, build, image, pull_policy, x-database-url

### Community 5 - "worker_test.go"
Cohesion: 0.11
Nodes (3): healthResponse, Outcome, ValidationError

### Community 6 - "Notification"
Cohesion: 0.17
Nodes (6): metricsSender, notificationStoreStub, Notification, scanNotification(), Sender, sendFunc

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "api"
Cohesion: 0.25
Nodes (8): build, command, environment, image, ports, pull_policy, DATABASE_URL, api

### Community 10 - "provider-mock/main.go"
Cohesion: 0.13
Nodes (28): createHandler, createPayload, errorResponse, notificationHandler, operationsHandler, requestProblem, acceptNotification(), decodeBatch() (+20 more)

### Community 11 - "worker"
Cohesion: 0.25
Nodes (8): PROVIDER_URL, worker, build, command, environment, expose, image, pull_policy

### Community 12 - "StartPostgres"
Cohesion: 0.09
Nodes (43): main(), run(), main(), run(), Webhook, NewWebhook(), NewLogger(), BenchmarkBurstDispatch() (+35 more)

### Community 14 - "api/doc.go"
Cohesion: 0.22
Nodes (7): fixedSource, Delay(), retryAfterDelay(), TestDelayEqualJitter(), TestDelayRetryAfter(), TestBucketRollingWindowAndIdleCapacity(), waitForToken()

### Community 15 - "pagination.go"
Cohesion: 0.19
Nodes (10): listCursorToken, listRequest, canonicalUUID(), decodeListCursor(), encodeListCursor(), formatCursorTime(), listFilterDigest(), parseFilterTime() (+2 more)

### Community 16 - ".Send"
Cohesion: 0.15
Nodes (7): acceptanceID(), Result, readFinalResponse(), responseResult(), burstChannelTrace, burstSender, burstTrace

### Community 18 - "context.Context"
Cohesion: 0.18
Nodes (5): Dependencies, notificationRepository, notificationStoreStub, NotificationLogger(), Worker

### Community 19 - "createAtomically"
Cohesion: 0.80
Nodes (4): createAtomically(), finalizeReservation(), reserveOrReplay(), createOperation

### Community 20 - "time.Time"
Cohesion: 0.13
Nodes (11): notificationPageResponse, notificationResponse, Status, CanTransition(), TestTransitions(), ceilMicrosecond(), AcceptedBatch, AcceptedNotification (+3 more)

### Community 21 - "time.Time"
Cohesion: 0.20
Nodes (10): createRepository, Milestone 1 — Migrations, domain and repository, canonicalNotification, canonicalize(), hashCanonical(), HashCreate(), HashCreateBatch(), TestIdempotencyHashSeparatesOperationsAndBatchOrder() (+2 more)

### Community 25 - "migrate"
Cohesion: 0.29
Nodes (7): condition, db, command, depends_on, image, volumes, migrate

### Community 26 - "context.Context"
Cohesion: 0.29
Nodes (6): Channel, acquirePermit(), discardSession(), Postgres, lane, Permit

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
- **9 isolated node(s):** `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25`, `PostgreSQL 17`, `Milestone 4: Delivery Gate and Bonuses` (+4 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 126 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **7 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Insider One Notification System Implementation Plan` connect `Progress` to `time.Time`?**
  _High betweenness centrality (0.108) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Channel` (e.g. with `Milestone 1 — Migrations, domain and repository` and `TestValidationRejectsInvalidFields()`) actually correct?**
  _`Channel` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _9 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.07473684210526316 - nodes in this community are weakly interconnected._
- **Why does `Milestone 1 — Migrations, domain and repository` connect `time.Time` to `context.Context`, `Progress`, `time.Time`, `Notification`?**
  _High betweenness centrality (0.098) - this node is a cross-community bridge._
- **Are the 23 inferred relationships involving `NewHandler()` (e.g. with `TestContractCreate()` and `TestContractNotifications()`) actually correct?**
  _`NewHandler()` has 23 INFERRED edges - model-reasoned connections that need verification._
- **Should `Progress` be split into smaller, more focused modules?**
  _Cohesion score 0.05128205128205128 - nodes in this community are weakly interconnected._
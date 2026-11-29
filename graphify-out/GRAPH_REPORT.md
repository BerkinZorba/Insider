# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 70 files · ~37,595 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 7 file(s) not represented in the graph (top: (none) 6, .toml 1)

## Summary
- 626 nodes · 2110 edges · 53 communities (31 shown, 22 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 172 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `4070adcb`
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
- time.Time
- CreateInput
- Notification
- template.go
- github.com/BerkinZorba/Insider
- Channel
- migrate
- Worker
- db
- migrate
- provider-mock
- healthcheck
- Milestone 4: Delivery Gate and Bonuses
- createAtomically
- Delay
- notificationRepository
- log/slog.Logger
- ListFilter
- Status
- 002_templates.up.sql

## God Nodes (most connected - your core abstractions)
1. `Channel` - 41 edges
2. `NewHandler()` - 31 edges
3. `Notification` - 27 edges
4. `requestProblem` - 23 edges
5. `serve()` - 22 edges
6. `CreateInput` - 21 edges
7. `StartPostgres()` - 20 edges
8. `invalidRequest()` - 17 edges
9. `assertAPIError()` - 16 edges
10. `decodeNotification()` - 15 edges

## Surprising Connections (you probably didn't know these)
- `Milestone 1 — Migrations, domain and repository` --references--> `Notification`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Status`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Channel`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Priority`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `CreateInput`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go

## Import Cycles
- None detected.

## Communities (53 total, 22 thin omitted)

### Community 0 - "testing.T"
Cohesion: 0.11
Nodes (52): spaceReader, assertContractResponse(), loadContract(), TestContractCreate(), TestContractNotifications(), TestContractOperations(), assertAPIError(), assertReplay() (+44 more)

### Community 1 - "001_init.up.sql"
Cohesion: 0.26
Nodes (14): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+6 more)

### Community 2 - ".Send"
Cohesion: 0.18
Nodes (6): Result, Webhook, NewWebhook(), readFinalResponse(), responseResult(), burstSender

### Community 3 - "Progress"
Cohesion: 0.05
Nodes (35): graphify, Project Commands, Token & Workflow Rules, OpenAPI Contract, Architecture Specification, Dispatch and failures, Notification system architecture, Queue and lifecycle (+27 more)

### Community 4 - "services"
Cohesion: 0.22
Nodes (8): services, volumes, db-data, x-app, build, image, pull_policy, x-database-url

### Community 5 - "worker_test.go"
Cohesion: 0.11
Nodes (5): errorResponse, healthResponse, listCursorToken, Outcome, ValidationError

### Community 6 - "context.Context"
Cohesion: 0.23
Nodes (4): notificationStoreStub, WaitForClaim(), Postgres, ClaimStore

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "api"
Cohesion: 0.25
Nodes (8): build, command, environment, image, ports, pull_policy, DATABASE_URL, api

### Community 10 - "provider-mock/main.go"
Cohesion: 0.10
Nodes (39): createHandler, createPayload, listRequest, notificationHandler, operationsHandler, requestProblem, acceptNotification(), decodeBatch() (+31 more)

### Community 11 - "worker"
Cohesion: 0.25
Nodes (8): PROVIDER_URL, worker, build, command, environment, expose, image, pull_policy

### Community 12 - "StartPostgres"
Cohesion: 0.09
Nodes (38): BenchmarkBurstDispatch(), checkWindow(), runBurst(), TestBurstDispatch(), waitForBurst(), checkLease(), claimForTest(), closeOnExit() (+30 more)

### Community 14 - "compose_test.go"
Cohesion: 0.31
Nodes (12): notification, checkMetric(), checkWorkerMetrics(), docker(), request(), requestJSON(), requireJSON(), run() (+4 more)

### Community 15 - ".dispatch"
Cohesion: 0.23
Nodes (6): metricsSender, Attempt, AttemptResult, attemptDestination(), execFenced(), lockClaim()

### Community 16 - "time.Time"
Cohesion: 0.29
Nodes (6): ParseScheduledAt(), ScheduleForStorage(), ValidateSchedule(), scheduleForInsert(), burstChannelTrace, burstTrace

### Community 19 - "CreateInput"
Cohesion: 0.15
Nodes (17): createRepository, Milestone 1 — Migrations, domain and repository, canonicalNotification, Priority, canonicalize(), hashCanonical(), HashCreate(), HashCreateBatch() (+9 more)

### Community 20 - "Notification"
Cohesion: 0.22
Nodes (6): notificationStoreStub, Claim, Notification, BatchStatus, scanNotification(), BatchState

### Community 21 - "template.go"
Cohesion: 0.16
Nodes (18): templatePart, Channel, parseTemplate(), RenderTemplate(), TestTemplateRendering(), ValidateTemplate(), ValidTemplateVariable(), channelContentLimit() (+10 more)

### Community 23 - "Channel"
Cohesion: 0.22
Nodes (6): TestBucketRollingWindowAndIdleCapacity(), waitForToken(), discardSession(), Postgres, lane, Permit

### Community 25 - "migrate"
Cohesion: 0.29
Nodes (7): condition, db, command, depends_on, image, volumes, migrate

### Community 26 - "Worker"
Cohesion: 0.18
Nodes (5): DeliveryMetrics, NewDeliveryMetrics(), writePrometheus(), NewWorker(), Worker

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

### Community 40 - "createAtomically"
Cohesion: 0.26
Nodes (10): acquirePermit(), assertBlocked(), dbTime(), nextTime(), openLimiters(), TestPostgresPermits(), createAtomically(), finalizeReservation() (+2 more)

### Community 41 - "Delay"
Cohesion: 0.29
Nodes (5): fixedSource, Delay(), retryAfterDelay(), TestDelayEqualJitter(), TestDelayRetryAfter()

### Community 42 - "notificationRepository"
Cohesion: 0.22
Nodes (4): Dependencies, notificationRepository, templateHandler, templateRepository

### Community 43 - "log/slog.Logger"
Cohesion: 0.28
Nodes (7): main(), run(), main(), run(), NewLogger(), NotificationLogger(), NewPostgres()

### Community 49 - "ListFilter"
Cohesion: 0.52
Nodes (4): ceilMicrosecond(), ListCursor, ListFilter, NotificationPage

### Community 50 - "Status"
Cohesion: 0.33
Nodes (5): notificationPageResponse, notificationResponse, Status, CanTransition(), TestTransitions()

## Knowledge Gaps
- **9 isolated node(s):** `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25`, `PostgreSQL 17`, `OpenAPI Contract` (+4 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 145 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **22 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Milestone 1 — Migrations, domain and repository` connect `CreateInput` to `Status`, `Progress`, `Notification`, `template.go`?**
  _High betweenness centrality (0.102) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Channel` (e.g. with `Milestone 1 — Migrations, domain and repository` and `TestValidationRejectsInvalidFields()`) actually correct?**
  _`Channel` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _9 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.10819672131147541 - nodes in this community are weakly interconnected._
- **Why does `Insider One Notification System Implementation Plan` connect `Progress` to `CreateInput`?**
  _High betweenness centrality (0.101) - this node is a cross-community bridge._
- **Are the 26 inferred relationships involving `NewHandler()` (e.g. with `TestContractCreate()` and `TestContractNotifications()`) actually correct?**
  _`NewHandler()` has 26 INFERRED edges - model-reasoned connections that need verification._
- **Should `Progress` be split into smaller, more focused modules?**
  _Cohesion score 0.05 - nodes in this community are weakly interconnected._
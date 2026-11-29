# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 71 files · ~37,839 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 7 file(s) not represented in the graph (top: (none) 6, .toml 1)

## Summary
- 648 nodes · 2131 edges · 52 communities (28 shown, 24 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 172 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `08bd0f31`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- checkRowCounts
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
- testing.T
- compose_test.go
- .dispatch
- time.Time
- CreateInput
- notificationRepository
- Channel
- github.com/BerkinZorba/Insider
- with
- migrate
- Delay
- db
- migrate
- provider-mock
- healthcheck
- Milestone 4: Delivery Gate and Bonuses
- createAtomically
- ValidateCreate
- spaceReader
- ValidationError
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
- `Milestone 1 — Migrations, domain and repository` --references--> `Channel`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Status`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Priority`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `CreateInput`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go

## Import Cycles
- None detected.

## Communities (52 total, 24 thin omitted)

### Community 0 - "checkRowCounts"
Cohesion: 0.33
Nodes (11): checkBatchRollback(), checkBatchStatus(), checkConcurrentIdempotency(), checkCreateGetAndReplay(), checkItemIDs(), checkListFiltersAndSeek(), checkOrderedBatch(), checkRowCounts() (+3 more)

### Community 1 - "001_init.up.sql"
Cohesion: 0.26
Nodes (14): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+6 more)

### Community 2 - ".Send"
Cohesion: 0.13
Nodes (8): acceptanceID(), Result, Webhook, readFinalResponse(), responseResult(), burstChannelTrace, burstSender, burstTrace

### Community 3 - "Progress"
Cohesion: 0.05
Nodes (36): graphify, Project Commands, Token & Workflow Rules, OpenAPI Contract, Architecture Specification, Dispatch and failures, Notification system architecture, Queue and lifecycle (+28 more)

### Community 4 - "services"
Cohesion: 0.22
Nodes (8): services, volumes, db-data, x-app, build, image, pull_policy, x-database-url

### Community 5 - "worker_test.go"
Cohesion: 0.11
Nodes (4): errorResponse, healthResponse, listCursorToken, Outcome

### Community 6 - "context.Context"
Cohesion: 0.22
Nodes (5): notificationStoreStub, Claim, Notification, scanNotification(), Postgres

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "api"
Cohesion: 0.25
Nodes (8): build, command, environment, image, ports, pull_policy, DATABASE_URL, api

### Community 10 - "provider-mock/main.go"
Cohesion: 0.11
Nodes (39): createHandler, createPayload, listRequest, notificationHandler, operationsHandler, requestProblem, acceptNotification(), decodeBatch() (+31 more)

### Community 11 - "worker"
Cohesion: 0.25
Nodes (8): PROVIDER_URL, worker, build, command, environment, expose, image, pull_policy

### Community 12 - "testing.T"
Cohesion: 0.05
Nodes (93): Dependencies, main(), run(), main(), run(), assertContractResponse(), loadContract(), TestContractCreate() (+85 more)

### Community 14 - "compose_test.go"
Cohesion: 0.31
Nodes (12): notification, checkMetric(), checkWorkerMetrics(), docker(), request(), requestJSON(), requireJSON(), run() (+4 more)

### Community 15 - ".dispatch"
Cohesion: 0.15
Nodes (9): metricsSender, notificationStoreStub, Attempt, AttemptResult, NotificationLogger(), attemptDestination(), execFenced(), lockClaim() (+1 more)

### Community 16 - "time.Time"
Cohesion: 0.26
Nodes (8): ParseScheduledAt(), ScheduleForStorage(), ValidateSchedule(), ceilMicrosecond(), ListCursor, ListFilter, NotificationPage, scheduleForInsert()

### Community 19 - "CreateInput"
Cohesion: 0.16
Nodes (16): createRepository, Milestone 1 — Migrations, domain and repository, canonicalNotification, Priority, canonicalize(), hashCanonical(), HashCreate(), HashCreateBatch() (+8 more)

### Community 20 - "notificationRepository"
Cohesion: 0.29
Nodes (3): notificationRepository, templateHandler, templateRepository

### Community 21 - "Channel"
Cohesion: 0.18
Nodes (9): Channel, WaitForClaim(), discardSession(), Postgres, Template, ClaimStore, lane, Permit (+1 more)

### Community 23 - "with"
Cohesion: 0.10
Nodes (20): env, runs-on, steps, timeout-minutes, GOTOOLCHAIN, jobs, checks, name (+12 more)

### Community 25 - "migrate"
Cohesion: 0.29
Nodes (7): condition, db, command, depends_on, image, volumes, migrate

### Community 26 - "Delay"
Cohesion: 0.12
Nodes (9): fixedSource, Delay(), retryAfterDelay(), TestDelayEqualJitter(), TestDelayRetryAfter(), DeliveryMetrics, NewDeliveryMetrics(), TestBucketRollingWindowAndIdleCapacity() (+1 more)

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
Cohesion: 0.80
Nodes (4): createAtomically(), finalizeReservation(), reserveOrReplay(), createOperation

### Community 41 - "ValidateCreate"
Cohesion: 0.18
Nodes (16): templatePart, parseTemplate(), RenderTemplate(), TestTemplateRendering(), ValidateTemplate(), ValidTemplateVariable(), channelContentLimit(), contentTooLong() (+8 more)

### Community 50 - "Status"
Cohesion: 0.18
Nodes (7): notificationPageResponse, notificationResponse, Status, CanTransition(), TestTransitions(), BatchStatus, BatchState

## Knowledge Gaps
- **9 isolated node(s):** `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25`, `PostgreSQL 17`, `OpenAPI Contract` (+4 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 160 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **24 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Milestone 1 — Migrations, domain and repository` connect `CreateInput` to `Status`, `Progress`, `Channel`, `context.Context`?**
  _High betweenness centrality (0.098) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Channel` (e.g. with `Milestone 1 — Migrations, domain and repository` and `TestValidationRejectsInvalidFields()`) actually correct?**
  _`Channel` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _9 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `.Send` be split into smaller, more focused modules?**
  _Cohesion score 0.13450292397660818 - nodes in this community are weakly interconnected._
- **Why does `Insider One Notification System Implementation Plan` connect `Progress` to `CreateInput`?**
  _High betweenness centrality (0.096) - this node is a cross-community bridge._
- **Are the 26 inferred relationships involving `NewHandler()` (e.g. with `TestContractCreate()` and `TestContractNotifications()`) actually correct?**
  _`NewHandler()` has 26 INFERRED edges - model-reasoned connections that need verification._
- **Should `Progress` be split into smaller, more focused modules?**
  _Cohesion score 0.04878048780487805 - nodes in this community are weakly interconnected._
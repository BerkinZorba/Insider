# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 81 files · ~42,580 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 7 file(s) not represented in the graph (top: (none) 6, .toml 1)

## Summary
- 717 nodes · 2466 edges · 61 communities (33 shown, 28 thin omitted)
- Extraction: 91% EXTRACTED · 9% INFERRED · 0% AMBIGUOUS · INFERRED: 224 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `d227e129`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- worker_test.go
- 001_init.up.sql
- .Send
- Progress
- services
- worker_test.go
- Worker
- bootstrap_test.sh
- api
- provider-mock/main.go
- worker
- testing.T
- compose_test.go
- Notification
- time.Time
- CreateInput
- notificationRepository
- Channel
- github.com/BerkinZorba/Insider
- with
- migrate
- 001-implementation-plan.md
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
- Notification system architecture
- notificationStoreStub
- 002_templates.up.sql
- Insider One Notification System Implementation Plan
- Implementation Plan
- PostgreSQL schema

## God Nodes (most connected - your core abstractions)
1. `Channel` - 41 edges
2. `NewHandler()` - 38 edges
3. `Notification` - 29 edges
4. `serve()` - 25 edges
5. `requestProblem` - 24 edges
6. `CreateInput` - 21 edges
7. `invalidRequest()` - 20 edges
8. `StartPostgres()` - 20 edges
9. `Status` - 19 edges
10. `assertAPIError()` - 19 edges

## Surprising Connections (you probably didn't know these)
- `Milestone 1 — Migrations, domain and repository` --references--> `CreateInput`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Notification`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Channel`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Status`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Progress` --references--> `Implementation Plan`  [EXTRACTED]
  PROGRESS.md → docs/plans/001-implementation-plan.md

## Import Cycles
- None detected.

## Communities (61 total, 28 thin omitted)

### Community 0 - "worker_test.go"
Cohesion: 0.10
Nodes (42): run(), NewWebhook(), BenchmarkBurstDispatch(), checkWindow(), runBurst(), TestBurstDispatch(), waitForBurst(), NewWorker() (+34 more)

### Community 1 - "001_init.up.sql"
Cohesion: 0.16
Nodes (19): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+11 more)

### Community 2 - ".Send"
Cohesion: 0.12
Nodes (8): metricsSender, notificationStoreStub, acceptanceID(), Result, Webhook, readFinalResponse(), responseResult(), burstSender

### Community 3 - "Progress"
Cohesion: 0.20
Nodes (10): Current Focus, Final gate verification, Milestone 0 — Bootstrap, Milestone 1 — Migrations, domain and repository, Milestone 2 — Claim, pace, deliver and recover, Milestone 3 — HTTP and operations, Milestone 4 — Delivery gate and time-boxed bonuses, Progress (+2 more)

### Community 4 - "services"
Cohesion: 0.22
Nodes (8): services, volumes, db-data, x-app, build, image, pull_policy, x-database-url

### Community 5 - "worker_test.go"
Cohesion: 0.11
Nodes (4): errorResponse, healthResponse, listCursorToken, Outcome

### Community 6 - "Worker"
Cohesion: 0.05
Nodes (27): Dependencies, main(), run(), main(), fixedSource, TestLiveStatusSlowClientBoundsBuffer(), writeLiveStatuses(), Delay() (+19 more)

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "api"
Cohesion: 0.25
Nodes (8): build, command, environment, image, ports, pull_policy, DATABASE_URL, api

### Community 10 - "provider-mock/main.go"
Cohesion: 0.09
Nodes (39): createHandler, createPayload, dlqHandler, Handler, liveHandler, liveRepository, notificationHandler, operationsHandler (+31 more)

### Community 11 - "worker"
Cohesion: 0.25
Nodes (8): PROVIDER_URL, worker, build, command, environment, expose, image, pull_policy

### Community 12 - "testing.T"
Cohesion: 0.08
Nodes (66): assertContractResponse(), loadContract(), TestContractCreate(), TestContractNotifications(), TestContractOperations(), connectMilestonePostgres(), execMilestoneSQL(), TestContractDLQ() (+58 more)

### Community 14 - "compose_test.go"
Cohesion: 0.25
Nodes (12): notification, checkMetric(), checkWorkerMetrics(), docker(), request(), requestJSON(), requireJSON(), run() (+4 more)

### Community 15 - "Notification"
Cohesion: 0.17
Nodes (10): notificationPageResponse, notificationResponse, notificationStoreStub, Claim, publicNotification(), publicNotifications(), Notification, Priority (+2 more)

### Community 16 - "time.Time"
Cohesion: 0.19
Nodes (14): listRequest, decodePageCursor(), encodeListCursor(), encodePageCursor(), formatCursorTime(), listFilterDigest(), ParseScheduledAt(), ScheduleForStorage() (+6 more)

### Community 19 - "CreateInput"
Cohesion: 0.17
Nodes (14): createRepository, canonicalNotification, canonicalize(), hashCanonical(), HashCreate(), HashCreateBatch(), TestIdempotencyHashSeparatesOperationsAndBatchOrder(), TestIdempotencyHashUsesTypedInput() (+6 more)

### Community 20 - "notificationRepository"
Cohesion: 0.17
Nodes (5): notificationRepository, templateHandler, templateRepository, BatchStatus, BatchState

### Community 21 - "Channel"
Cohesion: 0.23
Nodes (7): Channel, WaitForClaim(), newID(), Template, burstChannelTrace, burstTrace, ClaimStore

### Community 23 - "with"
Cohesion: 0.10
Nodes (20): env, runs-on, steps, timeout-minutes, GOTOOLCHAIN, jobs, checks, name (+12 more)

### Community 25 - "migrate"
Cohesion: 0.29
Nodes (7): condition, db, command, depends_on, image, volumes, migrate

### Community 26 - "001-implementation-plan.md"
Cohesion: 0.25
Nodes (5): graphify, Project Commands, Token & Workflow Rules, Run & check, Testing strategy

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

### Community 47 - "Status"
Cohesion: 0.19
Nodes (6): Milestone 1 — Migrations, domain and repository, Status, CanTransition(), TestTransitions(), StatusStream, statusEvent

### Community 49 - "Notification system architecture"
Cohesion: 0.25
Nodes (7): Dispatch and failures, Notification system architecture, Queue and lifecycle, Runtime and telemetry, Scope and stack, Go 1.25, PostgreSQL 17

### Community 50 - "notificationStoreStub"
Cohesion: 0.36
Nodes (4): dlqRepository, AcceptedReplay, DeadLetterCursor, DeadLetterPage

### Community 58 - "Insider One Notification System Implementation Plan"
Cohesion: 0.33
Nodes (6): Global constraints and execution, Insider One Notification System Implementation Plan, Milestone 0 — Bootstrap, Milestone 2 — Claim, pace, deliver and recover, Milestone 3 — HTTP and operations, Milestone 4 — Required delivery gate and time-boxed bonuses

### Community 59 - "Implementation Plan"
Cohesion: 0.40
Nodes (5): OpenAPI Contract, Architecture Specification, Testing Strategy, Implementation Plan, Schema Specification

### Community 60 - "PostgreSQL schema"
Cohesion: 0.40
Nodes (4): `001_init.up.sql` and `001_init.down.sql`, Optional migration, PostgreSQL schema, State transitions and atomic writes

## Knowledge Gaps
- **9 isolated node(s):** `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25`, `PostgreSQL 17`, `OpenAPI Contract` (+4 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 168 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **28 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Milestone 1 — Migrations, domain and repository` connect `Status` to `Insider One Notification System Implementation Plan`, `CreateInput`, `Channel`, `Notification`?**
  _High betweenness centrality (0.091) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Channel` (e.g. with `Milestone 1 — Migrations, domain and repository` and `TestValidationRejectsInvalidFields()`) actually correct?**
  _`Channel` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _9 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `worker_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.10159651669085631 - nodes in this community are weakly interconnected._
- **Why does `Insider One Notification System Implementation Plan` connect `Insider One Notification System Implementation Plan` to `001-implementation-plan.md`, `Status`?**
  _High betweenness centrality (0.090) - this node is a cross-community bridge._
- **Are the 33 inferred relationships involving `NewHandler()` (e.g. with `TestContractCreate()` and `TestContractNotifications()`) actually correct?**
  _`NewHandler()` has 33 INFERRED edges - model-reasoned connections that need verification._
- **Should `.Send` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
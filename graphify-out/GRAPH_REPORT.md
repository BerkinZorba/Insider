# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 61 files · ~31,672 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 8 file(s) not represented in the graph (top: (none) 7, .toml 1)

## Summary
- 546 nodes · 1839 edges · 31 communities (26 shown, 5 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 144 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `d679a0dc`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- testing.T
- spaceReader
- context.Context
- Progress
- services
- worker_test.go
- Notification
- bootstrap_test.sh
- api
- create.go
- worker
- testing.T
- Delay
- time.Time
- .Send
- Worker
- repository/idempotency.go
- checkRowCounts
- CreateInput
- github.com/BerkinZorba/Insider
- ValidateCreate
- migrate
- Channel
- db
- migrate
- provider-mock
- healthcheck

## God Nodes (most connected - your core abstractions)
1. `Channel` - 32 edges
2. `NewHandler()` - 28 edges
3. `Notification` - 27 edges
4. `requestProblem` - 20 edges
5. `CreateInput` - 20 edges
6. `serve()` - 20 edges
7. `StartPostgres()` - 17 edges
8. `Claim` - 16 edges
9. `openQueueTest()` - 15 edges
10. `Postgres` - 14 edges

## Surprising Connections (you probably didn't know these)
- `Milestone 2 — Claim, pace, deliver and recover` --references--> `Claim`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `CreateInput`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Notification`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Channel`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Status`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Notification Lifecycle Flow** — internal_domain_notification, internal_queue_worker, internal_delivery_webhook [EXTRACTED 0.90]

## Communities (31 total, 5 thin omitted)

### Community 0 - "testing.T"
Cohesion: 0.09
Nodes (46): spaceReader, assertContractResponse(), loadContract(), TestContractCreate(), TestContractNotifications(), TestContractOperations(), assertAPIError(), assertReplay() (+38 more)

### Community 1 - "spaceReader"
Cohesion: 0.26
Nodes (14): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+6 more)

### Community 2 - "context.Context"
Cohesion: 0.18
Nodes (9): Attempt, Claim, checkLease(), WaitForClaim(), attemptDestination(), execFenced(), lockClaim(), Postgres (+1 more)

### Community 3 - "Progress"
Cohesion: 0.06
Nodes (29): graphify, Project Commands, Token & Workflow Rules, Dispatch and failures, Notification system architecture, Queue and lifecycle, Runtime and telemetry, Scope and stack (+21 more)

### Community 4 - "services"
Cohesion: 0.22
Nodes (8): services, volumes, db-data, x-app, build, image, pull_policy, x-database-url

### Community 5 - "worker_test.go"
Cohesion: 0.12
Nodes (3): healthResponse, Outcome, ValidationError

### Community 6 - "Notification"
Cohesion: 0.17
Nodes (5): notificationStoreStub, Notification, scanNotification(), sendFunc, BatchState

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "api"
Cohesion: 0.25
Nodes (8): build, command, environment, image, ports, pull_policy, DATABASE_URL, api

### Community 10 - "create.go"
Cohesion: 0.11
Nodes (31): createHandler, createPayload, createRepository, errorResponse, notificationHandler, notificationRepository, operationsHandler, requestProblem (+23 more)

### Community 11 - "worker"
Cohesion: 0.25
Nodes (8): PROVIDER_URL, worker, build, command, environment, expose, image, pull_policy

### Community 12 - "testing.T"
Cohesion: 0.09
Nodes (38): Dependencies, main(), run(), main(), run(), Webhook, NewWebhook(), NewLogger() (+30 more)

### Community 14 - "Delay"
Cohesion: 0.12
Nodes (9): fixedSource, Delay(), retryAfterDelay(), TestDelayEqualJitter(), TestDelayRetryAfter(), DeliveryMetrics, NewDeliveryMetrics(), TestBucketRollingWindowAndIdleCapacity() (+1 more)

### Community 15 - "time.Time"
Cohesion: 0.18
Nodes (11): listCursorToken, listRequest, canonicalUUID(), decodeListCursor(), encodeListCursor(), formatCursorTime(), listFilterDigest(), parseFilterTime() (+3 more)

### Community 16 - ".Send"
Cohesion: 0.21
Nodes (6): Result, readFinalResponse(), responseResult(), burstChannelTrace, burstSender, burstTrace

### Community 18 - "Worker"
Cohesion: 0.27
Nodes (5): metricsSender, AttemptResult, NotificationLogger(), Sender, Worker

### Community 19 - "repository/idempotency.go"
Cohesion: 0.23
Nodes (11): acquirePermit(), assertBlocked(), dbTime(), nextTime(), openLimiters(), TestPostgresPermits(), NewPostgres(), createAtomically() (+3 more)

### Community 20 - "checkRowCounts"
Cohesion: 0.33
Nodes (11): checkBatchRollback(), checkBatchStatus(), checkConcurrentIdempotency(), checkCreateGetAndReplay(), checkItemIDs(), checkListFiltersAndSeek(), checkOrderedBatch(), checkRowCounts() (+3 more)

### Community 21 - "CreateInput"
Cohesion: 0.23
Nodes (10): canonicalize(), hashCanonical(), HashCreate(), HashCreateBatch(), TestIdempotencyHashSeparatesOperationsAndBatchOrder(), TestIdempotencyHashUsesTypedInput(), CreateInput, AcceptedBatch (+2 more)

### Community 23 - "ValidateCreate"
Cohesion: 0.40
Nodes (6): assertInvalidCreate(), TestValidation(), TestValidationAcceptsRecipientBoundaries(), ValidateCreate(), validEmail(), validText()

### Community 25 - "migrate"
Cohesion: 0.29
Nodes (7): condition, db, command, depends_on, image, volumes, migrate

### Community 26 - "Channel"
Cohesion: 0.18
Nodes (11): notificationPageResponse, notificationResponse, Milestone 1 — Migrations, domain and repository, canonicalNotification, Channel, Status, TestValidationRejectsInvalidFields(), discardSession() (+3 more)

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
- **4 isolated node(s):** `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25`, `PostgreSQL 17`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 119 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Insider One Notification System Implementation Plan` connect `Progress` to `Channel`?**
  _High betweenness centrality (0.097) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Channel` (e.g. with `Milestone 1 — Migrations, domain and repository` and `TestValidationRejectsInvalidFields()`) actually correct?**
  _`Channel` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _4 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.09086538461538461 - nodes in this community are weakly interconnected._
- **Why does `Milestone 1 — Migrations, domain and repository` connect `Channel` to `Progress`, `CreateInput`, `Notification`?**
  _High betweenness centrality (0.088) - this node is a cross-community bridge._
- **Are the 23 inferred relationships involving `NewHandler()` (e.g. with `TestContractCreate()` and `TestContractNotifications()`) actually correct?**
  _`NewHandler()` has 23 INFERRED edges - model-reasoned connections that need verification._
- **Should `Progress` be split into smaller, more focused modules?**
  _Cohesion score 0.058823529411764705 - nodes in this community are weakly interconnected._
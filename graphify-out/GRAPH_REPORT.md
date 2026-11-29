# Graph Report - Insider  (2026-11-29)

## Corpus Check
- 55 files · ~26,958 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 8 file(s) not represented in the graph (top: (none) 7, .toml 1)

## Summary
- 454 nodes · 1420 edges · 24 communities (17 shown, 7 thin omitted)
- Extraction: 94% EXTRACTED · 6% INFERRED · 0% AMBIGUOUS · INFERRED: 84 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `ddd2957d`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- NewHandler
- spaceReader
- checkRowCounts
- Progress
- services
- worker_test.go
- spaceReader
- bootstrap_test.sh
- api
- create.go
- worker
- testing.T
- ValidationError
- CreateInput
- github.com/BerkinZorba/Insider
- migrate
- context.Context
- db
- migrate
- provider-mock
- healthcheck

## God Nodes (most connected - your core abstractions)
1. `Channel` - 23 edges
2. `Notification` - 19 edges
3. `CreateInput` - 19 edges
4. `Claim` - 16 edges
5. `StartPostgres()` - 16 edges
6. `openQueueTest()` - 15 edges
7. `requestProblem` - 14 edges
8. `runBurst()` - 14 edges
9. `startTestWorker()` - 13 edges
10. `decodeNotification()` - 12 edges

## Surprising Connections (you probably didn't know these)
- `Milestone 2 — Claim, pace, deliver and recover` --references--> `Claim`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Channel`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Notification`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Priority`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go
- `Milestone 1 — Migrations, domain and repository` --references--> `Status`  [INFERRED]
  docs/plans/001-implementation-plan.md → internal/domain/notification.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Notification Lifecycle Flow** — internal_domain_notification, internal_queue_worker, internal_delivery_webhook [EXTRACTED 0.90]

## Communities (24 total, 7 thin omitted)

### Community 0 - "NewHandler"
Cohesion: 0.18
Nodes (15): main(), run(), TestContractCreate(), assertAPIError(), assertReplay(), batchPayload(), createRequest(), migrateCreateDatabase() (+7 more)

### Community 1 - "spaceReader"
Cohesion: 0.26
Nodes (14): channel_rate_limits, delivery_attempts, delivery_attempts_open_idx, idempotency_keys, notification_batches, notifications, notifications_claim_idx, notifications_depth_idx (+6 more)

### Community 2 - "checkRowCounts"
Cohesion: 0.33
Nodes (11): checkBatchRollback(), checkBatchStatus(), checkConcurrentIdempotency(), checkCreateGetAndReplay(), checkItemIDs(), checkListFiltersAndSeek(), checkOrderedBatch(), checkRowCounts() (+3 more)

### Community 3 - "Progress"
Cohesion: 0.06
Nodes (29): graphify, Project Commands, Token & Workflow Rules, Dispatch and failures, Notification system architecture, Queue and lifecycle, Runtime and telemetry, Scope and stack (+21 more)

### Community 4 - "services"
Cohesion: 0.22
Nodes (8): services, volumes, db-data, x-app, build, image, pull_policy, x-database-url

### Community 7 - "bootstrap_test.sh"
Cohesion: 0.67
Nodes (3): fail(), GOWORK, bootstrap_test.sh script

### Community 8 - "api"
Cohesion: 0.25
Nodes (8): build, command, environment, image, ports, pull_policy, DATABASE_URL, api

### Community 10 - "create.go"
Cohesion: 0.15
Nodes (18): createHandler, createPayload, errorResponse, requestProblem, acceptNotification(), decodeBatch(), decodeNotification(), decodeObject() (+10 more)

### Community 11 - "worker"
Cohesion: 0.25
Nodes (8): PROVIDER_URL, worker, build, command, environment, expose, image, pull_policy

### Community 12 - "testing.T"
Cohesion: 0.08
Nodes (49): Webhook, NewWebhook(), openWebhook(), TestWebhookHTTPS(), TestWebhookResponseDecisions(), TestWebhookTransportFailures(), TestWebhookWriteHandoffAndAcceptance(), BenchmarkBurstDispatch() (+41 more)

### Community 21 - "CreateInput"
Cohesion: 0.09
Nodes (30): createRepository, createStoreStub, Dependencies, Milestone 1 — Migrations, domain and repository, canonicalNotification, Priority, canonicalize(), hashCanonical() (+22 more)

### Community 25 - "migrate"
Cohesion: 0.29
Nodes (7): condition, db, command, depends_on, image, volumes, migrate

### Community 26 - "context.Context"
Cohesion: 0.05
Nodes (43): main(), run(), fixedSource, AttemptOutcome, Delay(), retryAfterDelay(), TestDelayEqualJitter(), TestDelayRetryAfter() (+35 more)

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 107 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **7 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Insider One Notification System Implementation Plan` connect `Progress` to `CreateInput`?**
  _High betweenness centrality (0.111) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Channel` (e.g. with `Milestone 1 — Migrations, domain and repository` and `TestValidationRejectsInvalidFields()`) actually correct?**
  _`Channel` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/BerkinZorba/Insider`, `GOWORK`, `Go 1.25` to the rest of the system?**
  _4 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Progress` be split into smaller, more focused modules?**
  _Cohesion score 0.058823529411764705 - nodes in this community are weakly interconnected._
- **Why does `Milestone 1 — Migrations, domain and repository` connect `CreateInput` to `context.Context`, `Progress`?**
  _High betweenness centrality (0.099) - this node is a cross-community bridge._
- **Should `worker_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.13670886075949368 - nodes in this community are weakly interconnected._
- **Why does `Channel` connect `context.Context` to `create.go`, `worker_test.go`, `testing.T`, `CreateInput`?**
  _High betweenness centrality (0.057) - this node is a cross-community bridge._
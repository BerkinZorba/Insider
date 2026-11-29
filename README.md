# Insider One Notification Service

Insider accepts SMS, email, and push notifications over HTTP and delivers them asynchronously through a configurable webhook. The default Docker Compose stack uses a local mock provider.

## Run locally

From the repository root, start Docker and run:

```bash
PROVIDER_URL= docker compose up -d --build
curl --fail --retry 10 --retry-connrefused http://127.0.0.1:8080/health
```

The API listens on `127.0.0.1:8080`. Compose waits for PostgreSQL to be healthy, runs the one-shot `migrate` service, then starts the API and worker. The mock returns HTTP 202 with a provider message ID. Stop the stack with `docker compose down`. PostgreSQL data stays in the `db-data` named volume.

## Try the API

Run this block in Bash with `curl` and `jq` installed. It submits an SMS, replays the same idempotency key, and checks the delivery receipt. It then submits an email and push batch, reads its counts, and lists its members.

```bash
API=http://127.0.0.1:8080
RUN_ID="$(date +%s)-$$-$RANDOM"
api() { curl --fail --silent --show-error --max-time 5 "$@"; }

api "$API/health" | jq -e 'select(.status == "ok")'

send_sms() {
  api -H 'Content-Type: application/json' \
    -H "Idempotency-Key: demo-sms-$RUN_ID" \
    -H "X-Correlation-ID: demo-$RUN_ID" \
    --data '{"recipient":"+12025550123","channel":"sms","content":"Hello from Insider","priority":"high"}' \
    "$API/notifications"
}
ID=$(send_sms | jq -er 'select(.status == "pending") | .id')
REPLAY_ID=$(send_sms | jq -er '.id')
test "$ID" = "$REPLAY_ID"

for ((i=0; i<40; i++)); do
  RECEIPT=$(api "$API/notifications/$ID")
  if [[ $(jq -r '.status' <<< "$RECEIPT") == delivered ]]; then break; fi
  sleep 0.25
done
jq -e 'select(.status == "delivered" and .attempt_count == 1 and (.provider_message_id | length > 0))' <<< "$RECEIPT"

BATCH_ID=$(api -H 'Content-Type: application/json' \
  --data '{"notifications":[
    {"recipient":"reader@example.com","channel":"email","content":"Hello by email","priority":"normal"},
    {"recipient":"example-device-token","channel":"push","content":"Hello by push","priority":"low"}
  ]}' "$API/notifications/batches" | jq -er 'select(.notification_ids | length == 2) | .batch_id')

for ((i=0; i<40; i++)); do
  BATCH=$(api "$API/notifications/batches/$BATCH_ID")
  if [[ $(jq -r '.status' <<< "$BATCH") == completed ]]; then break; fi
  sleep 0.25
done
jq -e 'select(.status == "completed" and .total == 2 and .counts.delivered == 2)' <<< "$BATCH"
api "$API/notifications?batch_id=$BATCH_ID&status=delivered&limit=10" | jq -e 'select(.items | length == 2)'

# A delivered notification cannot be cancelled. Expect 409.
CANCEL_STATUS=$(curl --silent --show-error --max-time 5 --output /dev/null --write-out '%{http_code}' \
  -X POST "$API/notifications/$ID/cancel")
test "$CANCEL_STATUS" = 409

api "$API/metrics" | awk '/^notifications_queue_depth_up 1$/ { print; found=1 } END { exit !found }'
```

| Method and path | Result |
| --- | --- |
| `POST /notifications` | Accept one notification and return `202` with its ID. |
| `POST /notifications/batches` | Accept 1–1,000 notifications atomically and return `202` with batch and item IDs. |
| `POST /templates` | Store a named template and return `201` with its ID. A duplicate name returns `409`. |
| `GET /notifications/{id}` | Read current status, attempt count, and receipt or failure reason. |
| `GET /notifications/batches/{batch_id}` | Read the batch total and counts by status. |
| `GET /notifications` | List newest first. Filter by `status`, `channel`, `batch_id`, `created_from`, and `created_before`. Use `next_cursor` with the same filters for the next page. |
| `POST /notifications/{id}/cancel` | Cancel work awaiting a claim. Repeat cancellation returns `200`. A claimed, delivered, or failed item returns `409`. |
| `GET /dlq` | List failed notifications newest dead-letter first, with cursor pagination. |
| `POST /dlq/{id}/replay` | Accept a linked replacement with a fresh attempt budget. Requires `Idempotency-Key`. |
| `GET /notifications/{id}/status/ws` | Open a WebSocket with the current status and committed status changes. |
| `GET /health` | Return `200` when PostgreSQL is reachable and migrations are ready, or `503` otherwise. |
| `GET /metrics` | Read Prometheus metrics. The API exposes queue depth. The worker exposes delivery attempts and latency at `http://worker:9091/metrics` inside Compose. |

Both create endpoints accept `Idempotency-Key`. The same key and payload replay the original acceptance within that endpoint. Changing the payload under the same key returns `409`. See the [OpenAPI contract](api/openapi.yaml) for request validation, error codes, and pagination limits.

## Schedule delivery

Set `scheduled_at` to a future RFC3339 timestamp on a single notification or any batch item. The API accepts it as `scheduled`, includes the effective timestamp in status reads, and makes the notification eligible at or after that time. PostgreSQL stores microseconds, so finer fractions round up. Use the cancel endpoint while the item is awaiting a claim. A replay with the same idempotency key and equivalent instant returns the original acceptance even after the schedule has passed.

```bash
read -r -p 'Future RFC3339 timestamp: ' SCHEDULED_AT
jq -n --arg at "$SCHEDULED_AT" \
  '{recipient:"+12025550123",channel:"sms",content:"Scheduled message",priority:"normal",scheduled_at:$at}' |
  curl --fail --silent --show-error -H 'Content-Type: application/json' --data-binary @- \
    http://127.0.0.1:8080/notifications
```

## Reuse notification templates

Store a template with a unique `name`, its `channel`, and a text `body`. Placeholders use `{{name}}` with case-sensitive ASCII letters, digits, and underscores. The first character must be a letter or underscore. Send `template_id` and any required string `variables` in place of `content` on a notification or batch item. The notification channel must match the template channel.

```bash
API=http://127.0.0.1:8080
TEMPLATE_ID=$(jq -n --arg name "welcome-$(date +%s)-$$-$RANDOM" \
  '{name:$name,channel:"sms",body:"Hello {{name}}!"}' |
  curl --fail --silent --show-error -H 'Content-Type: application/json' --data-binary @- \
    "$API/templates" | jq -er '.id')
jq -n --arg id "$TEMPLATE_ID" \
  '{recipient:"+12025550123",channel:"sms",priority:"normal",template_id:$id,variables:{name:"Ada"}}' |
  curl --fail --silent --show-error -H 'Content-Type: application/json' --data-binary @- \
    "$API/notifications"
```

The API substitutes each placeholder once, validates the result against the channel’s content rules, and stores the rendered text with the job. Variable values are inserted literally. Worker restarts and retries use the stored text. Idempotent replays return the original acceptance without rendering again.

## Inspect and replay dead letters

Use `limit` from 1 to 100 (default 50). Pass the returned `next_cursor` as `cursor` to continue. A replay creates an immediately eligible standalone notification using the source recipient, channel, priority, and rendered content. The source remains in the DLQ with its original attempts. The replacement starts at attempt count zero and reports its source as `replay_of`.

```bash
API=http://127.0.0.1:8080
curl --fail --silent --show-error "$API/dlq?limit=10" | jq .
read -r -p 'Failed notification ID: ' FAILED_ID
read -r -p 'Idempotency key for this replay: ' REPLAY_KEY
curl --fail --silent --show-error --include -X POST \
  -H "Idempotency-Key: $REPLAY_KEY" "$API/dlq/$FAILED_ID/replay"
```

Keep the same key when retrying a replay request. It returns the original `202`, replacement ID, and `Location` even after the replacement changes status. Reusing the key for a different source returns `409`. Replay has its own key scope. A different key can create another replacement for the same source. A nonfailed source or evidence of possible prior delivery, including `delivery_unknown`, also returns `409`.

## Watch a notification

Connect with a WebSocket client such as `websocat`, using the notification ID returned by creation or replay.

```bash
websocat "ws://127.0.0.1:8080/notifications/$ID/status/ws"
```

The first JSON text frame contains the current state, for example `{"id":"47ca4493-e3f9-4df3-bd71-d07e600c58c5","status":"pending"}`. Subsequent frames carry the ID and committed state. Reconnect to get a fresh snapshot after a disconnect. The API caps concurrent streams at 64 per process and disconnects clients that fall behind. During graceful shutdown, active streams receive a WebSocket going-away close frame.

## Architecture

The API stores notification state, queue entries, and idempotency results in one PostgreSQL transaction. The worker claims eligible jobs by priority and then availability, using row locks and expiring leases. It records fenced attempts and shares a PostgreSQL-backed rate limiter that allows up to 100 attempts per second per channel across workers and restarts.

A conforming webhook `202` marks the notification `delivered`, meaning the provider accepted the request. Retryable failures use backoff for up to five total attempts. Permanent, exhausted, and ambiguous outcomes go to the dead-letter state with a reason. API responses and structured logs carry correlation IDs. See the [architecture](docs/architecture.md) and [schema](docs/schema.md) for the lifecycle and persistence details.

## Environment variables

| Variable | Purpose |
| --- | --- |
| `DATABASE_URL` | Required by the API and worker when run directly. Compose supplies a PostgreSQL URL on the internal network. |
| `PROVIDER_URL` | Required by the standalone worker. In Compose, an empty or unset value selects `http://provider-mock:8081/`. |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Optional HTTP(S) base URL for an OTLP/HTTP collector. Compose passes it to the API, worker, and mock provider. |
| `TEST_DATABASE_URL` | Optional PostgreSQL admin URL for integration tests. Use a test server where the user can create disposable databases. With no override, the fixtures start PostgreSQL in Docker. |
| `RUN_COMPOSE_SMOKE` | Set to `1` to enable the smoke test against the running mock stack. |

## Export traces

Tracing export is disabled by default. To enable it, set `OTEL_EXPORTER_OTLP_ENDPOINT` to a collector reachable from the application. Insider sends OTLP/HTTP protobuf spans to `/v1/traces` under that base URL. With Docker Desktop and a collector listening on the host, run:

```bash
OTEL_EXPORTER_OTLP_ENDPOINT=http://host.docker.internal:4318 docker compose up -d --build
```

Look for the `insider-api`, `insider-worker`, and `insider-provider-mock` services. The API reads valid W3C `traceparent` headers. PostgreSQL stores the enqueue span context with each new notification, and the worker continues that trace across retries and injects `traceparent` into the webhook POST. Services receiving that POST can continue the trace. Spans carry route templates, notification IDs, and delivery outcomes. Payloads, recipients, idempotency keys, raw URLs, and baggage stay outside the application spans.

## Test and lint

Use Go 1.25 or newer, Docker with Compose v2, and a compatible `golangci-lint` release. Run from the repository root.

```bash
go test -race ./...
go vet ./...
golangci-lint run ./...
```

The [Go CI workflow](.github/workflows/ci.yml) runs these checks on Docker-capable Ubuntu runners with Go `1.25.14` and golangci-lint `v2.15.0`.

Run the Compose smoke against a local mock stack. It stops and starts the worker to check queued work and cancellation, scrapes both metrics endpoints, and executes the Bash block under **Try the API**.

```bash
PROVIDER_URL= docker compose up -d --build
RUN_COMPOSE_SMOKE=1 go test -race ./internal/e2e/... -run TestComposeSmoke -count=1
docker compose down
```

See the [testing strategy](docs/testing-strategy.md) for the burst test and benchmark commands.

## Try a webhook.site provider

Create a URL on webhook.site and use **Edit** to set the response status to `202`, the content type to `application/json`, and the body to the JSON below. The worker expects a nonempty `messageId`, `status` set to `accepted`, and an RFC3339 `timestamp`. [Webhook.site response settings](https://docs.webhook.site/api/tokens.html)

```json
{"messageId":"webhook-demo-001","status":"accepted","timestamp":"2026-01-01T00:00:00Z"}
```

Stop the mock stack to free port 8080. Start a separate Compose project and use synthetic notifications for the external capture.

```bash
read -r -p 'Webhook.site URL: ' WEBHOOK_DEMO_URL
PROVIDER_URL="$WEBHOOK_DEMO_URL" docker compose -p insider-webhook-demo up -d --build
API=http://127.0.0.1:8080
curl --fail --retry 10 --retry-connrefused "$API/health"
ID=$(curl --fail --silent --show-error -H 'Content-Type: application/json' \
  --data '{"recipient":"+12025550123","channel":"sms","content":"Webhook demo","priority":"normal"}' \
  "$API/notifications" | jq -er '.id')
curl --fail --silent --show-error "$API/notifications/$ID" | jq .
```

Repeat the status lookup until it reports `delivered` with the configured `provider_message_id`. In webhook.site, check the captured POST for `{"to":"+12025550123","channel":"sms","content":"Webhook demo"}`. Stop this project with `docker compose -p insider-webhook-demo down`.

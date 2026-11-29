package e2e

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	composeRoot = "../.."
	apiURL      = "http://127.0.0.1:8080"
)

type notification struct {
	ID                string `json:"id"`
	Status            string `json:"status"`
	AttemptCount      int    `json:"attempt_count"`
	ProviderMessageID string `json:"provider_message_id"`
}

func TestComposeSmoke(t *testing.T) {
	if os.Getenv("RUN_COMPOSE_SMOKE") != "1" {
		t.Skip("start the default Compose stack and set RUN_COMPOSE_SMOKE=1 to run the smoke test")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	apiAddress := strings.TrimSpace(docker(t, ctx, "compose", "port", "api", "8080"))
	if "http://"+apiAddress != apiURL {
		t.Fatalf("expected the smoke project's API at %s, published address is %q", apiURL, apiAddress)
	}
	const inspectProvider = `{{range .Config.Env}}{{if eq . "PROVIDER_URL=http://provider-mock:8081/"}}mock{{end}}{{end}}`
	workerID := strings.TrimSpace(docker(t, ctx, "compose", "ps", "--status", "running", "-q", "worker"))
	if workerID == "" || strings.TrimSpace(docker(t, ctx, "inspect", "--format", inspectProvider, workerID)) != "mock" {
		t.Fatal("start the Compose worker with the default mock provider before running smoke")
	}
	migrateID := strings.TrimSpace(docker(t, ctx, "compose", "ps", "--all", "-q", "migrate"))
	if migrateID == "" || strings.TrimSpace(docker(t, ctx, "inspect", "--format", "{{.State.Status}}:{{.State.ExitCode}}", migrateID)) != "exited:0" {
		t.Fatal("the Compose migration service did not complete successfully")
	}

	waitFor(t, ctx, "API readiness", func(ctx context.Context) error {
		health, err := requestJSON[struct {
			Status string `json:"status"`
		}](ctx, http.MethodGet, "/health", "", http.StatusOK)
		if err != nil {
			return err
		}
		if health.Status != "ok" {
			return fmt.Errorf("health status = %q", health.Status)
		}
		return nil
	})
	const sms = `{"recipient":"+12025550123","channel":"sms","content":"Compose smoke","priority":"normal"}`
	accepted := requireJSON[notification](t, ctx, http.MethodPost, "/notifications", sms, http.StatusAccepted)
	if accepted.ID == "" || accepted.Status != "pending" {
		t.Fatalf("unexpected notification acceptance: %+v", accepted)
	}
	target := "/notifications/" + accepted.ID
	beforeRestart := waitForDelivery(t, ctx, target, accepted.ID)

	// Stopping the worker gives the API a deterministic pre-claim window.
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if _, err := run(ctx, "docker", "compose", "start", "worker"); err != nil {
			t.Errorf("restore Compose worker: %v", err)
		}
	})
	docker(t, ctx, "compose", "stop", "worker")
	batch := requireJSON[struct {
		ID    string   `json:"batch_id"`
		Items []string `json:"notification_ids"`
	}](t, ctx, http.MethodPost, "/notifications/batches", `{"notifications":[`+sms+`,`+sms+`]}`, http.StatusAccepted)
	if batch.ID == "" || len(batch.Items) != 2 || batch.Items[0] == "" || batch.Items[1] == "" || batch.Items[0] == batch.Items[1] {
		t.Fatalf("unexpected batch acceptance: %+v", batch)
	}
	batchPath := "/notifications/batches/" + batch.ID
	type batchStatus struct {
		ID     string         `json:"batch_id"`
		Status string         `json:"status"`
		Total  int            `json:"total"`
		Counts map[string]int `json:"counts"`
	}
	pending := requireJSON[batchStatus](t, ctx, http.MethodGet, batchPath, "", http.StatusOK)
	if pending.ID != batch.ID || pending.Total != 2 || pending.Status != "in_progress" || pending.Counts["pending"] != 2 {
		t.Fatalf("batch while worker is stopped: %+v", pending)
	}
	cancelledPath := "/notifications/" + batch.Items[0]
	cancelled := requireJSON[notification](t, ctx, http.MethodPost, cancelledPath+"/cancel", "", http.StatusOK)
	if cancelled.ID != batch.Items[0] || cancelled.Status != "cancelled" || cancelled.AttemptCount != 0 {
		t.Fatalf("cancelled notification: %+v", cancelled)
	}
	apiMetrics, err := request(ctx, http.MethodGet, "/metrics", "", http.StatusOK)
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range []string{"notifications_queue_depth_up", `notifications_queue_depth{channel="sms"}`} {
		if err := checkMetric(string(apiMetrics), sample); err != nil {
			t.Fatal(err)
		}
	}

	docker(t, ctx, "compose", "start", "worker")
	waitForDelivery(t, ctx, "/notifications/"+batch.Items[1], batch.Items[1])
	afterRestart := requireJSON[notification](t, ctx, http.MethodGet, target, "", http.StatusOK)
	if afterRestart != beforeRestart {
		t.Fatalf("delivered notification changed after worker restart: before=%+v after=%+v", beforeRestart, afterRestart)
	}
	completed := requireJSON[batchStatus](t, ctx, http.MethodGet, batchPath, "", http.StatusOK)
	if completed.ID != batch.ID || completed.Total != 2 || completed.Status != "completed" || completed.Counts["delivered"] != 1 || completed.Counts["cancelled"] != 1 {
		t.Fatalf("batch after worker restart: %+v", completed)
	}
	// The worker records metrics after committing the delivery result.
	waitFor(t, ctx, "worker delivery metrics", checkWorkerMetrics)

	t.Run("README API examples", verifyExamples)
}

func verifyExamples(t *testing.T) {
	readme, err := os.ReadFile(composeRoot + "/README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(readme), "## Try the API\n")
	section, _, _ = strings.Cut(section, "\n## ")
	_, block, opened := strings.Cut(section, "```bash\n")
	examples, _, closed := strings.Cut(block, "\n```")
	if !found || !opened || !closed || strings.TrimSpace(examples) == "" {
		t.Fatal("README must include a runnable Bash block under Try the API")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	if _, err := run(ctx, "bash", "-euo", "pipefail", "-c", examples); err != nil {
		t.Fatalf("README API examples: %v", err)
	}
}

func waitForDelivery(t *testing.T, ctx context.Context, path, id string) notification {
	t.Helper()
	var delivered notification
	waitFor(t, ctx, "delivery of "+id, func(ctx context.Context) error {
		current, err := requestJSON[notification](ctx, http.MethodGet, path, "", http.StatusOK)
		if err != nil {
			return err
		}
		if current.ID != id || current.Status != "delivered" || current.AttemptCount != 1 || current.ProviderMessageID == "" {
			return fmt.Errorf("expected one accepted attempt with a provider message ID: %+v", current)
		}
		delivered = current
		return nil
	})
	return delivered
}

func waitFor(t *testing.T, ctx context.Context, description string, check func(context.Context) error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		err := check(ctx)
		if err == nil {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("waiting for %s: %v", description, err)
		case <-ticker.C:
		}
	}
}

func requireJSON[T any](t *testing.T, ctx context.Context, method, path, body string, status int) T {
	t.Helper()
	result, err := requestJSON[T](ctx, method, path, body, status)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func requestJSON[T any](ctx context.Context, method, path, body string, status int) (T, error) {
	var result T
	data, err := request(ctx, method, path, body, status)
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return result, fmt.Errorf("decode %s %s: %w", method, path, err)
	}
	return result, nil
}

func request(ctx context.Context, method, path, body string, status int) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, apiURL+path, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != status {
		return nil, fmt.Errorf("%s %s returned %d, want %d: %s", method, path, response.StatusCode, status, data)
	}
	return data, nil
}

func checkWorkerMetrics(ctx context.Context) error {
	// The worker metrics port is available only on the Compose network.
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	raw, err := run(ctx, "docker", "compose", "exec", "-T", "db", "bash", "-ec",
		`exec 3<>/dev/tcp/worker/9091; printf 'GET /metrics HTTP/1.0\r\nHost: worker\r\n\r\n' >&3; cat <&3`)
	if err != nil {
		return err
	}
	response, err := http.ReadResponse(bufio.NewReader(strings.NewReader(raw)), nil)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("worker metrics returned %s", response.Status)
	}
	metrics, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	for _, sample := range []string{
		`notifications_delivery_attempts_total{channel="sms",outcome="accepted"}`,
		`notifications_delivery_duration_seconds_count{channel="sms"}`,
	} {
		if err := checkMetric(string(metrics), sample); err != nil {
			return err
		}
	}
	return nil
}

func checkMetric(scrape, sample string) error {
	for line := range strings.SplitSeq(scrape, "\n") {
		if raw, ok := strings.CutPrefix(line, sample+" "); ok {
			if value, err := strconv.ParseFloat(raw, 64); err == nil && value >= 1 {
				return nil
			}
			return fmt.Errorf("%s = %q, want at least 1", sample, raw)
		}
	}
	return fmt.Errorf("missing %s in scrape", sample)
}

func docker(t *testing.T, ctx context.Context, args ...string) string {
	t.Helper()
	out, err := run(ctx, "docker", args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func run(ctx context.Context, name string, args ...string) (string, error) {
	command := exec.CommandContext(ctx, name, args...)
	command.Dir = composeRoot
	var stderr bytes.Buffer
	command.Stderr = &stderr
	out, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w\n%s%s", name, args[0], err, out, &stderr)
	}
	return string(out), nil
}

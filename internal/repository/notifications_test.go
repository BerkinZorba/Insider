package repository

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/testsupport"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestCreateAndReadNotifications(t *testing.T) {
	server := testsupport.StartPostgres(t)
	for _, test := range []struct {
		name string
		run  func(*testing.T, *Postgres)
	}{
		{"CreateGetAndReplay", checkCreateGetAndReplay},
		{"IdempotencyConcurrentAndScoped", checkConcurrentIdempotency},
		{"BatchOrderedThousand", checkOrderedBatch},
		{"BatchRollback", checkBatchRollback},
		{"BatchStatus", checkBatchStatus},
		{"ListFiltersAndSeek", checkListFiltersAndSeek},
	} {
		t.Run(test.name, func(t *testing.T) {
			dsn := server.NewDatabase(t)
			if err := migrationRunner(t, dsn).Up(); err != nil {
				t.Fatal(err)
			}
			repo, err := Open(t.Context(), dsn)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(repo.Close)
			test.run(t, repo)
		})
	}
}

func notificationInput(content string) domain.CreateInput {
	return domain.CreateInput{Recipient: "+905551234567", Channel: domain.ChannelSMS, Content: content, Priority: domain.PriorityNormal}
}

func checkCreateGetAndReplay(t *testing.T, repo *Postgres) {
	ctx := t.Context()
	input := notificationInput("original")
	first, err := repo.Create(ctx, input, "single-key", "original-trace")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == "" || first.Status != domain.StatusPending || first.CreatedAt.IsZero() ||
		first.CreatedAt.Location() != time.UTC {
		t.Fatalf("unexpected acceptance: %+v", first)
	}
	n, err := repo.Get(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n.ID != first.ID || n.Status != first.Status || !n.CreatedAt.Equal(first.CreatedAt) ||
		n.Recipient != input.Recipient || n.Channel != input.Channel || n.Content != input.Content ||
		n.Priority != input.Priority || n.CorrelationID != "original-trace" ||
		n.BatchID != nil || n.BatchPosition != nil || n.AttemptCount != 0 ||
		!n.AvailableAt.Equal(n.CreatedAt) || !n.UpdatedAt.Equal(n.CreatedAt) ||
		n.CreatedAt.Location() != time.UTC || n.AvailableAt.Location() != time.UTC || n.UpdatedAt.Location() != time.UTC {
		t.Fatalf("unexpected persisted notification: %+v", n)
	}
	if _, err := repo.Get(ctx, fixtureID(404)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get of unknown ID = %v, want ErrNotFound", err)
	}

	if _, err := repo.pool.Exec(ctx, "UPDATE notifications SET status = 'cancelled' WHERE id = $1", first.ID); err != nil {
		t.Fatal(err)
	}
	replay, err := repo.Create(ctx, input, "single-key", "replay-trace")
	if err != nil || !reflect.DeepEqual(replay, first) {
		t.Fatalf("replay = %+v, %v, want original acceptance %+v", replay, err, first)
	}
	n, err = repo.Get(ctx, first.ID)
	if err != nil || n.Status != domain.StatusCancelled || n.CorrelationID != "original-trace" {
		t.Fatalf("Get after replay = %+v, %v", n, err)
	}
	input.Content = "changed"
	if _, err := repo.Create(ctx, input, "single-key", "conflict-trace"); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("changed request error = %v, want ErrIdempotencyConflict", err)
	}
	for range 2 {
		if _, err := repo.Create(ctx, input, "", "unkeyed"); err != nil {
			t.Fatal(err)
		}
	}
	scheduled := first.CreatedAt.Add(time.Hour)
	input.ScheduledAt = &scheduled
	if _, err := repo.Create(ctx, input, "", "unsupported"); !errors.Is(err, ErrSchedulingUnsupported) {
		t.Fatalf("scheduled input error = %v, want ErrSchedulingUnsupported", err)
	}
	checkRowCounts(t, repo, 3, 0, 1)
}

func checkConcurrentIdempotency(t *testing.T, repo *Postgres) {
	ctx := t.Context()
	first, second := notificationInput("first"), notificationInput("second")
	const key = "same-key"
	single := concurrentCreates(t, func() (AcceptedNotification, error) {
		return repo.Create(ctx, first, key, "single-trace")
	})
	batch := concurrentCreates(t, func() (AcceptedBatch, error) {
		return repo.CreateBatch(ctx, []domain.CreateInput{first, second}, key, "batch-trace")
	})
	if single.ID == "" || batch.BatchID == "" || len(batch.NotificationIDs) != 2 {
		t.Fatalf("unexpected accepts: single=%+v, batch=%+v", single, batch)
	}
	if _, err := repo.CreateBatch(ctx, []domain.CreateInput{second, first}, key, "reordered"); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("reordered batch error = %v, want ErrIdempotencyConflict", err)
	}
	checkRowCounts(t, repo, 3, 1, 2)

	const savedReferences = `
		SELECT count(*) FROM idempotency_keys WHERE key = $1 AND (
			(operation = 'single' AND notification_id = $2 AND response_body->>'id' = notification_id::text
			 AND response_body->>'status' = 'pending' AND response_body ? 'created_at')
			OR (operation = 'batch' AND batch_id = $3 AND response_body->>'batch_id' = batch_id::text
			 AND jsonb_array_length(response_body->'notification_ids') = 2 AND response_body ? 'created_at')
		)`
	var count int
	if err := repo.pool.QueryRow(ctx, savedReferences, key, single.ID, batch.BatchID).Scan(&count); err != nil || count != 2 {
		t.Fatalf("finalized snapshots = %d, err = %v", count, err)
	}
}

func concurrentCreates[T any](t *testing.T, create func() (T, error)) T {
	t.Helper()
	type result struct {
		value T
		err   error
	}
	const callers = 12
	start := make(chan struct{})
	results := make(chan result, callers)
	for range callers {
		go func() {
			<-start
			value, err := create()
			results <- result{value, err}
		}()
	}
	close(start)
	first := <-results
	if first.err != nil {
		t.Errorf("first submit: %v", first.err)
	}
	for range callers - 1 {
		got := <-results
		if got.err != nil || !reflect.DeepEqual(got.value, first.value) {
			t.Errorf("concurrent replay = %+v, %v, want %+v", got.value, got.err, first.value)
		}
	}
	if t.Failed() {
		t.FailNow()
	}
	return first.value
}

func checkOrderedBatch(t *testing.T, repo *Postgres) {
	ctx := t.Context()
	inputs := make([]domain.CreateInput, 1000)
	for i := range inputs {
		inputs[i] = notificationInput(fmt.Sprintf("item %d", i+1))
	}
	result, err := repo.CreateBatch(ctx, inputs, "large-batch", "order-trace")
	if err != nil {
		t.Fatal(err)
	}
	if result.BatchID == "" || result.CreatedAt.IsZero() || len(result.NotificationIDs) != len(inputs) {
		t.Fatalf("acceptance has batch %q, time %v and %d IDs", result.BatchID, result.CreatedAt, len(result.NotificationIDs))
	}
	rows, err := repo.pool.Query(ctx, `
		SELECT id::text, batch_position, content, correlation_id FROM notifications
		WHERE batch_id = $1 ORDER BY batch_position`, result.BatchID)
	if err != nil {
		t.Fatal(err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct {
		ID            string
		Position      int
		Content       string
		CorrelationID string
	}])
	if err != nil || len(items) != len(inputs) {
		t.Fatalf("batch persisted %d items, err = %v", len(items), err)
	}
	for i, item := range items {
		if item.ID != result.NotificationIDs[i] || item.Position != i+1 ||
			item.Content != inputs[i].Content || item.CorrelationID != "order-trace" {
			t.Fatalf("item %d persisted out of order: %+v", i, item)
		}
	}
	for _, size := range []int{0, 1001} {
		if _, err := repo.CreateBatch(ctx, make([]domain.CreateInput, size), "invalid-size", "test"); !errors.Is(err, ErrInvalidBatchSize) {
			t.Fatalf("size %d error = %v, want ErrInvalidBatchSize", size, err)
		}
	}
	checkRowCounts(t, repo, 1000, 1, 1)
}

func checkBatchRollback(t *testing.T, repo *Postgres) {
	ctx := t.Context()
	if _, err := repo.pool.Exec(ctx, `ALTER TABLE notifications ADD CONSTRAINT injected_row_failure
		CHECK (content <> 'reject-this-write')`); err != nil {
		t.Fatal(err)
	}
	first := notificationInput("valid first item")
	invalid := notificationInput("reject-this-write")
	_, err := repo.CreateBatch(ctx, []domain.CreateInput{first, invalid}, "retryable", "failed-write")
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != "injected_row_failure" {
		t.Fatalf("batch error = %v, want injected database constraint failure", err)
	}
	checkRowCounts(t, repo, 0, 0, 0)
	if _, err := repo.CreateBatch(ctx, []domain.CreateInput{first}, "retryable", "retry"); err != nil {
		t.Fatalf("retry after rollback: %v", err)
	}
	checkRowCounts(t, repo, 1, 1, 1)
}

func checkBatchStatus(t *testing.T, repo *Postgres) {
	ctx := t.Context()
	input := notificationInput("test")
	batch, err := repo.CreateBatch(ctx, []domain.CreateInput{input, input, input}, "", "counts-trace")
	if err != nil {
		t.Fatal(err)
	}
	updates := []string{
		`UPDATE notifications SET status = 'delivered', provider_message_id = 'confirm'
			WHERE batch_id = $1 AND batch_position = 1`,
		`UPDATE notifications SET status = 'failed', failure_reason = 'permanent_provider_error', dead_lettered_at = now()
			WHERE batch_id = $1 AND batch_position = 2`,
	}
	for _, update := range updates {
		if _, err := repo.pool.Exec(ctx, update, batch.BatchID); err != nil {
			t.Fatal(err)
		}
	}

	counts := map[domain.Status]int{
		domain.StatusPending: 1, domain.StatusScheduled: 0, domain.StatusQueued: 0,
		domain.StatusProcessing: 0, domain.StatusDelivered: 1, domain.StatusRetrying: 0,
		domain.StatusFailed: 1, domain.StatusCancelled: 0,
	}
	// PostgreSQL also accepts the compact UUID spelling. The response should
	// still identify the batch by its stored, canonical UUID.
	result, err := repo.GetBatch(ctx, strings.ReplaceAll(batch.BatchID, "-", ""))
	if err != nil {
		t.Fatal(err)
	}
	if result.BatchID != batch.BatchID || !result.CreatedAt.Equal(batch.CreatedAt) ||
		result.Status != BatchInProgress || result.Total != 3 || !reflect.DeepEqual(result.Counts, counts) {
		t.Fatalf("batch status = %+v, want in progress with counts %v", result, counts)
	}
	if _, err := repo.pool.Exec(ctx, "UPDATE notifications SET status = 'cancelled' WHERE batch_id = $1 AND batch_position = 3", batch.BatchID); err != nil {
		t.Fatal(err)
	}
	counts[domain.StatusPending] = 0
	counts[domain.StatusCancelled] = 1
	result, err = repo.GetBatch(ctx, batch.BatchID)
	if err != nil || result.Status != BatchCompleted || result.Total != 3 || !reflect.DeepEqual(result.Counts, counts) {
		t.Fatalf("terminal batch status = %+v, err = %v, want completed with counts %v", result, err, counts)
	}
	if _, err := repo.GetBatch(ctx, fixtureID(404)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetBatch of unknown ID = %v, want ErrNotFound", err)
	}
}

func checkRowCounts(t *testing.T, repo *Postgres, wantNotifications, wantBatches, wantKeys int) {
	t.Helper()
	var notifications, batches, keys int
	err := repo.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM notifications),
		(SELECT count(*) FROM notification_batches), (SELECT count(*) FROM idempotency_keys)`).Scan(&notifications, &batches, &keys)
	if err != nil || notifications != wantNotifications || batches != wantBatches || keys != wantKeys {
		t.Fatalf("rows = (%d notifications, %d batches, %d keys), err = %v, want (%d, %d, %d)",
			notifications, batches, keys, err, wantNotifications, wantBatches, wantKeys)
	}
}

func checkListFiltersAndSeek(t *testing.T, repo *Postgres) {
	ctx := t.Context()
	start := time.Date(2026, 1, 2, 0, 0, 0, 123456000, time.UTC)
	next := start.Add(time.Microsecond)
	between := start.Add(500 * time.Nanosecond)
	batchA, batchB := fixtureID(101), fixtureID(102)
	if _, err := repo.pool.Exec(ctx, `INSERT INTO notification_batches (id, item_count, correlation_id)
		VALUES ($1, 4, 'fixture'), ($2, 1, 'fixture')`, batchA, batchB); err != nil {
		t.Fatal(err)
	}
	for _, n := range []struct {
		id      int
		batch   any
		pos     any
		status  domain.Status
		channel domain.Channel
		at      time.Time
	}{
		{1, batchA, 1, domain.StatusPending, domain.ChannelSMS, start},
		{2, batchA, 2, domain.StatusQueued, domain.ChannelSMS, start},
		{3, batchA, 3, domain.StatusPending, domain.ChannelEmail, start},
		{4, batchB, 1, domain.StatusPending, domain.ChannelSMS, start},
		{5, nil, nil, domain.StatusPending, domain.ChannelSMS, next},
		{6, nil, nil, domain.StatusCancelled, domain.ChannelPush, start.Add(-time.Microsecond)},
		{7, batchA, 4, domain.StatusPending, domain.ChannelSMS, next},
		{8, nil, nil, domain.StatusPending, domain.ChannelSMS, next.Add(time.Microsecond)},
	} {
		if _, err := repo.pool.Exec(ctx, `INSERT INTO notifications
			(id, batch_id, batch_position, recipient, channel, content, priority, status, correlation_id, created_at)
			VALUES ($1, $2, $3, 'recipient', $4, 'content', 'normal', $5, 'fixture', $6)`,
			fixtureID(n.id), n.batch, n.pos, n.channel, n.status, n.at); err != nil {
			t.Fatal(err)
		}
	}

	var after *ListCursor
	for i, want := range [][]int{{8, 7}, {5, 4}, {3, 2}, {1, 6}} {
		page, err := repo.List(ctx, ListFilter{}, after, 2)
		if err != nil {
			t.Fatal(err)
		}
		checkItemIDs(t, page.Items, want)
		if i == 3 {
			if page.Next != nil {
				t.Fatalf("last full page has a cursor: %+v", page.Next)
			}
			break
		}
		last := page.Items[1]
		if page.Next == nil || page.Next.ID != last.ID || !page.Next.CreatedAt.Equal(last.CreatedAt) {
			t.Fatalf("cursor = %+v, want last returned row %+v", page.Next, last)
		}
		after = page.Next
	}

	for _, test := range []struct {
		name   string
		filter ListFilter
		want   []int
	}{
		{"status", ListFilter{Status: domain.StatusQueued}, []int{2}},
		{"channel", ListFilter{Channel: domain.ChannelSMS}, []int{8, 7, 5, 4, 2, 1}},
		{"status_and_channel", ListFilter{Status: domain.StatusPending, Channel: domain.ChannelSMS}, []int{8, 7, 5, 4, 1}},
		{"batch", ListFilter{BatchID: batchA}, []int{7, 3, 2, 1}},
		{"half_open_time_range", ListFilter{CreatedFrom: &start, CreatedBefore: &next}, []int{4, 3, 2, 1}},
		{"submicrosecond_lower_bound", ListFilter{CreatedFrom: &between}, []int{8, 7, 5}},
		{"submicrosecond_upper_bound", ListFilter{CreatedBefore: &between}, []int{4, 3, 2, 1, 6}},
		{"all_filters", ListFilter{Status: domain.StatusPending, Channel: domain.ChannelSMS, BatchID: batchA, CreatedFrom: &start, CreatedBefore: &next}, []int{1}},
		{"no_matches", ListFilter{Status: domain.StatusFailed}, []int{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			page, err := repo.List(t.Context(), test.filter, nil, 100)
			if err != nil || page.Next != nil {
				t.Fatalf("List = %+v, err = %v, want final page", page, err)
			}
			checkItemIDs(t, page.Items, test.want)
		})
	}
	for _, limit := range []int{0, 101} {
		if _, err := repo.List(ctx, ListFilter{}, nil, limit); !errors.Is(err, ErrInvalidLimit) {
			t.Fatalf("List limit %d = %v, want ErrInvalidLimit", limit, err)
		}
	}
}

func fixtureID(n int) string {
	return fmt.Sprintf("00000000-0000-0000-0000-%012d", n)
}

func checkItemIDs(t *testing.T, items []domain.Notification, want []int) {
	t.Helper()
	expected := make([]string, 0, len(want))
	for _, n := range want {
		expected = append(expected, fixtureID(n))
	}
	actual := make([]string, 0, len(items))
	for _, n := range items {
		actual = append(actual, n.ID)
	}
	if items == nil || !slices.Equal(actual, expected) {
		t.Fatalf("List IDs = %v, want %v", actual, expected)
	}
}

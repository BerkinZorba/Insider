package repository

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BerkinZorba/Insider/internal/testsupport"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestMigrations(t *testing.T) {
	server := testsupport.StartPostgres(t)
	t.Run("up_down_up", func(t *testing.T) {
		dsn := server.NewDatabase(t)
		m := migrationRunner(t, dsn)
		conn, err := pgx.Connect(t.Context(), dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := conn.Close(context.Background()); err != nil {
				t.Error(err)
			}
		})

		if err := m.Up(); err != nil {
			t.Fatalf("apply up migration: %v", err)
		}
		checkMigrationVersion(t, m)
		t.Run("schema", func(t *testing.T) { checkSchema(t, conn) })
		t.Run("constraints", func(t *testing.T) { checkConstraints(t, conn) })

		if err := m.Down(); err != nil {
			t.Fatalf("apply down migration: %v", err)
		}
		if _, _, err := m.Version(); !errors.Is(err, migrate.ErrNilVersion) {
			t.Fatalf("version after down = %v, want no version", err)
		}
		const remaining = `
			SELECT count(*) FROM (
				SELECT relname FROM pg_class WHERE relnamespace = 'public'::regnamespace
					AND relname IN ('notification_batches', 'notifications', 'delivery_attempts',
					                'idempotency_keys', 'channel_rate_limits', 'templates')
				UNION ALL
				SELECT typname FROM pg_type WHERE typnamespace = 'public'::regnamespace
					AND typname IN ('notification_channel', 'notification_priority', 'notification_status',
					                'attempt_outcome')
			) AS objects`
		var count int
		if err := conn.QueryRow(t.Context(), remaining).Scan(&count); err != nil || count != 0 {
			t.Fatalf("objects left after down = %d, err = %v", count, err)
		}
		if err := m.Up(); err != nil {
			t.Fatalf("reapply up migration: %v", err)
		}
		checkMigrationVersion(t, m)
		checkSchema(t, conn)
	})
	t.Run("readiness", func(t *testing.T) {
		dsn := server.NewDatabase(t)
		repo, err := Open(t.Context(), dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(repo.Close)
		checkReady := func(want bool) {
			t.Helper()
			if err := repo.Ready(t.Context()); (err == nil) != want {
				t.Fatalf("Ready() = %v, want ready=%t", err, want)
			}
		}

		checkReady(false)
		m := migrationRunner(t, dsn)
		checkReady(false)
		if err := m.Steps(1); err != nil {
			t.Fatal(err)
		}
		checkReady(false)
		if err := m.Up(); err != nil {
			t.Fatalf("apply up migration: %v", err)
		}
		checkReady(true)
		if err := m.Force(0); err != nil {
			t.Fatal(err)
		}
		checkReady(false)
		if err := m.Force(3); err != nil {
			t.Fatal(err)
		}
		checkReady(true)
		repo.Close()
		checkReady(false)
	})
	t.Run("failed_migration", func(t *testing.T) {
		dsn := server.NewDatabase(t)
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "001_broken.up.sql"), []byte("SELECT 1/0;"), 0600); err != nil {
			t.Fatal(err)
		}
		m := migrationRunnerAt(t, dsn, dir)
		if err := m.Up(); err == nil {
			t.Fatal("broken migration unexpectedly succeeded")
		}
		version, dirty, err := m.Version()
		if version != 1 || !dirty || err != nil {
			t.Fatalf("broken migration version = %d, dirty = %t, err = %v, want dirty version 1", version, dirty, err)
		}
		repo, err := Open(t.Context(), dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(repo.Close)
		if err := repo.Ready(t.Context()); err == nil {
			t.Fatal("Ready() accepted a dirty migration")
		}
	})
}

func migrationRunner(t *testing.T, dsn string) *migrate.Migrate {
	t.Helper()
	dir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	return migrationRunnerAt(t, dsn, dir)
}

func migrationRunnerAt(t *testing.T, dsn, dir string) *migrate.Migrate {
	t.Helper()
	source := url.URL{Scheme: "file", Path: dir}
	m, err := migrate.New(source.String(), dsn)
	if err != nil {
		t.Fatalf("open migration runner: %v", err)
	}
	t.Cleanup(func() {
		sourceErr, dbErr := m.Close()
		if err := errors.Join(sourceErr, dbErr); err != nil {
			t.Error(err)
		}
	})
	return m
}

func checkMigrationVersion(t *testing.T, m *migrate.Migrate) {
	t.Helper()
	version, dirty, err := m.Version()
	if version != 2 || dirty || err != nil {
		t.Fatalf("migration version = %d, dirty = %t, err = %v, want clean version 2", version, dirty, err)
	}
}

func checkSchema(t *testing.T, conn *pgx.Conn) {
	t.Helper()
	var channels, priorities, statuses, outcomes string
	// Reparse after down/up, which recreates the enums with new type OIDs.
	err := conn.QueryRow(t.Context(), `
		SELECT enum_range(NULL::notification_channel)::text, enum_range(NULL::notification_priority)::text,
			enum_range(NULL::notification_status)::text, enum_range(NULL::attempt_outcome)::text
	`, pgx.QueryExecModeExec).Scan(&channels, &priorities, &statuses, &outcomes)
	if err != nil {
		t.Fatal(err)
	}
	if channels != "{sms,email,push}" || priorities != "{low,normal,high}" ||
		statuses != "{pending,scheduled,queued,processing,delivered,retrying,failed,cancelled}" ||
		outcomes != "{accepted,transient,permanent,unknown}" {
		t.Errorf("unexpected enums: channels %s, priorities %s, statuses %s, outcomes %s",
			channels, priorities, statuses, outcomes)
	}

	var seeded []string
	err = conn.QueryRow(t.Context(), `
		SELECT array_agg(channel::text ORDER BY channel) FILTER (WHERE next_at = '-infinity')
		FROM channel_rate_limits
	`).Scan(&seeded)
	if err != nil || strings.Join(seeded, ",") != "sms,email,push" {
		t.Errorf("seeded rate limits = %v, err = %v", seeded, err)
	}

	rows, err := conn.Query(t.Context(), `
		SELECT indexdef FROM pg_indexes WHERE schemaname = 'public'
			AND tablename IN ('notifications', 'delivery_attempts')
	`)
	if err != nil {
		t.Fatal(err)
	}
	definitions, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	for _, index := range []struct {
		keys            string
		predicateTokens []string
		unique          bool
	}{
		{"channel, priority DESC, available_at, id", []string{"'pending'", "'queued'", "'retrying'", "'scheduled'"}, false},
		{"channel, available_at, id", []string{"'pending'", "'queued'", "'retrying'", "'scheduled'"}, false},
		{"lease_expires_at, id", []string{"'processing'"}, false},
		{"batch_id, batch_position", nil, true},
		{"created_at DESC, id DESC", nil, false},
		{"status, created_at DESC, id DESC", nil, false},
		{"channel, created_at DESC, id DESC", nil, false},
		{"status, channel, created_at DESC, id DESC", nil, false},
		{"dead_lettered_at DESC, id DESC", []string{"'failed'"}, false},
		{"notification_id", []string{"finished_at IS NULL"}, true},
	} {
		found := false
		for _, definition := range definitions {
			keys, predicate, partial := strings.Cut(definition, " WHERE ")
			if !strings.HasSuffix(keys, " USING btree ("+index.keys+")") ||
				partial != (len(index.predicateTokens) > 0) ||
				strings.HasPrefix(keys, "CREATE UNIQUE INDEX ") != index.unique {
				continue
			}
			found = true
			for _, token := range index.predicateTokens {
				found = found && strings.Contains(predicate, token)
			}
			if found {
				break
			}
		}
		if !found {
			t.Errorf("missing index on (%s) with predicate tokens %q and unique=%t",
				index.keys, index.predicateTokens, index.unique)
		}
	}
}

func checkConstraints(t *testing.T, conn *pgx.Conn) {
	t.Helper()
	const notificationID = "'00000000-0000-0000-0000-000000000001'"
	const lease = "'00000000-0000-0000-0000-000000000002'"
	const secondLease = "'00000000-0000-0000-0000-000000000003'"
	exec := func(sql string) {
		t.Helper()
		if _, err := conn.Exec(t.Context(), sql); err != nil {
			t.Fatalf("insert valid record: %v", err)
		}
	}
	exec(`INSERT INTO notifications (id, recipient, channel, content, priority, correlation_id)
		VALUES (` + notificationID + `, '+905551234567', 'sms', 'text', 'normal', 'test')`)
	exec(`INSERT INTO delivery_attempts (notification_id, attempt_no, lease_token)
		VALUES (` + notificationID + `, 1, ` + lease + `)`)

	for _, test := range []struct {
		name  string
		sql   string
		state string
	}{
		{"processing_needs_a_lease", "UPDATE notifications SET status = 'processing'", "23514"},
		{"processing_needs_token", "UPDATE notifications SET status = 'processing', lease_expires_at = now()", "23514"},
		{"processing_needs_expiry", "UPDATE notifications SET status = 'processing', lease_token = " + lease, "23514"},
		{"pending_rejects_token", "UPDATE notifications SET lease_token = " + lease, "23514"},
		{"pending_rejects_expiry", "UPDATE notifications SET lease_expires_at = now()", "23514"},
		{"delivered_needs_provider_id", "UPDATE notifications SET status = 'delivered'", "23514"},
		{"failed_needs_reason", "UPDATE notifications SET status = 'failed', dead_lettered_at = now()", "23514"},
		{"failed_needs_dlq_timestamp", "UPDATE notifications SET status = 'failed', failure_reason = 'rejected'", "23514"},
		{"scheduled_needs_timestamp", "UPDATE notifications SET status = 'scheduled'", "23514"},
		{"batch_fields_are_paired", "UPDATE notifications SET batch_position = 1", "23514"},
		{"notification_attempt_limit", "UPDATE notifications SET attempt_count = 6", "23514"},
		{"blank_recipient", "UPDATE notifications SET recipient = E'\\t\\n '", "23514"},
		{"blank_content", "UPDATE notifications SET content = E'\\t\\n '", "23514"},
		{"sms_character_limit", "UPDATE notifications SET content = repeat('界', 161)", "23514"},
		{"email_character_limit", "UPDATE notifications SET channel = 'email', content = repeat('界', 10001)", "23514"},
		{"push_character_limit", "UPDATE notifications SET channel = 'push', content = repeat('界', 201)", "23514"},
		{"attempt_finish_needs_outcome", "UPDATE delivery_attempts SET finished_at = now()", "23514"},
		{"attempt_outcome_needs_finish", "UPDATE delivery_attempts SET outcome = 'accepted'", "23514"},
		{"attempt_http_status_range", "UPDATE delivery_attempts SET http_status = 600", "23514"},
		{"attempt_number_range", "UPDATE delivery_attempts SET attempt_no = 0", "23514"},
		{"attempts_need_distinct_tokens", `INSERT INTO delivery_attempts
			(notification_id, attempt_no, lease_token, finished_at, outcome)
			VALUES (` + notificationID + `, 2, ` + lease + `, now(), 'unknown')`, "23505"},
		{"only_one_open_attempt", `INSERT INTO delivery_attempts (notification_id, attempt_no, lease_token)
			VALUES (` + notificationID + `, 2, ` + secondLease + `)`, "23505"},
		{"idempotency_hash_length", `INSERT INTO idempotency_keys (operation, key, request_hash)
			VALUES ('single', 'key', decode('ab', 'hex'))`, "23514"},
		{"idempotency_response_requires_reference", `INSERT INTO idempotency_keys (operation, key, request_hash, response_body)
			VALUES ('single', 'key', decode(repeat('ab', 32), 'hex'), '{}')`, "23514"},
		{"idempotency_reference_requires_response", `INSERT INTO idempotency_keys (operation, key, request_hash, notification_id)
			VALUES ('single', 'key', decode(repeat('ab', 32), 'hex'), ` + notificationID + `)`, "23514"},
		{"idempotency_reference_matches_operation", `INSERT INTO idempotency_keys
			(operation, key, request_hash, response_body, notification_id)
			VALUES ('batch', 'key', decode(repeat('ab', 32), 'hex'), '{}', ` + notificationID + `)`, "23514"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := conn.Exec(t.Context(), test.sql)
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != test.state {
				t.Fatalf("write error = %v, want SQLSTATE %s", err, test.state)
			}
		})
	}

	exec(`UPDATE delivery_attempts SET finished_at = now(), outcome = 'accepted', http_status = 202`)
	exec(`INSERT INTO delivery_attempts (notification_id, attempt_no, lease_token)
		VALUES (` + notificationID + `, 2, ` + secondLease + `)`)
	exec(`UPDATE notifications SET status = 'processing', lease_token = ` + secondLease + `,
		lease_expires_at = now(), content = repeat('界', 160)`)
	exec(`UPDATE notifications SET status = 'delivered', provider_message_id = 'provider-id',
		lease_token = NULL, lease_expires_at = NULL`)
	exec(`INSERT INTO idempotency_keys (operation, key, request_hash)
		VALUES ('single', 'key', decode(repeat('ab', 32), 'hex'))`)
	exec(`UPDATE idempotency_keys SET response_body = '{}', notification_id = ` + notificationID)
}

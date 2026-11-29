// Package testsupport provides fixtures for integration tests.
package testsupport

import (
	"context"
	"crypto/rand"
	"net"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// Postgres provides disposable databases on a server shared by a group of tests.
type Postgres struct {
	adminURL string
}

// StartPostgres uses TEST_DATABASE_URL or starts a PostgreSQL 17 container.
// Call it once for the test group and use NewDatabase for each isolated test.
func StartPostgres(t testing.TB) *Postgres {
	t.Helper()
	if dsn := os.Getenv("TEST_DATABASE_URL"); dsn != "" {
		u, err := url.Parse(dsn)
		if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
			t.Fatal("TEST_DATABASE_URL must be a PostgreSQL URL")
		}
		return &Postgres{adminURL: dsn}
	}

	const password = "insider-test-password"
	name := "insider-test-" + strings.ToLower(rand.Text())
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	docker := func(args ...string) string {
		t.Helper()
		out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("docker %s failed: %v\n%s\nStart Docker or set TEST_DATABASE_URL to a PostgreSQL server where the user can create databases.",
				args[0], err, out)
		}
		return strings.TrimSpace(string(out))
	}
	docker("run", "--detach", "--rm", "--name", name, "--publish", "127.0.0.1::5432",
		"--env", "POSTGRES_PASSWORD="+password, "postgres:17.12")
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if out, err := exec.CommandContext(ctx, "docker", "rm", "--force", name).CombinedOutput(); err != nil {
			t.Errorf("remove test PostgreSQL container: %v\n%s", err, out)
		}
	})
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	// Docker can briefly return an empty mapping after detached startup.
	address := docker("port", name, "5432/tcp")
	for address == "" {
		select {
		case <-ctx.Done():
			t.Fatalf("test PostgreSQL port binding did not appear: %v", ctx.Err())
		case <-ticker.C:
			address = docker("port", name, "5432/tcp")
		}
	}
	if host, _, err := net.SplitHostPort(address); err != nil || host != "127.0.0.1" {
		t.Fatalf("unexpected test PostgreSQL port binding %q", address)
	}
	u := url.URL{
		Scheme: "postgres", User: url.UserPassword("postgres", password),
		Host: address, Path: "/postgres", RawQuery: "sslmode=disable",
	}
	dsn := u.String()

	for {
		attempt, cancel := context.WithTimeout(ctx, time.Second)
		conn, err := pgx.Connect(attempt, dsn)
		if err == nil {
			err = conn.Close(attempt)
			cancel()
			if err != nil {
				t.Fatalf("close test PostgreSQL probe: %v", err)
			}
			return &Postgres{adminURL: dsn}
		}
		cancel()
		select {
		case <-ctx.Done():
			t.Fatalf("test PostgreSQL did not become ready: %v", err)
		case <-ticker.C:
		}
	}
}

// NewDatabase creates a fresh database from template0 and drops it after the test.
func (p *Postgres) NewDatabase(t testing.TB) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	admin, err := pgx.Connect(ctx, p.adminURL)
	if err != nil {
		t.Fatalf("connect to the test PostgreSQL server: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := admin.Close(ctx); err != nil {
			t.Errorf("close test PostgreSQL admin connection: %v", err)
		}
	})

	name := "insider_test_" + strings.ToLower(rand.Text())
	identifier := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+identifier+" TEMPLATE template0"); err != nil {
		t.Fatalf("create disposable test database (the test user needs CREATEDB): %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(ctx, "DROP DATABASE "+identifier+" WITH (FORCE)"); err != nil {
			t.Errorf("drop disposable test database: %v", err)
		}
	})

	u, err := url.Parse(p.adminURL)
	if err != nil {
		t.Fatal("invalid PostgreSQL server URL")
	}
	u.Path = "/" + name
	u.RawPath = ""
	query := u.Query()
	query.Del("dbname")
	query.Del("database")
	u.RawQuery = query.Encode()
	dsn := u.String()

	// Never hand migrations a URL that can resolve to the original database.
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to disposable test database: %v", err)
	}
	var actual string
	err = conn.QueryRow(ctx, "SELECT current_database()").Scan(&actual)
	closeErr := conn.Close(ctx)
	if err != nil || actual != name || closeErr != nil {
		t.Fatalf("disposable database verification failed: database=%q, query=%v, close=%v", actual, err, closeErr)
	}
	return dsn
}

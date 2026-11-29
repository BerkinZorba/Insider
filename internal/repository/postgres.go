package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const minimumMigrationVersion = 5

// Postgres manages the application's connection pool.
type Postgres struct {
	pool *pgxpool.Pool
}

// Open creates a PostgreSQL pool. Ready verifies connectivity and schema state.
func Open(ctx context.Context, databaseURL string) (*Postgres, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse PostgreSQL pool config: %w", err)
	}
	config.AfterConnect = func(_ context.Context, conn *pgx.Conn) error {
		conn.TypeMap().RegisterType(&pgtype.Type{
			Name: "timestamptz", OID: pgtype.TimestamptzOID,
			Codec: &pgtype.TimestamptzCodec{ScanLocation: time.UTC},
		})
		return nil
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL pool: %w", err)
	}
	return &Postgres{pool: pool}, nil
}

// Close closes the PostgreSQL pool.
func (p *Postgres) Close() {
	p.pool.Close()
}

// Ready checks that PostgreSQL is reachable and has a clean migration version
// at or above the minimum supported version.
func (p *Postgres) Ready(ctx context.Context) error {
	var version int64
	var dirty bool
	err := p.pool.QueryRow(ctx, "SELECT version, dirty FROM schema_migrations").Scan(&version, &dirty)
	if err != nil {
		return fmt.Errorf("read PostgreSQL migration version: %w", err)
	}
	if dirty {
		return fmt.Errorf("PostgreSQL migration version %d is dirty", version)
	}
	if version < minimumMigrationVersion {
		return fmt.Errorf("PostgreSQL migration version %d is below %d", version, minimumMigrationVersion)
	}
	return nil
}

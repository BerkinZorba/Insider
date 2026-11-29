package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const statusNotificationBuffer = 16

var ErrStatusStreamOverflow = errors.New("notification status stream fell behind")

type statusEvent struct {
	Status   domain.Status `json:"status"`
	Revision int64         `json:"revision"`
}

// StatusStream owns a dedicated LISTEN connection. The caller reads and closes
// it serially. While the client is writing, the repository reads no new events.
type StatusStream struct {
	conn     *pgx.Conn
	revision int64
	pending  []*pgconn.Notification
	overflow bool
}

// WatchStatus subscribes before taking the snapshot so a concurrent commit
// appears either in the snapshot or in a later event.
func (p *Postgres) WatchStatus(ctx context.Context, id string) (domain.Status, *StatusStream, error) {
	stream := &StatusStream{}
	config := p.pool.Config().ConnConfig
	config.RuntimeParams["application_name"] = "insider-live-status"
	config.OnNotification = stream.bufferNotification
	conn, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		return "", nil, fmt.Errorf("connect status listener: %w", err)
	}
	stream.conn = conn

	channel := "insider_status_" + strings.ReplaceAll(strings.ToLower(id), "-", "")
	if _, err := conn.Exec(ctx, "LISTEN "+pgx.Identifier{channel}.Sanitize()); err != nil {
		stream.Close()
		return "", nil, fmt.Errorf("listen for notification status: %w", err)
	}

	var status domain.Status
	err = conn.QueryRow(ctx, "SELECT status, status_revision FROM notifications WHERE id = $1", id).
		Scan(&status, &stream.revision)
	if err != nil {
		stream.Close()
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil, ErrNotFound
		}
		return "", nil, fmt.Errorf("snapshot notification status: %w", err)
	}
	return status, stream, nil
}

// A query may process asynchronous notifications before returning its result.
// Bound pgx's callback buffer even during the initial snapshot read.
func (s *StatusStream) bufferNotification(_ *pgconn.PgConn, n *pgconn.Notification) {
	if len(s.pending) == statusNotificationBuffer {
		s.overflow = true
		return
	}
	s.pending = append(s.pending, n)
}

func (s *StatusStream) Next(ctx context.Context) (domain.Status, error) {
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if s.overflow {
			return "", ErrStatusStreamOverflow
		}
		if len(s.pending) == 0 {
			if err := s.conn.PgConn().WaitForNotification(ctx); err != nil {
				return "", fmt.Errorf("wait for notification status: %w", err)
			}
			continue
		}
		n := s.pending[0]
		s.pending[0] = nil
		s.pending = s.pending[1:]
		var event statusEvent
		if err := json.Unmarshal([]byte(n.Payload), &event); err != nil {
			return "", fmt.Errorf("decode notification status: %w", err)
		}
		if event.Revision > s.revision {
			s.revision = event.Revision
			return event.Status, nil
		}
	}
}

func (s *StatusStream) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = s.conn.Close(ctx)
}

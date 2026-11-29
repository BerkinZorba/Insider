package observability

import (
	"io"
	"log/slog"

	"github.com/BerkinZorba/Insider/internal/domain"
)

// NewLogger creates the process's structured logger.
func NewLogger(output io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, nil))
}

// NotificationLogger attaches only the public identifiers used for tracing.
func NotificationLogger(logger *slog.Logger, correlationID, notificationID string, channel domain.Channel) *slog.Logger {
	return logger.With("correlation_id", correlationID, "notification_id", notificationID, "channel", channel)
}

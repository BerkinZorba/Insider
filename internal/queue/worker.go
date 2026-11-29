package queue

import (
	"context"
	"errors"
	"log/slog"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"github.com/BerkinZorba/Insider/internal/delivery"
	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/observability"
	"github.com/BerkinZorba/Insider/internal/ratelimit"
	"github.com/BerkinZorba/Insider/internal/repository"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const claimPollInterval = 50 * time.Millisecond

// ClaimStore provides the worker's queue claim operation.
type ClaimStore interface {
	Claim(context.Context, domain.Channel) (domain.Claim, error)
}

// WaitForClaim polls a channel until a notification can be claimed.
func WaitForClaim(ctx context.Context, store ClaimStore, channel domain.Channel) (domain.Claim, error) {
	for {
		if err := ctx.Err(); err != nil {
			return domain.Claim{}, err
		}
		claim, err := store.Claim(ctx, channel)
		if !errors.Is(err, repository.ErrNoClaim) {
			return claim, err
		}
		select {
		case <-ctx.Done():
			return domain.Claim{}, ctx.Err()
		case <-time.After(claimPollInterval):
		}
	}
}

const (
	workersPerChannel = 32
	sweepBatchSize    = 100
	sweepInterval     = 500 * time.Millisecond
	dbOperationLimit  = time.Second
	admissionLimit    = 10 * time.Second
	shutdownLimit     = 10 * time.Second
)

// ErrShutdownTimeout means the process has exhausted its in-flight grace period.
var ErrShutdownTimeout = errors.New("worker shutdown grace period expired")
var errWriteUnconfirmed = errors.New("request write was not confirmed")

// Sender performs one delivery attempt and reports write completion.
type Sender interface {
	Send(context.Context, domain.Notification, func(error)) domain.AttemptResult
}

// Worker runs a bounded delivery lane for each notification channel.
type Worker struct {
	store   *repository.Postgres
	limiter *ratelimit.Postgres
	sender  Sender
	logger  *slog.Logger
	metrics *observability.DeliveryMetrics
}

func NewWorker(store *repository.Postgres, limiter *ratelimit.Postgres, sender Sender, logger *slog.Logger) *Worker {
	return &Worker{store: store, limiter: limiter, sender: sender, logger: logger, metrics: observability.NewDeliveryMetrics()}
}

// MetricsHandler exposes this worker's Prometheus metrics.
func (w *Worker) MetricsHandler() http.Handler {
	return w.metrics.Handler()
}

// Run stops intake on cancellation and gives already started work time to finish.
func (w *Worker) Run(ctx context.Context) error {
	work, cancelWork := context.WithCancel(context.WithoutCancel(ctx))
	defer cancelWork()
	var tasks sync.WaitGroup
	for _, ch := range []domain.Channel{domain.ChannelSMS, domain.ChannelEmail, domain.ChannelPush} {
		tasks.Go(func() { w.runChannel(ctx, work, ch) })
	}
	tasks.Go(func() { w.sweep(ctx) })

	drained := make(chan struct{})
	go func() {
		tasks.Wait()
		close(drained)
	}()
	<-ctx.Done()
	select {
	case <-drained:
		return nil
	case <-time.After(shutdownLimit):
		return ErrShutdownTimeout
	}
}

func (w *Worker) runChannel(intake, work context.Context, channel domain.Channel) {
	var sends sync.WaitGroup
	defer sends.Wait()
	slots := make(chan struct{}, workersPerChannel)
	for {
		select {
		case <-intake.Done():
			return
		case slots <- struct{}{}:
		}
		claim, err := WaitForClaim(intake, w.store, channel)
		if err != nil {
			<-slots
			if intake.Err() != nil {
				return
			}
			w.logger.Warn("claim notification failed", "channel", channel)
			select {
			case <-intake.Done():
				return
			case <-time.After(claimPollInterval):
			}
			continue
		}
		sends.Go(func() {
			defer func() { <-slots }()
			w.process(intake, work, claim)
		})
	}
}

func (w *Worker) process(intake, work context.Context, claim domain.Claim) {
	n := claim.Notification
	work = observability.ContextWithTraceParent(work, n.TraceParent)
	work, span := observability.Tracer().Start(work, "notification.deliver", trace.WithSpanKind(trace.SpanKindConsumer),
		trace.WithAttributes(attribute.String("notification.id", n.ID), attribute.String("notification.channel", string(n.Channel))))
	defer span.End()
	if n.BatchID != nil {
		span.SetAttributes(attribute.String("notification.batch.id", *n.BatchID))
	}
	log := observability.NotificationLogger(w.logger, n.CorrelationID, n.ID, n.Channel)
	attempt, result, duration, err := w.dispatch(intake, work, claim, log)
	dbCtx, cancelDB := context.WithTimeout(work, dbOperationLimit)
	defer cancelDB()
	if err != nil {
		span.SetAttributes(attribute.String("delivery.outcome", "deferred"))
		if intake.Err() == nil && !errors.Is(err, repository.ErrStaleClaim) {
			span.SetStatus(codes.Error, "")
			log.Warn("dispatch deferred")
		}
		if err := w.store.ReleaseClaim(dbCtx, claim); err != nil && !errors.Is(err, repository.ErrStaleClaim) {
			span.SetStatus(codes.Error, "")
			log.Warn("release unstarted notification failed")
		}
		return
	}

	span.SetAttributes(attribute.Int("notification.attempt", int(attempt.Number)),
		attribute.String("delivery.outcome", string(result.Outcome)))
	if result.Outcome != domain.OutcomeAccepted {
		span.SetStatus(codes.Error, "")
	}

	var nextAt time.Time
	if result.Outcome == domain.OutcomeTransient && attempt.Number < domain.MaxAttempts {
		now, err := w.store.DatabaseTime(dbCtx)
		if err != nil {
			span.SetStatus(codes.Error, "")
			log.Warn("read retry clock failed")
			return
		}
		rng := rand.New(rand.NewSource(rand.Int63()))
		nextAt = now.Add(delivery.Delay(int(attempt.Number), now, result.RetryAfter, rng))
	}
	if err := w.store.FinishAttempt(dbCtx, claim, attempt, result, nextAt); err != nil {
		span.SetStatus(codes.Error, "")
		log.Warn("persist attempt result failed", "attempt", attempt.Number)
		return
	}
	w.metrics.Observe(n.Channel, result.Outcome, duration)
	log.Info("delivery attempt finished", "attempt", attempt.Number, "outcome", result.Outcome)
}

func (w *Worker) dispatch(intake, work context.Context, claim domain.Claim, log *slog.Logger) (domain.Attempt, domain.AttemptResult, time.Duration, error) {
	admission, cancelAdmission := context.WithTimeout(intake, admissionLimit)
	permit, deadline, err := w.limiter.AcquireAttempt(admission, claim.Notification.Channel)
	cancelAdmission()
	if err != nil {
		return domain.Attempt{}, domain.AttemptResult{}, 0, err
	}
	ctx, cancel := context.WithDeadline(work, deadline)
	defer cancel()
	defer func() {
		if err := permit.FinishWrite(ctx, errWriteUnconfirmed); err != nil {
			log.Warn("release delivery permit failed")
		}
	}()
	if err := intake.Err(); err != nil {
		return domain.Attempt{}, domain.AttemptResult{}, 0, err
	}
	attempt, err := w.store.BeginAttempt(ctx, claim)
	if err != nil {
		return domain.Attempt{}, domain.AttemptResult{}, 0, err
	}

	// Drain a started attempt transaction, but start no new HTTP request on shutdown.
	if intake.Err() != nil || ctx.Err() != nil {
		return attempt, domain.AttemptResult{Outcome: domain.OutcomeTransient, ErrorCode: "request_not_sent"}, 0, nil
	}
	started := time.Now()
	result := w.sender.Send(ctx, claim.Notification, func(err error) {
		_ = permit.FinishWrite(ctx, err)
	})
	return attempt, result, time.Since(started), nil
}

func (w *Worker) sweep(ctx context.Context) {
	ticks := time.NewTicker(sweepInterval)
	defer ticks.Stop()
	for ctx.Err() == nil {
		sweepCtx, cancel := context.WithTimeout(ctx, dbOperationLimit)
		_, err := w.store.SweepExpired(sweepCtx, sweepBatchSize)
		cancel()
		if err != nil && ctx.Err() == nil {
			w.logger.Warn("recover expired claims failed")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticks.C:
		}
	}
}

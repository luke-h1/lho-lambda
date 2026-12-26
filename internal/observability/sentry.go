package observability

import (
	"context"
	"sync"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/getsentry/sentry-go/attribute"
	"github.com/luke-h1/lho-lambda/internal/config"
)

const (
	flushTimeout     = 2 * time.Second
	tracesSampleRate = 0.5
)

var (
	sentryOnce  sync.Once
	sentryReady bool
)

func ensureSentry(options config.Observability) bool {
	if options.SentryDsn == "" {
		return false
	}
	sentryOnce.Do(func() { sentryReady = initSentry(options) })
	return sentryReady
}

func initSentry(options config.Observability) bool {
	if err := sentry.Init(sentryClientOptions(options)); err != nil {
		LogError(context.Background(), "sentry.init_failed", err, options, nil)
		return false
	}
	return true
}

func sentryClientOptions(options config.Observability) sentry.ClientOptions {
	return sentry.ClientOptions{
		Dsn:              options.SentryDsn,
		Environment:      options.EnvironmentName,
		Release:          options.Version,
		AttachStacktrace: true,
		EnableTracing:    true,
		TracesSampleRate: tracesSampleRate,
		IgnoreErrors:     []string{"Last.fm requires an active Pro subscription"},
	}
}

func captureException(ctx context.Context, err error, options config.Observability, tags map[string]string) {
	if !ensureSentry(options) {
		return
	}

	hub := hubFrom(ctx)
	hub.WithScope(func(scope *sentry.Scope) {
		applyTags(scope.SetTag, options, tags)
		hub.CaptureException(err)
	})
}

func flush(ctx context.Context, options config.Observability) {
	if !ensureSentry(options) {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, flushTimeout)
	defer cancel()
	hubFrom(ctx).FlushWithContext(ctx)
}

func startTransaction(ctx context.Context, options config.Observability, name string, tags map[string]string) (context.Context, *sentry.Span) {
	if !ensureSentry(options) {
		return ctx, nil
	}

	hub := sentry.CurrentHub().Clone()
	ctx = sentry.SetHubOnContext(ctx, hub)
	hub.ConfigureScope(func(scope *sentry.Scope) {
		applyTags(scope.SetTag, options, tags)
	})

	transaction := sentry.StartTransaction(ctx, name, sentry.WithOpName("http.server"))
	applyTags(transaction.SetTag, options, tags)
	hub.Scope().SetSpan(transaction)
	return transaction.Context(), transaction
}

func recordInvocation(ctx context.Context, durationMs float64, options config.Observability, tags map[string]string) {
	if !ensureSentry(options) {
		return
	}

	var attributes []attribute.Builder
	applyTags(func(key, value string) {
		attributes = append(attributes, attribute.String(key, value))
	}, options, tags)

	meter := sentry.NewMeter(ctx)
	meter.Count("lambda.invocation", 1, sentry.WithAttributes(attributes...))
	meter.Distribution("lambda.invocation.duration", durationMs,
		sentry.WithUnit(sentry.UnitMillisecond), sentry.WithAttributes(attributes...))
}

func hubFrom(ctx context.Context) *sentry.Hub {
	if hub := sentry.GetHubFromContext(ctx); hub != nil {
		return hub
	}
	return sentry.CurrentHub()
}

func applyTags(set func(key, value string), options config.Observability, tags map[string]string) {
	for key, value := range baseTags(options) {
		set(key, value)
	}
	for key, value := range tags {
		set(key, value)
	}
}

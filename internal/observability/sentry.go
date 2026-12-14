package observability

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/getsentry/sentry-go/attribute"
	"github.com/luke-h1/lho-lambda/internal/config"
)

const errorFlushTimeout = 2 * time.Second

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
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              options.SentryDsn,
		Environment:      options.EnvironmentName,
		Release:          options.Version,
		AttachStacktrace: true,
		SampleRate:       1.0,
		MaxBreadcrumbs:   50,
		EnableTracing:    true,
		TracesSampleRate: options.SentryTracesSampleRate,
	})
	if err != nil {
		LogError(context.Background(), "sentry.init_failed", err, options, nil)
		return false
	}
	return true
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
	hub.Flush(errorFlushTimeout)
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
	return transaction.Context(), transaction
}

func recordInvocation(ctx context.Context, metric invocationMetric, options config.Observability) {
	if !ensureSentry(options) {
		return
	}

	attributes := []attribute.Builder{
		attribute.String("service", options.ServiceName),
		attribute.String("environment", options.EnvironmentName),
		attribute.String("version", options.Version),
		attribute.String("git_sha", options.GitSha),
		attribute.String(TagFunction, metric.FunctionName),
		attribute.String(TagOperation, metric.Operation),
		attribute.String(TagRoute, metric.Route),
		attribute.String(TagMethod, metric.Method),
		attribute.String(TagStatusCode, strconv.Itoa(metric.StatusCode)),
		attribute.String(TagOutcome, metric.Outcome),
	}
	if metric.Consumer != "" {
		attributes = append(attributes, attribute.String(TagConsumer, metric.Consumer))
	}

	meter := sentry.NewMeter(ctx)
	meter.Count("lambda.invocation", 1, sentry.WithAttributes(attributes...))
	meter.Distribution("lambda.invocation.duration", metric.DurationMs,
		sentry.WithUnit(sentry.UnitMillisecond), sentry.WithAttributes(attributes...))
}

func hubFrom(ctx context.Context) *sentry.Hub {
	if hub := sentry.GetHubFromContext(ctx); hub != nil {
		return hub
	}
	return sentry.CurrentHub()
}

func applyTags(set func(key, value string), options config.Observability, tags map[string]string) {
	set("service", options.ServiceName)
	set("environment", options.EnvironmentName)
	set("version", options.Version)
	set("git_sha", options.GitSha)
	for key, value := range tags {
		if value != "" {
			set(key, value)
		}
	}
}

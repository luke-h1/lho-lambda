package observability

import (
	"context"
	"math"
	"strconv"
	"time"

	"github.com/aws/aws-lambda-go/lambdacontext"
	"github.com/getsentry/sentry-go"
	"github.com/luke-h1/lho-lambda/internal/config"
)

type Descriptor struct {
	Operation string
	Route     string
	Method    string
	Consumer  string
}

var metricTagKeys = []string{TagFunction, TagOperation, TagRoute, TagMethod, TagConsumer, TagProvider}

type Invocation struct {
	ctx         context.Context
	descriptor  Descriptor
	options     config.Observability
	started     time.Time
	tags        map[string]string
	transaction *sentry.Span
	failed      bool
}

func Begin(ctx context.Context, descriptor Descriptor, options config.Observability) (context.Context, *Invocation) {
	tags := withoutEmpty(map[string]string{
		TagFunction:  lambdacontext.FunctionName,
		TagRequestID: requestID(ctx),
		TagOperation: descriptor.Operation,
		TagRoute:     descriptor.Route,
		TagMethod:    descriptor.Method,
		TagConsumer:  descriptor.Consumer,
	})

	ctx, transaction := startTransaction(ctx, options, descriptor.Method+" "+descriptor.Route, tags)

	return ctx, &Invocation{
		ctx:         ctx,
		descriptor:  descriptor,
		options:     options,
		started:     time.Now(),
		tags:        tags,
		transaction: transaction,
	}
}

func (i *Invocation) SetTag(key, value string) {
	if value == "" {
		return
	}
	i.tags[key] = value
	if i.transaction != nil {
		i.transaction.SetTag(key, value)
	}
}

func (i *Invocation) RecordFailure(err error) {
	i.failed = true
	LogError(i.ctx, i.event()+".error", err, i.options, i.logFields())
	captureException(i.ctx, err, i.options, i.tags)
}

func (i *Invocation) Complete(statusCode int, outcome string) {
	duration := float64(time.Since(i.started).Microseconds()) / 1000
	switch {
	case i.failed:
		outcome = "error"
	case outcome == "":
		outcome = outcomeFor(statusCode)
	}

	if i.transaction != nil {
		i.transaction.Status = sentry.HTTPtoSpanStatus(statusCode)
		if i.failed {
			i.transaction.Status = sentry.SpanStatusInternalError
		}
		i.transaction.Finish()
	}

	fields := i.logFields()
	fields[TagStatusCode] = statusCode
	fields[TagDurationMs] = math.Round(duration*100) / 100
	fields[TagOutcome] = outcome
	LogInfo(i.ctx, i.event(), i.options, fields)

	metricTags := map[string]string{TagStatusCode: strconv.Itoa(statusCode), TagOutcome: outcome}
	for _, key := range metricTagKeys {
		if value, ok := i.tags[key]; ok {
			metricTags[key] = value
		}
	}
	recordInvocation(i.ctx, duration, i.options, metricTags)

	if i.failed {
		flush(i.ctx, i.options)
	}
}

func (i *Invocation) event() string {
	return i.descriptor.Operation + ".request"
}

func (i *Invocation) logFields() map[string]any {
	fields := make(map[string]any, len(i.tags)+3)
	for key, value := range i.tags {
		fields[key] = value
	}
	return fields
}

func withoutEmpty(tags map[string]string) map[string]string {
	for key, value := range tags {
		if value == "" {
			delete(tags, key)
		}
	}
	return tags
}

func outcomeFor(statusCode int) string {
	switch {
	case statusCode >= 500:
		return "error"
	case statusCode >= 400:
		return "client_error"
	default:
		return "success"
	}
}

func requestID(ctx context.Context) string {
	if lc, ok := lambdacontext.FromContext(ctx); ok {
		return lc.AwsRequestID
	}
	return ""
}

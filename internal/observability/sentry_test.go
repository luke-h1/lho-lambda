package observability

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/getsentry/sentry-go"
	"github.com/luke-h1/lho-lambda/internal/config"
	"github.com/luke-h1/lho-lambda/internal/lastfm"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func lastFmError(t *testing.T, body string) error {
	t.Helper()
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusForbidden,
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})}

	_, err := lastfm.NewClient(httpClient, "key", "user").RecentTracks(context.Background(), 1)
	if err == nil {
		t.Fatalf("Last.fm response %s gave no error", body)
	}
	return fmt.Errorf("fetch now playing: %w", err)
}

func capturedMessages(t *testing.T, errs ...error) []string {
	t.Helper()
	transport := &sentry.MockTransport{}
	clientOptions := sentryClientOptions(config.Observability{SentryDsn: "https://public@example.com/1"})
	clientOptions.Transport = transport

	client, err := sentry.NewClient(clientOptions)
	if err != nil {
		t.Fatalf("create Sentry client: %v", err)
	}
	hub := sentry.NewHub(client, sentry.NewScope())
	for _, captured := range errs {
		hub.CaptureException(captured)
	}

	var messages []string
	for _, event := range transport.Events() {
		messages = append(messages, event.Exception[len(event.Exception)-1].Value)
	}
	return messages
}

func TestSentryIgnoresLastFmProRequired(t *testing.T) {
	proRequired := lastFmError(t, `{"error":33,"message":"Pro Required - The owner of this API key must have an active Pro subscription to call this method"}`)

	if messages := capturedMessages(t, proRequired); len(messages) != 0 {
		t.Fatalf("Sentry got the Pro Required error: %q", messages)
	}
}

func TestSentryKeepsOtherErrors(t *testing.T) {
	invalidKey := lastFmError(t, `{"error":10,"message":"Invalid API key"}`)
	panicked := errors.New("panic: nil map")

	messages := capturedMessages(t, invalidKey, panicked)

	if want := []string{invalidKey.Error(), panicked.Error()}; !slices.Equal(messages, want) {
		t.Fatalf("Sentry got %q, want %q", messages, want)
	}
}

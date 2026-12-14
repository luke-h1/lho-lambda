package observability

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/luke-h1/lho-lambda/internal/config"
)

func LogInfo(ctx context.Context, event string, options config.Observability, fields map[string]any) {
	writeLog(ctx, "info", event, options, fields)
}

func LogError(ctx context.Context, event string, err error, options config.Observability, fields map[string]any) {
	writeLog(ctx, "error", event, options, withError(fields, err))
}

func withError(fields map[string]any, err error) map[string]any {
	enriched := make(map[string]any, len(fields)+2)
	for key, value := range fields {
		enriched[key] = value
	}
	enriched[TagErrorType] = fmt.Sprintf("%T", err)
	enriched[TagErrorMessage] = err.Error()
	return enriched
}

func writeLog(ctx context.Context, level, event string, options config.Observability, fields map[string]any) {
	payload := map[string]any{
		"timestamp": time.Now().UTC().Format(time.RFC3339Nano),
		"level":     level,
		"event":     event,
	}
	for key, value := range baseTags(options) {
		payload[key] = value
	}
	if id := requestID(ctx); id != "" {
		payload[TagRequestID] = id
	}
	for key, value := range fields {
		payload[key] = value
	}

	line, err := json.Marshal(payload)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stdout, `{"level":"error","event":"log.encode_failed","source_event":%q}`+"\n", event)
		return
	}
	_, _ = fmt.Fprintln(os.Stdout, string(line))
}

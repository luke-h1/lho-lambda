package observability

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/luke-h1/lho-lambda/internal/config"
)

var LogOutput io.Writer = os.Stdout

func LogInfo(ctx context.Context, event string, options config.Observability, fields map[string]any) {
	writeLog(ctx, "info", event, options, fields)
}

func LogWarn(ctx context.Context, event string, err error, options config.Observability, fields map[string]any) {
	writeLog(ctx, "warn", event, options, withError(fields, err))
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
		"timestamp":   time.Now().UTC().Format(time.RFC3339Nano),
		"level":       level,
		"event":       event,
		"service":     options.ServiceName,
		"environment": options.EnvironmentName,
		"version":     options.Version,
		"git_sha":     options.GitSha,
	}
	if id := requestID(ctx); id != "" {
		payload[TagRequestID] = id
	}
	for key, value := range fields {
		payload[key] = value
	}

	line, err := json.Marshal(payload)
	if err != nil {
		_, _ = fmt.Fprintf(LogOutput, `{"level":"error","event":"log.encode_failed","source_event":%q}`+"\n", event)
		return
	}
	_, _ = fmt.Fprintln(LogOutput, string(line))
}

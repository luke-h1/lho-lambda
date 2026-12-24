package observability

import "github.com/luke-h1/lho-lambda/internal/config"

const (
	TagService      = "service"
	TagEnvironment  = "environment"
	TagVersion      = "version"
	TagGitSha       = "git_sha"
	TagFunction     = "function"
	TagRequestID    = "request_id"
	TagOperation    = "operation"
	TagRoute        = "route"
	TagMethod       = "method"
	TagConsumer     = "consumer"
	TagProvider     = "provider"
	TagReason       = "reason"
	TagStatusCode   = "status_code"
	TagDurationMs   = "duration_ms"
	TagOutcome      = "outcome"
	TagTimeRange    = "time_range"
	TagErrorType    = "error_type"
	TagErrorMessage = "error_message"
)

func baseTags(options config.Observability) map[string]string {
	return map[string]string{
		TagService:     options.ServiceName,
		TagEnvironment: options.EnvironmentName,
		TagVersion:     options.Version,
		TagGitSha:      options.GitSha,
	}
}

package config

import (
	"errors"
	"strconv"
	"strings"
)

type ListenBrainz struct {
	Username string
}

func (l ListenBrainz) RequireUsername() (string, error) {
	if strings.TrimSpace(l.Username) == "" {
		return "", errors.New("ListenBrainz username not configured. Ensure LISTENBRAINZ_USERNAME is set")
	}
	return l.Username, nil
}

type LastFm struct {
	APIKey   string
	Username string
}

func (l LastFm) Configured() bool {
	return l.APIKey != "" && l.Username != ""
}

type Deployment struct {
	Version    string
	DeployedAt string
	DeployedBy string
	GitSha     string
}

type Observability struct {
	ServiceName            string
	EnvironmentName        string
	Version                string
	GitSha                 string
	SentryDsn              string
	SentryTracesSampleRate float64
}

type Authorizer struct {
	APIKey string
}

func (a Authorizer) RequireAPIKey() (string, error) {
	if strings.TrimSpace(a.APIKey) == "" {
		return "", errors.New("authorizer API key is not configured. Ensure API_KEY is set")
	}
	return a.APIKey, nil
}

func (a AlarmNotifier) RequireDiscordWebhookURL() (string, error) {
	if strings.TrimSpace(a.DiscordWebhookURL) == "" {
		return "", errors.New("discord webhook URL is not configured. Ensure DISCORD_WEBHOOK_URL is set")
	}
	return a.DiscordWebhookURL, nil
}

type Config struct {
	LastFm        LastFm
	ListenBrainz  ListenBrainz
	Deployment    Deployment
	Observability Observability
	Authorizer    Authorizer
	AlarmNotifier AlarmNotifier
}

func FromEnvironment(getenv func(string) string) Config {
	envName := stringOr(getenv, "ENVIRONMENT", "local")
	version := stringOr(getenv, "VERSION", "unknown")
	gitSha := stringOr(getenv, "GIT_SHA", "unknown")

	return Config{
		LastFm: LastFm{
			APIKey:   optional(getenv, "LASTFM_API_KEY"),
			Username: optional(getenv, "LASTFM_USERNAME"),
		},
		ListenBrainz: ListenBrainz{
			Username: optional(getenv, "LISTENBRAINZ_USERNAME"),
		},
		Deployment: Deployment{
			Version:    version,
			DeployedAt: stringOr(getenv, "DEPLOYED_AT", "unknown"),
			DeployedBy: stringOr(getenv, "DEPLOYED_BY", "unknown"),
			GitSha:     gitSha,
		},
		Observability: Observability{
			ServiceName:            stringOr(getenv, "SERVICE_NAME", "now-playing"),
			EnvironmentName:        envName,
			Version:                version,
			GitSha:                 gitSha,
			SentryDsn:              optional(getenv, "SENTRY_DSN"),
			SentryTracesSampleRate: ratio(getenv, "SENTRY_TRACES_SAMPLE_RATE", 0.5),
		},
		Authorizer: Authorizer{
			APIKey: optional(getenv, "API_KEY"),
		},
		AlarmNotifier: AlarmNotifier{
			DiscordWebhookURL: optional(getenv, "DISCORD_WEBHOOK_URL"),
		},
	}
}

func stringOr(getenv func(string) string, key, defaultValue string) string {
	if value := getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func optional(getenv func(string) string, key string) string {
	return strings.TrimSpace(getenv(key))
}

func ratio(getenv func(string) string, key string, defaultValue float64) float64 {
	parsed, err := strconv.ParseFloat(getenv(key), 64)
	if err != nil {
		return defaultValue
	}
	return min(max(parsed, 0), 1)
}

type AlarmNotifier struct {
	DiscordWebhookURL string
}

package config

import (
	"errors"
	"strings"
)

type LastFm struct {
	APIKey   string
	Username string
}

func (l LastFm) Validate() error {
	if l.APIKey == "" || l.Username == "" {
		return errors.New("Last.fm credentials not configured. Ensure LASTFM_API_KEY and LASTFM_USERNAME are set")
	}
	return nil
}

type Spotify struct {
	ClientID     string
	ClientSecret string
	RefreshToken string
}

func (s Spotify) Validate() error {
	if s.ClientID == "" || s.ClientSecret == "" || s.RefreshToken == "" {
		return errors.New("Spotify credentials not configured. Ensure SPOTIFY_CLIENT_ID, SPOTIFY_CLIENT_SECRET and SPOTIFY_REFRESH_TOKEN are set")
	}
	return nil
}

type Deployment struct {
	Version    string
	DeployedAt string
	DeployedBy string
	GitSha     string
}

type Observability struct {
	ServiceName     string
	EnvironmentName string
	Version         string
	GitSha          string
	SentryDsn       string
}

type Authorizer struct {
	APIKey string
}

func (a AlarmNotifier) RequireDiscordWebhookURL() (string, error) {
	if a.DiscordWebhookURL == "" {
		return "", errors.New("discord webhook URL is not configured. Ensure DISCORD_WEBHOOK_URL is set")
	}
	return a.DiscordWebhookURL, nil
}

type Config struct {
	LastFm        LastFm
	Spotify       Spotify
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
		Spotify: Spotify{
			ClientID:     optional(getenv, "SPOTIFY_CLIENT_ID"),
			ClientSecret: optional(getenv, "SPOTIFY_CLIENT_SECRET"),
			RefreshToken: optional(getenv, "SPOTIFY_REFRESH_TOKEN"),
		},
		Deployment: Deployment{
			Version:    version,
			DeployedAt: stringOr(getenv, "DEPLOYED_AT", "unknown"),
			DeployedBy: stringOr(getenv, "DEPLOYED_BY", "unknown"),
			GitSha:     gitSha,
		},
		Observability: Observability{
			ServiceName:     stringOr(getenv, "SERVICE_NAME", "now-playing"),
			EnvironmentName: envName,
			Version:         version,
			GitSha:          gitSha,
			SentryDsn:       optional(getenv, "SENTRY_DSN"),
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

type AlarmNotifier struct {
	DiscordWebhookURL string
}

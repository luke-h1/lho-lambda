package api

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/luke-h1/lho-lambda/internal/config"
	"github.com/luke-h1/lho-lambda/internal/lastfm"
	"github.com/luke-h1/lho-lambda/internal/listenbrainz"
	"github.com/luke-h1/lho-lambda/internal/observability"
	"github.com/luke-h1/lho-lambda/internal/spotify"
)

var knownStages = []string{"/test", "/staging", "/live", "/prod"}

var timeRanges = []string{"short_term", "medium_term", "long_term"}

const responseReserve = 500 * time.Millisecond

type Handler struct {
	deployment    config.Deployment
	observability config.Observability
	service       *service
}

func NewHandler(deployment config.Deployment, options config.Observability, source trackSource, oembed thumbnailFetcher) *Handler {
	return &Handler{
		deployment:    deployment,
		observability: options,
		service:       newService(source, oembed, options),
	}
}

func NewDefaultHandler(cfg config.Config) (*Handler, error) {
	httpClient := NewHTTPClient()
	source, err := newTrackSource(cfg, httpClient)
	if err != nil {
		return nil, err
	}
	return NewHandler(
		cfg.Deployment,
		cfg.Observability,
		source,
		spotify.NewOEmbedClient(httpClient, spotify.DefaultOEmbedBaseURL)), nil
}

func newTrackSource(cfg config.Config, httpClient *http.Client) (trackSource, error) {
	if cfg.LastFm.Configured() {
		return lastFmSource{client: lastfm.NewClient(httpClient, lastfm.DefaultBaseURL, cfg.LastFm.APIKey, cfg.LastFm.Username)}, nil
	}
	username, err := cfg.ListenBrainz.RequireUsername()
	if err != nil {
		return nil, fmt.Errorf("%w, or set LASTFM_API_KEY and LASTFM_USERNAME", err)
	}
	return listenBrainzSource{client: listenbrainz.NewClient(httpClient, listenbrainz.DefaultBaseURL, username)}, nil
}

func NewHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: 2 * time.Second}).DialContext
	transport.IdleConnTimeout = 2 * time.Minute
	transport.MaxIdleConnsPerHost = albumArtConcurrency
	return &http.Client{Transport: transport, Timeout: 10 * time.Second}
}

func (h *Handler) Handle(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	ctx, cancel := reserveResponseTime(ctx)
	defer cancel()

	method := request.RequestContext.HTTP.Method
	path := normalisePath(request.RawPath)

	ctx, invocation := observability.Begin(ctx, observability.Descriptor{
		Operation: "api",
		Route:     path,
		Method:    method,
		Consumer:  config.NormaliseConsumer(headerValue(request.Headers, "x-consumer")),
	}, h.observability)

	response, err := h.route(ctx, invocation, method, path, request.RawQueryString)
	if err != nil {
		invocation.RecordFailure(err)
		response = errorResponse(http.StatusInternalServerError, "Internal Server Error")
	}

	invocation.Complete(response.StatusCode, "")
	return response, nil
}

func reserveResponseTime(ctx context.Context) (context.Context, context.CancelFunc) {
	deadline, ok := ctx.Deadline()
	if !ok {
		return context.WithCancel(ctx)
	}
	return context.WithDeadline(ctx, deadline.Add(-responseReserve))
}

func (h *Handler) route(ctx context.Context, invocation *observability.Invocation, method, path, rawQuery string) (events.APIGatewayV2HTTPResponse, error) {
	if !isSupportedMethod(method, path) {
		return errorResponse(http.StatusNotFound, "Not Found"), nil
	}

	query, _ := url.ParseQuery(rawQuery)
	invocation.SetTag(observability.TagProvider, h.service.source.Name())

	switch path {
	case "/api/health":
		return jsonResponse(HealthResponse{Status: "OK"}, 0)

	case "/api/version":
		return jsonResponse(VersionResponse{
			Version:    h.deployment.Version,
			DeployedAt: h.deployment.DeployedAt,
			DeployedBy: h.deployment.DeployedBy,
			GitSha:     h.deployment.GitSha,
		}, 0)

	case "/api/now-playing":
		nowPlaying, err := h.service.NowPlaying(ctx)
		if err != nil {
			invocation.RecordFailure(err)
			nowPlaying = NowPlayingResponse{Status: http.StatusInternalServerError}
		}
		return jsonResponse(nowPlaying, 3)

	case "/api/recent-tracks":
		tracks, err := h.service.RecentTracks(ctx, parseLimit(query, 10))
		if err != nil {
			return events.APIGatewayV2HTTPResponse{}, err
		}
		return jsonResponse(RecentTracksResponse{Tracks: tracks}, 30)

	case "/api/top-tracks":
		timeRange := query.Get("time_range")
		if !slices.Contains(timeRanges, timeRange) {
			timeRange = "medium_term"
		}
		invocation.SetTag(observability.TagTimeRange, timeRange)

		tracks, err := h.service.TopTracks(ctx, timeRange, parseLimit(query, 20))
		if err != nil {
			return events.APIGatewayV2HTTPResponse{}, err
		}
		return jsonResponse(TopTracksResponse{Tracks: tracks}, 300)
	default:
		return errorResponse(http.StatusNotFound, "Not Found"), nil
	}
}

func parseLimit(query url.Values, fallback int) int {
	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil {
		return fallback
	}
	return min(max(limit, 1), 50)
}

func normalisePath(rawPath string) string {
	path := rawPath
	if path == "" {
		path = "/"
	}

	for _, stage := range knownStages {
		if path == stage {
			path = "/"
			break
		}
		if strings.HasPrefix(path, stage+"/") {
			path = path[len(stage):]
			break
		}
	}

	return path
}

func headerValue(headers map[string]string, key string) string {
	for headerKey, value := range headers {
		if strings.EqualFold(headerKey, key) {
			return value
		}
	}
	return ""
}

func isSupportedMethod(method, path string) bool {
	if strings.EqualFold(method, http.MethodGet) {
		return true
	}
	return strings.EqualFold(method, http.MethodHead) && path == "/api/health"
}

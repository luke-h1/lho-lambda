package api

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/luke-h1/lho-lambda/internal/config"
	"github.com/luke-h1/lho-lambda/internal/listenbrainz"
	"github.com/luke-h1/lho-lambda/internal/observability"
	"github.com/luke-h1/lho-lambda/internal/spotify"
)

var knownStages = []string{"/test", "/staging", "/live", "/prod"}

var timeRanges = map[string]string{
	"short_term":  "month",
	"medium_term": "half_yearly",
	"long_term":   "all_time",
}

const responseReserve = 500 * time.Millisecond

type Handler struct {
	deployment    config.Deployment
	observability config.Observability
	service       *service
}

func NewHandler(deployment config.Deployment, options config.Observability, listenBrainz listenBrainzClient, oembed thumbnailFetcher) *Handler {
	return &Handler{
		deployment:    deployment,
		observability: options,
		service:       newService(listenBrainz, oembed, options),
	}
}

func NewDefaultHandler(cfg config.Config) (*Handler, error) {
	username, err := cfg.ListenBrainz.RequireUsername()
	if err != nil {
		return nil, err
	}
	httpClient := NewHTTPClient()
	return NewHandler(
		cfg.Deployment,
		cfg.Observability,
		listenbrainz.NewClient(httpClient, listenbrainz.DefaultBaseURL, username),
		spotify.NewOEmbedClient(httpClient, spotify.DefaultOEmbedBaseURL)), nil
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
		if _, ok := timeRanges[timeRange]; !ok {
			timeRange = "medium_term"
		}
		invocation.SetTag(observability.TagTimeRange, timeRange)

		tracks, err := h.service.TopTracks(ctx, timeRanges[timeRange], parseLimit(query, 20))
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

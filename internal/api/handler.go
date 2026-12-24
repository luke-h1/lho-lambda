package api

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/luke-h1/lho-lambda/internal/config"
	"github.com/luke-h1/lho-lambda/internal/lastfm"
	"github.com/luke-h1/lho-lambda/internal/observability"
	"github.com/luke-h1/lho-lambda/internal/spotify"
)

var knownStages = []string{"/test", "/staging", "/live", "/prod"}

const responseReserve = 500 * time.Millisecond

type Handler struct {
	deployment    config.Deployment
	observability config.Observability
	services      map[provider]*service
}

func NewHandler(cfg config.Config) (*Handler, error) {
	return newHandler(cfg, newHTTPClient())
}

func newHandler(cfg config.Config, httpClient *http.Client) (*Handler, error) {
	if err := cfg.LastFm.Validate(); err != nil {
		return nil, err
	}

	return &Handler{
		deployment:    cfg.Deployment,
		observability: cfg.Observability,
		services: map[provider]*service{
			lastFmProvider: {
				source: lastFmSource{lastfm.NewClient(httpClient, cfg.LastFm.APIKey, cfg.LastFm.Username)},
			},
			spotifyProvider: {source: spotifySource{spotify.NewClient(httpClient, cfg.Spotify)}},
		},
	}, nil
}

func (h *Handler) selectService(invocation *observability.Invocation, query url.Values) *service {
	selected := parseProvider(query.Get("provider"))
	invocation.SetTag(observability.TagProvider, string(selected))
	return h.services[selected]
}

func newHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: 2 * time.Second}).DialContext
	transport.IdleConnTimeout = 2 * time.Minute
	return &http.Client{Transport: transport, Timeout: 10 * time.Second}
}

func (h *Handler) Handle(ctx context.Context, request events.APIGatewayV2HTTPRequest) (response events.APIGatewayV2HTTPResponse, err error) {
	ctx, cancel := reserveResponseTime(ctx)
	defer cancel()

	method := request.RequestContext.HTTP.Method
	path := normalisePath(request.RawPath)

	ctx, invocation := observability.Begin(ctx, observability.Descriptor{
		Operation: "api",
		Route:     path,
		Method:    method,
		Consumer:  config.ConsumerFromHeaders(request.Headers),
	}, h.observability)

	defer func() {
		if recovered := recover(); recovered != nil {
			invocation.RecordFailure(fmt.Errorf("panic: %v", recovered))
			response = errorResponse(http.StatusInternalServerError, "Internal Server Error")
		}
		invocation.Complete(response.StatusCode, "")
	}()

	return h.route(ctx, invocation, method, path, request.RawQueryString), nil
}

func reserveResponseTime(ctx context.Context) (context.Context, context.CancelFunc) {
	deadline, ok := ctx.Deadline()
	if !ok {
		return context.WithCancel(ctx)
	}
	return context.WithDeadline(ctx, deadline.Add(-responseReserve))
}

type routeHandler func(h *Handler, ctx context.Context, invocation *observability.Invocation, query url.Values) events.APIGatewayV2HTTPResponse

var routes = map[string]routeHandler{
	"/api/health":        (*Handler).health,
	"/api/version":       (*Handler).version,
	"/api/now-playing":   (*Handler).nowPlaying,
	"/api/recent-tracks": (*Handler).recentTracks,
	"/api/top-tracks":    (*Handler).topTracks,
}

func (h *Handler) route(ctx context.Context, invocation *observability.Invocation, method, path, rawQuery string) events.APIGatewayV2HTTPResponse {
	handle, ok := routes[path]
	if !ok || !isSupportedMethod(method, path) {
		return errorResponse(http.StatusNotFound, "Not Found")
	}
	query, _ := url.ParseQuery(rawQuery)
	return handle(h, ctx, invocation, query)
}

func (h *Handler) health(context.Context, *observability.Invocation, url.Values) events.APIGatewayV2HTTPResponse {
	return jsonResponse(HealthResponse{Status: "OK"}, 0)
}

func (h *Handler) version(context.Context, *observability.Invocation, url.Values) events.APIGatewayV2HTTPResponse {
	return jsonResponse(VersionResponse{
		Version:    h.deployment.Version,
		DeployedAt: h.deployment.DeployedAt,
		DeployedBy: h.deployment.DeployedBy,
		GitSha:     h.deployment.GitSha,
	}, 0)
}

func (h *Handler) nowPlaying(ctx context.Context, invocation *observability.Invocation, query url.Values) events.APIGatewayV2HTTPResponse {
	nowPlaying, err := h.selectService(invocation, query).NowPlaying(ctx)
	if err != nil {
		invocation.RecordFailure(err)
		return jsonResponse(NowPlayingResponse{Status: http.StatusInternalServerError}, 0)
	}
	return jsonResponse(nowPlaying, 3)
}

func (h *Handler) recentTracks(ctx context.Context, invocation *observability.Invocation, query url.Values) events.APIGatewayV2HTTPResponse {
	tracks, err := h.selectService(invocation, query).RecentTracks(ctx, parseLimit(query, 10))
	if err != nil {
		invocation.RecordFailure(err)
		return jsonResponse(RecentTracksResponse{Tracks: []RecentTrack{}}, 0)
	}
	return jsonResponse(RecentTracksResponse{Tracks: tracks}, 30)
}

func (h *Handler) topTracks(ctx context.Context, invocation *observability.Invocation, query url.Values) events.APIGatewayV2HTTPResponse {
	timeRange := parseTimeRange(query.Get("time_range"))
	invocation.SetTag(observability.TagTimeRange, string(timeRange))
	tracks, err := h.selectService(invocation, query).TopTracks(ctx, timeRange, parseLimit(query, 20))
	if err != nil {
		invocation.RecordFailure(err)
		return jsonResponse(TopTracksResponse{Tracks: []TopTrack{}}, 0)
	}
	return jsonResponse(TopTracksResponse{Tracks: tracks}, 300)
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

func isSupportedMethod(method, path string) bool {
	if strings.EqualFold(method, http.MethodGet) {
		return true
	}
	return strings.EqualFold(method, http.MethodHead) && path == "/api/health"
}

package lastfm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	DefaultBaseURL  = "https://ws.audioscrobbler.com/2.0/"
	maxResponseSize = 2 << 20
)

const (
	errorInvalidParameters = 6
	errorInvalidAPIKey     = 10
	errorLoginRequired     = 17
	errorProRequired       = 33
)

type ServiceError struct {
	StatusCode int
	Code       int
	Message    string
}

func (e *ServiceError) Error() string {
	return e.Message
}

type Client struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
	username   string
}

func NewClient(httpClient *http.Client, baseURL, apiKey, username string) *Client {
	return &Client{httpClient: httpClient, baseURL: baseURL, apiKey: apiKey, username: username}
}

func (c *Client) RecentTracks(ctx context.Context, limit int) ([]Track, error) {
	var response recentTracksResponse
	query := url.Values{"method": {"user.getrecenttracks"}, "limit": {fmt.Sprint(limit)}}
	if err := c.get(ctx, query, &response); err != nil {
		return nil, err
	}
	return response.RecentTracks.Tracks, nil
}

func (c *Client) TopTracks(ctx context.Context, period string, limit int) ([]TopTrack, error) {
	var response topTracksResponse
	query := url.Values{"method": {"user.gettoptracks"}, "period": {period}, "limit": {fmt.Sprint(limit)}}
	if err := c.get(ctx, query, &response); err != nil {
		return nil, err
	}
	return response.TopTracks.Tracks, nil
}

func (c *Client) get(ctx context.Context, query url.Values, target any) error {
	query.Set("user", c.username)
	query.Set("api_key", c.apiKey)
	query.Set("format", "json")

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"?"+query.Encode(), nil)
	if err != nil {
		return fmt.Errorf("build last.fm request: %w", err)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("call last.fm: %w", redactAPIKey(err, c.apiKey))
	}
	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize))
	if err != nil {
		return fmt.Errorf("read last.fm response: %w", err)
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return &ServiceError{StatusCode: response.StatusCode, Message: "Empty response from Last.fm API"}
	}

	var apiError errorResponse
	if json.Unmarshal(body, &apiError) == nil && apiError.Error != 0 {
		return &ServiceError{StatusCode: response.StatusCode, Code: apiError.Error, Message: c.describeError(apiError)}
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return &ServiceError{StatusCode: response.StatusCode, Message: fmt.Sprintf("Last.fm HTTP error %d: %q", response.StatusCode, snippet(body))}
	}

	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("decode last.fm response (HTTP %d, %s): %q: %w", response.StatusCode, response.Header.Get("Content-Type"), snippet(body), err)
	}
	return nil
}

func (c *Client) describeError(apiError errorResponse) string {
	switch apiError.Error {
	case errorInvalidParameters:
		return fmt.Sprintf("Last.fm rejected the request for user '%s': %s. Check that LASTFM_USERNAME is an existing Last.fm account.", c.username, apiError.Message)
	case errorInvalidAPIKey:
		return fmt.Sprintf("Last.fm rejected the API key: %s. Check LASTFM_API_KEY.", apiError.Message)
	case errorLoginRequired:
		return fmt.Sprintf("Last.fm account '%s' hides its recent listening, so the API cannot read recent tracks or now playing. Disable 'Hide recent listening information' in the account's privacy settings.", c.username)
	case errorProRequired:
		return fmt.Sprintf("Last.fm requires an active Pro subscription on the account that owns LASTFM_API_KEY: %s", apiError.Message)
	default:
		return fmt.Sprintf("Last.fm error %d: %s", apiError.Error, apiError.Message)
	}
}

func redactAPIKey(err error, apiKey string) error {
	var urlErr *url.Error
	if apiKey != "" && errors.As(err, &urlErr) {
		urlErr.URL = strings.ReplaceAll(urlErr.URL, apiKey, "REDACTED")
	}
	return err
}

func snippet(body []byte) string {
	const limit = 300
	if len(body) > limit {
		return string(body[:limit])
	}
	return string(body)
}

package listenbrainz

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	DefaultBaseURL  = "https://api.listenbrainz.org/1/"
	maxResponseSize = 2 << 20
)

type ServiceError struct {
	StatusCode int
	Message    string
}

func (e *ServiceError) Error() string {
	return e.Message
}

type Client struct {
	httpClient *http.Client
	baseURL    string
	username   string
}

func NewClient(httpClient *http.Client, baseURL, username string) *Client {
	return &Client{httpClient: httpClient, baseURL: strings.TrimSuffix(baseURL, "/"), username: username}
}

func (c *Client) get(ctx context.Context, pathFormat string, query url.Values, target any) error {
	requestURL := c.baseURL + fmt.Sprintf(pathFormat, url.PathEscape(c.username))

	if len(query) > 0 {
		requestURL += "?" + query.Encode()
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)

	if err != nil {
		return fmt.Errorf("build listenbrainz request: %w", err)
	}

	response, err := c.httpClient.Do(request)

	if err != nil {
		return fmt.Errorf("call listenbrainz: %w", err)
	}

	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize))

	if err != nil {
		return fmt.Errorf("read listenbrainz response: %w", err)
	}

	switch {
	case response.StatusCode == http.StatusNoContent:
		return nil
	case response.StatusCode < 200 || response.StatusCode > 299:
		return &ServiceError{StatusCode: response.StatusCode, Message: c.describeError(response.StatusCode, body)}
	case len(strings.TrimSpace(string(body))) == 0:
		return &ServiceError{StatusCode: response.StatusCode, Message: "Empty response from ListenBrainz API"}
	}

	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("decode listenbrainz response (HTTP %d, %s): %q: %w", response.StatusCode, response.Header.Get("Content-Type"), snippet(body), err)
	}
	return nil
}

func (c *Client) describeError(statusCode int, body []byte) string {
	message := string(body)
	var apiError errorResponse
	if json.Unmarshal(body, &apiError) == nil && apiError.Error != "" {
		message = apiError.Error
	}

	if statusCode == http.StatusNotFound {
		return fmt.Sprintf("ListenBrainz cannot find user '%s': %s. Check LISTENBRAINZ_USERNAME.", c.username, message)
	}
	return fmt.Sprintf("ListenBrainz HTTP error %d: %s", statusCode, message)
}

func (c *Client) PlayingNow(ctx context.Context) (*Listen, error) {
	var response listensResponse

	if err := c.get(ctx, "/user/%s/playing-now", nil, &response); err != nil {
		return nil, err
	}

	if len(response.Payload.Listens) == 0 {
		return nil, nil
	}

	return &response.Payload.Listens[0], nil
}

func (c *Client) Listens(ctx context.Context, count int) ([]Listen, error) {
	query := url.Values{"count": {fmt.Sprint(count)}}
	var response listensResponse
	if err := c.get(ctx, "/user/%s/listens", query, &response); err != nil {
		return nil, err
	}
	return response.Payload.Listens, nil
}

func (c *Client) TopRecordings(ctx context.Context, statsRange string, count int) ([]TopRecording, error) {
	query := url.Values{"range": {statsRange}, "count": {fmt.Sprint(count)}}
	var response topRecordingsResponse
	if err := c.get(ctx, "/stats/user/%s/recordings", query, &response); err != nil {
		return nil, err
	}
	return response.Payload.Recordings, nil
}

func snippet(body []byte) string {
	const limit = 300
	if len(body) > limit {
		return string(body[:limit])
	}
	return string(body)
}

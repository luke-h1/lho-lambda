package spotify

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
	DefaultOEmbedBaseURL = "https://open.spotify.com"
	maxResponseSize      = 64 << 10
)

type OEmbedClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewOEmbedClient(httpClient *http.Client, baseURL string) *OEmbedClient {
	return &OEmbedClient{httpClient: httpClient, baseURL: strings.TrimSuffix(baseURL, "/")}
}

func IsTrackURL(value string) bool {
	return strings.HasPrefix(value, "https://open.spotify.com/track/")
}

func (c *OEmbedClient) ThumbnailURL(ctx context.Context, trackURL string) (string, error) {
	requestURL := c.baseURL + "/oembed?url=" + url.QueryEscape(trackURL)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return "", fmt.Errorf("build spotify oEmbed request: %w", err)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("call spotify oEmbed: %w", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode < 200 || response.StatusCode > 299 {
		return "", fmt.Errorf("spotify oEmbed returned %d", response.StatusCode)
	}

	var body struct {
		ThumbnailURL string `json:"thumbnail_url"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseSize)).Decode(&body); err != nil {
		return "", fmt.Errorf("decode spotify oEmbed response: %w", err)
	}
	return body.ThumbnailURL, nil
}

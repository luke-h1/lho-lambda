package spotify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/luke-h1/lho-lambda/internal/config"
)

const (
	apiURL            = "https://api.spotify.com/v1"
	tokenURL          = "https://accounts.spotify.com/api/token"
	requiredScopes    = "user-read-currently-playing, user-read-recently-played and user-top-read"
	maxResponseSize   = 2 << 20
	tokenExpiryMargin = time.Minute
)

type Client struct {
	httpClient  *http.Client
	credentials config.Spotify

	mu                 sync.Mutex
	accessToken        string
	accessTokenExpires time.Time
}

func NewClient(httpClient *http.Client, credentials config.Spotify) *Client {
	return &Client{httpClient: httpClient, credentials: credentials}
}

func (c *Client) CurrentlyPlaying(ctx context.Context) (*Track, error) {
	var response currentlyPlayingResponse
	if err := c.get(ctx, "/me/player/currently-playing", nil, &response); err != nil {
		return nil, err
	}
	if !response.IsPlaying {
		return nil, nil
	}
	return response.Item, nil
}

func (c *Client) RecentlyPlayed(ctx context.Context, limit int) ([]PlayedTrack, error) {
	var response recentlyPlayedResponse
	query := url.Values{"limit": {strconv.Itoa(limit)}}
	if err := c.get(ctx, "/me/player/recently-played", query, &response); err != nil {
		return nil, err
	}
	return response.Items, nil
}

func (c *Client) TopTracks(ctx context.Context, timeRange string, limit int) ([]Track, error) {
	var response topTracksResponse
	query := url.Values{"time_range": {timeRange}, "limit": {strconv.Itoa(limit)}}
	if err := c.get(ctx, "/me/top/tracks", query, &response); err != nil {
		return nil, err
	}
	return response.Items, nil
}

func (c *Client) get(ctx context.Context, path string, query url.Values, target any) error {
	status, body, err := c.getWithAccessToken(ctx, path, query)
	if status == http.StatusUnauthorized {
		status, body, err = c.getWithAccessToken(ctx, path, query)
	}
	if err != nil {
		return err
	}
	switch status {
	case http.StatusOK:
	case http.StatusNoContent:
		return nil
	default:
		return describeAPIError(status, body)
	}

	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("decode Spotify response: %.300q: %w", body, err)
	}
	return nil
}

func (c *Client) getWithAccessToken(ctx context.Context, path string, query url.Values) (status int, body []byte, err error) {
	accessToken, err := c.validAccessToken(ctx)
	if err != nil {
		return 0, nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL+path+"?"+query.Encode(), nil)
	if err != nil {
		return 0, nil, fmt.Errorf("build Spotify request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+accessToken)

	status, body, err = c.do(request)
	if status == http.StatusUnauthorized {
		c.discardAccessToken(accessToken)
	}
	return status, body, err
}

func (c *Client) validAccessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.accessToken != "" && time.Now().Before(c.accessTokenExpires) {
		return c.accessToken, nil
	}
	if err := c.credentials.Validate(); err != nil {
		return "", err
	}

	token, err := c.refresh(ctx)
	if err != nil {
		return "", err
	}
	c.accessToken = token.AccessToken
	c.accessTokenExpires = time.Now().Add(time.Duration(token.ExpiresIn)*time.Second - tokenExpiryMargin)
	if token.RefreshToken != "" {
		c.credentials.RefreshToken = token.RefreshToken
	}
	return c.accessToken, nil
}

func (c *Client) discardAccessToken(rejected string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.accessToken == rejected {
		c.accessToken = ""
	}
}

func (c *Client) refresh(ctx context.Context) (tokenResponse, error) {
	form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {c.credentials.RefreshToken}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return tokenResponse{}, fmt.Errorf("build Spotify token request: %w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetBasicAuth(c.credentials.ClientID, c.credentials.ClientSecret)

	status, body, err := c.do(request)
	if err != nil {
		return tokenResponse{}, err
	}
	if status != http.StatusOK {
		return tokenResponse{}, describeTokenError(status, body)
	}

	var token tokenResponse
	if err := json.Unmarshal(body, &token); err != nil {
		return tokenResponse{}, fmt.Errorf("decode Spotify token response: %w", err)
	}
	if token.AccessToken == "" {
		return tokenResponse{}, errors.New("Spotify token response has no access token")
	}
	return token, nil
}

func (c *Client) do(request *http.Request) (status int, body []byte, err error) {
	response, err := c.httpClient.Do(request)
	if err != nil {
		return 0, nil, fmt.Errorf("call Spotify: %w", err)
	}
	defer func() { _ = response.Body.Close() }()

	body, err = io.ReadAll(io.LimitReader(response.Body, maxResponseSize))
	if err != nil {
		return 0, nil, fmt.Errorf("read Spotify response: %w", err)
	}
	return response.StatusCode, body, nil
}

func describeTokenError(status int, body []byte) error {
	var tokenError tokenErrorResponse
	_ = json.Unmarshal(body, &tokenError)
	switch tokenError.Error {
	case "invalid_grant":
		return fmt.Errorf("Spotify rejected the refresh token: %s. A refresh token expires 180 days after authorization. Authorize the app again and replace SPOTIFY_REFRESH_TOKEN", tokenError.Description)
	case "invalid_client":
		return fmt.Errorf("Spotify rejected the client credentials: %s. Check SPOTIFY_CLIENT_ID and SPOTIFY_CLIENT_SECRET", tokenError.Description)
	default:
		return fmt.Errorf("Spotify token HTTP error %d: %.300q", status, body)
	}
}

func describeAPIError(status int, body []byte) error {
	if status == http.StatusForbidden {
		return fmt.Errorf("Spotify refused the request: %.300q. Check that SPOTIFY_REFRESH_TOKEN has the scopes %s, and that the owner of the app has Spotify Premium", body, requiredScopes)
	}
	return fmt.Errorf("Spotify HTTP error %d: %.300q", status, body)
}

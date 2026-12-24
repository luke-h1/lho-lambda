package api

import (
	"context"
	"strings"
)

type provider string

const (
	lastFmProvider  provider = "lastfm"
	spotifyProvider provider = "spotify"
)

func parseProvider(value string) provider {
	if strings.EqualFold(value, string(spotifyProvider)) {
		return spotifyProvider
	}
	return lastFmProvider
}

type musicSource interface {
	NowPlaying(ctx context.Context) (*RecentTrack, error)
	RecentTracks(ctx context.Context, limit int) ([]RecentTrack, error)
	TopTracks(ctx context.Context, timeRange timeRange, limit int) ([]TopTrack, error)
}

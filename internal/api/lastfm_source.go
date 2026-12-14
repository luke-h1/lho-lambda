package api

import (
	"context"
	"strconv"

	"github.com/luke-h1/lho-lambda/internal/lastfm"
)

var lastFmPeriods = map[string]string{
	"short_term":  "1month",
	"medium_term": "6month",
	"long_term":   "overall",
}

type lastFmClient interface {
	RecentTracks(ctx context.Context, limit int) ([]lastfm.Track, error)
	TopTracks(ctx context.Context, period string, limit int) ([]lastfm.TopTrack, error)
}

type lastFmSource struct {
	client lastFmClient
}

func (s lastFmSource) Name() string {
	return "lastfm"
}

func (s lastFmSource) NowPlaying(ctx context.Context) (*RecentTrack, error) {
	tracks, err := s.client.RecentTracks(ctx, 1)
	if err != nil || len(tracks) == 0 || !tracks[0].IsNowPlaying() {
		return nil, err
	}
	track := fromLastFmTrack(tracks[0])
	return &track, nil
}

func (s lastFmSource) RecentTracks(ctx context.Context, limit int) ([]RecentTrack, error) {
	scrobbles, err := s.client.RecentTracks(ctx, limit)
	if err != nil {
		return nil, err
	}

	tracks := make([]RecentTrack, 0, limit)
	for _, scrobble := range scrobbles {
		if len(tracks) == limit {
			break
		}
		tracks = append(tracks, fromLastFmTrack(scrobble))
	}
	return tracks, nil
}

func (s lastFmSource) TopTracks(ctx context.Context, timeRange string, limit int) ([]TopTrack, error) {
	topTracks, err := s.client.TopTracks(ctx, lastFmPeriods[timeRange], limit)
	if err != nil {
		return nil, err
	}

	tracks := make([]TopTrack, 0, len(topTracks))
	for _, track := range topTracks {
		tracks = append(tracks, TopTrack{
			Title:         track.Name,
			Artist:        track.Artist.Name,
			AlbumImageURL: lastfm.LargestImageURL(track.Images),
			SongURL:       track.URL,
		})
	}
	return tracks, nil
}

func fromLastFmTrack(track lastfm.Track) RecentTrack {
	nowPlaying := track.IsNowPlaying()
	var playedAt *int64
	if track.Date != nil && !nowPlaying {
		if uts, err := strconv.ParseInt(track.Date.Uts, 10, 64); err == nil {
			playedAt = &uts
		}
	}

	return RecentTrack{
		Title:         track.Name,
		Artist:        track.Artist.Text,
		Album:         track.Album.Text,
		AlbumImageURL: lastfm.LargestImageURL(track.Images),
		SongURL:       track.URL,
		NowPlaying:    nowPlaying,
		PlayedAt:      playedAt,
	}
}

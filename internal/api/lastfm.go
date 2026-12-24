package api

import (
	"context"

	"github.com/luke-h1/lho-lambda/internal/lastfm"
)

var lastFmPeriods = map[timeRange]string{
	shortTerm:  "1month",
	mediumTerm: "6month",
	longTerm:   "overall",
}

type lastFmSource struct {
	client *lastfm.Client
}

func (s lastFmSource) NowPlaying(ctx context.Context) (*RecentTrack, error) {
	tracks, err := s.RecentTracks(ctx, 1)
	if err != nil {
		return nil, err
	}

	if len(tracks) == 0 || !tracks[0].NowPlaying {
		return nil, nil
	}

	return &tracks[0], nil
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

func (s lastFmSource) TopTracks(ctx context.Context, timeRange timeRange, limit int) ([]TopTrack, error) {
	topTracks, err := s.client.TopTracks(ctx, lastFmPeriods[timeRange], limit)

	if err != nil {
		return nil, err
	}

	tracks := make([]TopTrack, 0, len(topTracks))

	for _, track := range topTracks {
		tracks = append(tracks, fromLastFmTopTrack(track))
	}
	return tracks, nil
}

func fromLastFmTrack(track lastfm.Track) RecentTrack {
	nowPlaying := track.IsNowPlaying()
	var playedAt *int64
	if track.Date != nil && !nowPlaying {
		playedAt = &track.Date.Uts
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

func fromLastFmTopTrack(track lastfm.TopTrack) TopTrack {
	return TopTrack{
		Title:         track.Name,
		Artist:        track.Artist.Name,
		AlbumImageURL: lastfm.LargestImageURL(track.Images),
		SongURL:       track.URL,
	}
}

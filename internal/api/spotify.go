package api

import (
	"context"
	"strings"

	"github.com/luke-h1/lho-lambda/internal/spotify"
)

type spotifySource struct {
	client *spotify.Client
}

func (s spotifySource) NowPlaying(ctx context.Context) (*RecentTrack, error) {
	current, err := s.client.CurrentlyPlaying(ctx)
	if err != nil || current == nil {
		return nil, err
	}
	track := fromSpotifyTrack(*current)
	track.NowPlaying = true
	return &track, nil
}

func (s spotifySource) RecentTracks(ctx context.Context, limit int) ([]RecentTrack, error) {
	nowPlaying, err := s.NowPlaying(ctx)
	if err != nil {
		return nil, err
	}

	played, err := s.client.RecentlyPlayed(ctx, limit)
	if err != nil {
		return nil, err
	}

	tracks := make([]RecentTrack, 0, len(played)+1)

	if nowPlaying != nil {
		tracks = append(tracks, *nowPlaying)
	}

	for _, item := range played {
		track := fromSpotifyTrack(item.Track)
		track.PlayedAt = new(item.PlayedAt.Unix())
		tracks = append(tracks, track)
	}
	return tracks[:min(limit, len(tracks))], nil
}

func (s spotifySource) TopTracks(ctx context.Context, timeRange timeRange, limit int) ([]TopTrack, error) {
	topTracks, err := s.client.TopTracks(ctx, string(timeRange), limit)
	if err != nil {
		return nil, err
	}

	tracks := make([]TopTrack, 0, len(topTracks))
	for _, item := range topTracks {
		track := fromSpotifyTrack(item)
		tracks = append(tracks, TopTrack{
			Title:         track.Title,
			Artist:        track.Artist,
			Album:         track.Album,
			AlbumImageURL: track.AlbumImageURL,
			SongURL:       track.SongURL,
		})
	}
	return tracks, nil
}

func fromSpotifyTrack(track spotify.Track) RecentTrack {
	return RecentTrack{
		Title:         track.Name,
		Artist:        strings.Join(track.ArtistNames(), ", "),
		Album:         track.Album.Name,
		AlbumImageURL: track.Album.LargestImageURL(),
		SongURL:       track.ExternalURLs.Spotify,
	}
}

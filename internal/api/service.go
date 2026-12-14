package api

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/luke-h1/lho-lambda/internal/lastfm"
)

const nowPlayingCacheTTL = 5 * time.Second

type service struct {
	lastFm *lastfm.Client

	mu                sync.Mutex
	nowPlaying        *NowPlayingResponse
	nowPlayingExpires time.Time
}

func (s *service) NowPlaying(ctx context.Context) (NowPlayingResponse, error) {
	if cached, ok := s.cachedNowPlaying(); ok {
		return cached, nil
	}

	response, err := s.fetchNowPlaying(ctx)
	if err != nil {
		return NowPlayingResponse{}, err
	}

	s.mu.Lock()
	s.nowPlaying = &response
	s.nowPlayingExpires = time.Now().Add(nowPlayingCacheTTL)
	s.mu.Unlock()
	return response, nil
}

func (s *service) cachedNowPlaying() (NowPlayingResponse, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.nowPlaying == nil || !time.Now().Before(s.nowPlayingExpires) {
		return NowPlayingResponse{}, false
	}
	return *s.nowPlaying, true
}

func (s *service) fetchNowPlaying(ctx context.Context) (NowPlayingResponse, error) {
	tracks, err := s.lastFm.RecentTracks(ctx, 1)
	if err != nil {
		return NowPlayingResponse{}, fmt.Errorf("fetch now playing: %w", err)
	}
	if len(tracks) == 0 || !tracks[0].IsNowPlaying() {
		return NowPlayingResponse{Status: http.StatusOK}, nil
	}

	track := toRecentTrack(tracks[0])
	return NowPlayingResponse{
		IsPlaying:     true,
		Status:        http.StatusOK,
		Album:         track.Album,
		AlbumImageURL: track.AlbumImageURL,
		Artist:        track.Artist,
		SongURL:       track.SongURL,
		Title:         track.Title,
	}, nil
}

func (s *service) RecentTracks(ctx context.Context, limit int) ([]RecentTrack, error) {
	scrobbles, err := s.lastFm.RecentTracks(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch recent tracks: %w", err)
	}

	tracks := make([]RecentTrack, 0, limit)
	for _, scrobble := range scrobbles {
		if len(tracks) == limit {
			break
		}
		tracks = append(tracks, toRecentTrack(scrobble))
	}
	return tracks, nil
}

func (s *service) TopTracks(ctx context.Context, timeRange timeRange, limit int) ([]TopTrack, error) {
	topTracks, err := s.lastFm.TopTracks(ctx, lastFmPeriods[timeRange], limit)
	if err != nil {
		return nil, fmt.Errorf("fetch top tracks: %w", err)
	}

	tracks := make([]TopTrack, 0, len(topTracks))
	for _, track := range topTracks {
		tracks = append(tracks, toTopTrack(track))
	}
	return tracks, nil
}

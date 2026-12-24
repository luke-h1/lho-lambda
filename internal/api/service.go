package api

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const nowPlayingCacheTTL = 5 * time.Second

type service struct {
	source musicSource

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
	track, err := s.source.NowPlaying(ctx)
	if err != nil {
		return NowPlayingResponse{}, fmt.Errorf("fetch now playing: %w", err)
	}
	if track == nil {
		return NowPlayingResponse{Status: http.StatusOK}, nil
	}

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
	tracks, err := s.source.RecentTracks(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch recent tracks: %w", err)
	}

	return tracks, nil
}

func (s *service) TopTracks(ctx context.Context, timeRange timeRange, limit int) ([]TopTrack, error) {
	topTracks, err := s.source.TopTracks(ctx, timeRange, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch top tracks: %w", err)
	}

	return topTracks, nil
}

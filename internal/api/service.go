package api

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/luke-h1/lho-lambda/internal/config"
)

const nowPlayingCacheTTL = 5 * time.Second

type trackSource interface {
	Name() string
	NowPlaying(ctx context.Context) (*RecentTrack, error)
	RecentTracks(ctx context.Context, limit int) ([]RecentTrack, error)
	TopTracks(ctx context.Context, timeRange string, limit int) ([]TopTrack, error)
}

type service struct {
	source   trackSource
	albumArt *albumArtResolver
	now      func() time.Time

	mu                sync.Mutex
	nowPlaying        *NowPlayingResponse
	nowPlayingExpires time.Time
}

func newService(source trackSource, oembed thumbnailFetcher, options config.Observability) *service {
	return &service{
		source:   source,
		albumArt: newAlbumArtResolver(oembed, options),
		now:      time.Now,
	}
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
	s.nowPlayingExpires = s.now().Add(nowPlayingCacheTTL)
	s.mu.Unlock()
	return response, nil
}

func (s *service) cachedNowPlaying() (NowPlayingResponse, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.nowPlaying == nil || !s.now().Before(s.nowPlayingExpires) {
		return NowPlayingResponse{}, false
	}
	return *s.nowPlaying, true
}

func (s *service) fetchNowPlaying(ctx context.Context) (NowPlayingResponse, error) {
	track, err := s.source.NowPlaying(ctx)
	if err != nil {
		return NowPlayingResponse{}, fmt.Errorf("fetch playing now: %w", err)
	}
	if track == nil {
		return NowPlayingResponse{Status: http.StatusOK}, nil
	}

	return NowPlayingResponse{
		IsPlaying:     true,
		Status:        http.StatusOK,
		Album:         track.Album,
		AlbumImageURL: s.albumArt.resolve(ctx, track.AlbumImageURL, track.SongURL),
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

	var wg sync.WaitGroup
	for i := range tracks {
		wg.Go(func() {
			tracks[i].AlbumImageURL = s.albumArt.resolve(ctx, tracks[i].AlbumImageURL, tracks[i].SongURL)
		})
	}
	wg.Wait()

	return tracks, nil
}

func (s *service) TopTracks(ctx context.Context, timeRange string, limit int) ([]TopTrack, error) {
	tracks, err := s.source.TopTracks(ctx, timeRange, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch top tracks: %w", err)
	}
	return tracks, nil
}

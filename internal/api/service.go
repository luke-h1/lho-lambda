package api

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/luke-h1/lho-lambda/internal/config"
	"github.com/luke-h1/lho-lambda/internal/listenbrainz"
)

const nowPlayingCacheTTL = 5 * time.Second

type listenBrainzClient interface {
	PlayingNow(ctx context.Context) (*listenbrainz.Listen, error)
	Listens(ctx context.Context, count int) ([]listenbrainz.Listen, error)
	TopRecordings(ctx context.Context, statsRange string, count int) ([]listenbrainz.TopRecording, error)
}

type service struct {
	listenBrainz listenBrainzClient
	albumArt     *albumArtResolver
	now          func() time.Time

	mu                sync.Mutex
	nowPlaying        *NowPlayingResponse
	nowPlayingExpires time.Time
}

func newService(listenBrainz listenBrainzClient, oembed thumbnailFetcher, options config.Observability) *service {
	return &service{
		listenBrainz: listenBrainz,
		albumArt:     newAlbumArtResolver(oembed, options),
		now:          time.Now,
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
	listen, err := s.listenBrainz.PlayingNow(ctx)
	if err != nil {
		return NowPlayingResponse{}, fmt.Errorf("fetch playing now: %w", err)
	}
	if listen == nil {
		return NowPlayingResponse{Status: http.StatusOK}, nil
	}

	track := listen.TrackMetadata
	song := songURL(track)

	return NowPlayingResponse{
		IsPlaying:     true,
		Status:        http.StatusOK,
		Album:         track.ReleaseName,
		AlbumImageURL: s.albumArt.resolve(ctx, albumImageURL(track), song),
		Artist:        track.ArtistName,
		SongURL:       song,
		Title:         track.TrackName,
	}, nil
}

func (s *service) RecentTracks(ctx context.Context, limit int) ([]RecentTrack, error) {
	var playingNow *listenbrainz.Listen
	var playingNowErr error
	var wg sync.WaitGroup
	wg.Go(func() {
		playingNow, playingNowErr = s.listenBrainz.PlayingNow(ctx)
	})
	listens, err := s.listenBrainz.Listens(ctx, limit)
	wg.Wait()
	if err != nil {
		return nil, fmt.Errorf("fetch listens: %w", err)
	}
	if playingNowErr != nil {
		return nil, fmt.Errorf("fetch playing now: %w", playingNowErr)
	}

	tracks := make([]RecentTrack, 0, limit)
	if playingNow != nil {
		tracks = append(tracks, toRecentTrack(*playingNow, true))
	}
	for _, listen := range listens {
		if len(tracks) == limit {
			break
		}
		tracks = append(tracks, toRecentTrack(listen, false))
	}

	for i := range tracks {
		wg.Go(func() {
			tracks[i].AlbumImageURL = s.albumArt.resolve(ctx, tracks[i].AlbumImageURL, tracks[i].SongURL)
		})
	}
	wg.Wait()

	return tracks, nil
}

func (s *service) TopTracks(ctx context.Context, statsRange string, limit int) ([]TopTrack, error) {
	recordings, err := s.listenBrainz.TopRecordings(ctx, statsRange, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch top recordings: %w", err)
	}

	tracks := make([]TopTrack, 0, len(recordings))
	for _, recording := range recordings {
		tracks = append(tracks, TopTrack{
			Title:         recording.TrackName,
			Artist:        recording.ArtistName,
			Album:         recording.ReleaseName,
			AlbumImageURL: coverArtURL(recording.CaaReleaseMbid, recording.CaaID),
			SongURL:       recordingURL(recording.RecordingMbid),
		})
	}
	return tracks, nil
}

func toRecentTrack(listen listenbrainz.Listen, nowPlaying bool) RecentTrack {
	track := listen.TrackMetadata
	playedAt := listen.ListenedAt
	if nowPlaying {
		playedAt = nil
	}

	return RecentTrack{
		Title:         track.TrackName,
		Artist:        track.ArtistName,
		Album:         track.ReleaseName,
		AlbumImageURL: albumImageURL(track),
		SongURL:       songURL(track),
		NowPlaying:    nowPlaying,
		PlayedAt:      playedAt,
	}
}

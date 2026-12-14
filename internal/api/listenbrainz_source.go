package api

import (
	"context"
	"fmt"
	"sync"

	"github.com/luke-h1/lho-lambda/internal/listenbrainz"
)

var listenBrainzRanges = map[string]string{
	"short_term":  "month",
	"medium_term": "half_yearly",
	"long_term":   "all_time",
}

type listenBrainzClient interface {
	PlayingNow(ctx context.Context) (*listenbrainz.Listen, error)
	Listens(ctx context.Context, count int) ([]listenbrainz.Listen, error)
	TopRecordings(ctx context.Context, statsRange string, count int) ([]listenbrainz.TopRecording, error)
}

type listenBrainzSource struct {
	client listenBrainzClient
}

func (s listenBrainzSource) Name() string {
	return "listenbrainz"
}

func (s listenBrainzSource) NowPlaying(ctx context.Context) (*RecentTrack, error) {
	listen, err := s.client.PlayingNow(ctx)
	if err != nil || listen == nil {
		return nil, err
	}
	track := toRecentTrack(*listen, true)
	return &track, nil
}

func (s listenBrainzSource) RecentTracks(ctx context.Context, limit int) ([]RecentTrack, error) {
	var playingNow *listenbrainz.Listen
	var playingNowErr error
	var wg sync.WaitGroup
	wg.Go(func() {
		playingNow, playingNowErr = s.client.PlayingNow(ctx)
	})
	listens, err := s.client.Listens(ctx, limit)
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
	return tracks, nil
}

func (s listenBrainzSource) TopTracks(ctx context.Context, timeRange string, limit int) ([]TopTrack, error) {
	recordings, err := s.client.TopRecordings(ctx, listenBrainzRanges[timeRange], limit)
	if err != nil {
		return nil, err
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

func songURL(track listenbrainz.TrackMetadata) string {
	if info := track.AdditionalInfo; info != nil {
		if info.OriginURL != "" {
			return info.OriginURL
		}
		if info.SpotifyID != "" {
			return info.SpotifyID
		}
	}
	return recordingURL(mappedRecordingMbid(track))
}

func albumImageURL(track listenbrainz.TrackMetadata) string {
	if track.MbidMapping == nil {
		return ""
	}
	return coverArtURL(track.MbidMapping.CaaReleaseMbid, track.MbidMapping.CaaID)
}

func recordingURL(recordingMbid string) string {
	if recordingMbid == "" {
		return ""
	}
	return "https://musicbrainz.org/recording/" + recordingMbid
}

func coverArtURL(releaseMbid string, caaID *int64) string {
	if releaseMbid == "" || caaID == nil {
		return ""
	}
	return fmt.Sprintf("https://coverartarchive.org/release/%s/%d-500.jpg", releaseMbid, *caaID)
}

func mappedRecordingMbid(track listenbrainz.TrackMetadata) string {
	if track.MbidMapping == nil {
		return ""
	}
	return track.MbidMapping.RecordingMbid
}

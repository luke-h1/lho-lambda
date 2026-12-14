package api

import (
	"context"
	"sync"
	"time"

	"github.com/luke-h1/lho-lambda/internal/config"
	"github.com/luke-h1/lho-lambda/internal/observability"
	"github.com/luke-h1/lho-lambda/internal/spotify"
)

const (
	albumArtTimeout     = 2 * time.Second
	albumArtConcurrency = 8
	thumbnailCacheSize  = 512
)

type thumbnailFetcher interface {
	ThumbnailURL(ctx context.Context, trackURL string) (string, error)
}

type albumArtResolver struct {
	oembed        thumbnailFetcher
	observability config.Observability
	slots         chan struct{}

	mu         sync.Mutex
	thumbnails map[string]string
}

func newAlbumArtResolver(oembed thumbnailFetcher, options config.Observability) *albumArtResolver {
	return &albumArtResolver{
		oembed:        oembed,
		observability: options,
		slots:         make(chan struct{}, albumArtConcurrency),
		thumbnails:    make(map[string]string),
	}
}

func (r *albumArtResolver) resolve(ctx context.Context, albumImageURL, songURL string) string {
	if albumImageURL != "" || !spotify.IsTrackURL(songURL) {
		return albumImageURL
	}
	if thumbnail, ok := r.cached(songURL); ok {
		return thumbnail
	}

	select {
	case r.slots <- struct{}{}:
		defer func() { <-r.slots }()
	case <-ctx.Done():
		return ""
	}

	ctx, cancel := context.WithTimeout(ctx, albumArtTimeout)
	defer cancel()

	thumbnail, err := r.oembed.ThumbnailURL(ctx, songURL)
	if err != nil {
		observability.LogWarn(ctx, "album_art.lookup_failed", err, r.observability, map[string]any{"song_url": songURL})
		return ""
	}
	r.store(songURL, thumbnail)
	return thumbnail
}

func (r *albumArtResolver) cached(songURL string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	thumbnail, ok := r.thumbnails[songURL]
	return thumbnail, ok
}

func (r *albumArtResolver) store(songURL, thumbnail string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.thumbnails) >= thumbnailCacheSize {
		clear(r.thumbnails)
	}
	r.thumbnails[songURL] = thumbnail
}

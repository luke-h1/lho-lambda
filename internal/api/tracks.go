package api

import "github.com/luke-h1/lho-lambda/internal/lastfm"

type timeRange string

const (
	shortTerm  timeRange = "short_term"
	mediumTerm timeRange = "medium_term"
	longTerm   timeRange = "long_term"
)

var lastFmPeriods = map[timeRange]string{
	shortTerm:  "1month",
	mediumTerm: "6month",
	longTerm:   "overall",
}

func parseTimeRange(value string) timeRange {
	if _, ok := lastFmPeriods[timeRange(value)]; ok {
		return timeRange(value)
	}
	return mediumTerm
}

func toRecentTrack(track lastfm.Track) RecentTrack {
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

func toTopTrack(track lastfm.TopTrack) TopTrack {
	return TopTrack{
		Title:         track.Name,
		Artist:        track.Artist.Name,
		AlbumImageURL: lastfm.LargestImageURL(track.Images),
		SongURL:       track.URL,
	}
}

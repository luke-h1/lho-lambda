package lastfm

import (
	"bytes"
	"encoding/json"
	"slices"
)

type Track struct {
	Name       string           `json:"name"`
	Artist     TextValue        `json:"artist"`
	Album      TextValue        `json:"album"`
	URL        string           `json:"url"`
	Images     []Image          `json:"image"`
	Attributes *TrackAttributes `json:"@attr"`
	Date       *Date            `json:"date"`
}

func (t Track) IsNowPlaying() bool {
	return t.Attributes != nil && t.Attributes.NowPlaying == "true"
}

type TopTrack struct {
	Name   string      `json:"name"`
	Artist ArtistValue `json:"artist"`
	URL    string      `json:"url"`
	Images []Image     `json:"image"`
}

type TextValue struct {
	Text string `json:"#text"`
}

type ArtistValue struct {
	Name string `json:"name"`
}

type Image struct {
	URL string `json:"#text"`
}

type TrackAttributes struct {
	NowPlaying string `json:"nowplaying"`
}

type Date struct {
	Uts int64 `json:"uts,string"`
}

func LargestImageURL(images []Image) string {
	for _, image := range slices.Backward(images) {
		if image.URL != "" {
			return image.URL
		}
	}
	return ""
}

type oneOrMany[T any] []T

func (o *oneOrMany[T]) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte(`""`)) {
		*o = nil
		return nil
	}
	if bytes.HasPrefix(data, []byte("[")) {
		return json.Unmarshal(data, (*[]T)(o))
	}
	var single T
	if err := json.Unmarshal(data, &single); err != nil {
		return err
	}
	*o = oneOrMany[T]{single}
	return nil
}

type recentTracksResponse struct {
	RecentTracks struct {
		Tracks oneOrMany[Track] `json:"track"`
	} `json:"recenttracks"`
}

type topTracksResponse struct {
	TopTracks struct {
		Tracks oneOrMany[TopTrack] `json:"track"`
	} `json:"toptracks"`
}

type errorResponse struct {
	Error   int    `json:"error"`
	Message string `json:"message"`
}

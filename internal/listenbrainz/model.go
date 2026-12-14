package listenbrainz

type Listen struct {
	ListenedAt    *int64        `json:"listened_at"`
	TrackMetadata TrackMetadata `json:"track_metadata"`
}

type TrackMetadata struct {
	TrackName      string          `json:"track_name"`
	ArtistName     string          `json:"artist_name"`
	ReleaseName    string          `json:"release_name"`
	AdditionalInfo *AdditionalInfo `json:"additional_info"`
	MbidMapping    *MbidMapping    `json:"mbid_mapping"`
}

type AdditionalInfo struct {
	OriginURL string `json:"origin_url"`
	SpotifyID string `json:"spotify_id"`
}

type MbidMapping struct {
	RecordingMbid  string `json:"recording_mbid"`
	CaaID          *int64 `json:"caa_id"`
	CaaReleaseMbid string `json:"caa_release_mbid"`
}

type TopRecording struct {
	TrackName      string `json:"track_name"`
	ArtistName     string `json:"artist_name"`
	ReleaseName    string `json:"release_name"`
	RecordingMbid  string `json:"recording_mbid"`
	CaaID          *int64 `json:"caa_id"`
	CaaReleaseMbid string `json:"caa_release_mbid"`
}

type listensResponse struct {
	Payload struct {
		Listens []Listen `json:"listens"`
	} `json:"payload"`
}

type topRecordingsResponse struct {
	Payload struct {
		Recordings []TopRecording `json:"recordings"`
	} `json:"payload"`
}

type errorResponse struct {
	Error string `json:"error"`
}

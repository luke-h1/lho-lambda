package api

type HealthResponse struct {
	Status string `json:"status"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type NowPlayingResponse struct {
	IsPlaying     bool   `json:"isPlaying"`
	Maintenance   bool   `json:"maintenance"`
	Status        int    `json:"status"`
	Album         string `json:"album"`
	AlbumImageURL string `json:"albumImageUrl"`
	Artist        string `json:"artist"`
	SongURL       string `json:"songUrl"`
	Title         string `json:"title"`
}

type VersionResponse struct {
	Version    string `json:"version"`
	DeployedAt string `json:"deployedAt"`
	DeployedBy string `json:"deployedBy"`
	GitSha     string `json:"gitSha"`
}

type RecentTrack struct {
	Title         string `json:"title"`
	Artist        string `json:"artist"`
	Album         string `json:"album"`
	AlbumImageURL string `json:"albumImageUrl"`
	SongURL       string `json:"songUrl"`
	NowPlaying    bool   `json:"nowPlaying"`
	PlayedAt      *int64 `json:"playedAt"`
}

type RecentTracksResponse struct {
	Tracks []RecentTrack `json:"tracks"`
}

type TopTrack struct {
	Title         string `json:"title"`
	Artist        string `json:"artist"`
	Album         string `json:"album"`
	AlbumImageURL string `json:"albumImageUrl"`
	SongURL       string `json:"songUrl"`
}

type TopTracksResponse struct {
	Tracks []TopTrack `json:"tracks"`
}

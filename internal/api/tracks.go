package api

import (
	"fmt"

	"github.com/luke-h1/lho-lambda/internal/listenbrainz"
)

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

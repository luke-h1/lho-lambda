---
'lho-lambda': minor
---

`/api/now-playing`, `/api/recent-tracks`, and `/api/top-tracks` read from Last.fm when `LASTFM_API_KEY` and `LASTFM_USERNAME` are set. The Last.fm API key must belong to an account with an active Pro subscription. When these are not set, the API reads from ListenBrainz with `LISTENBRAINZ_USERNAME`. ListenBrainz does not get "playing now" from Spotify, so `/api/now-playing` returns no track with ListenBrainz.

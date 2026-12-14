---
'lho-lambda': minor
---

`/api/now-playing`, `/api/recent-tracks`, and `/api/top-tracks` read from Last.fm again with `LASTFM_API_KEY` and `LASTFM_USERNAME` (the key needs Last.fm Pro). When a Last.fm call fails, they return uncached HTTP 200: `/api/now-playing` with the empty model and `status: 500`, the track routes with `{"tracks":[]}`.

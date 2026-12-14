---
'lho-lambda': minor
---

`/api/now-playing`, `/api/recent-tracks`, and `/api/top-tracks` read from Last.fm again. Set `LASTFM_API_KEY` and `LASTFM_USERNAME`. The API key must belong to an account with an active Last.fm Pro subscription. When a Last.fm call fails, the routes return HTTP 200 with empty data: `/api/now-playing` has `status: 500` in the body, and the track routes return `{"tracks":[]}`.

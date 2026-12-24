---
"lho-lambda": minor
---

`/api/now-playing`, `/api/recent-tracks`, and `/api/top-tracks` accept `provider=spotify` to read from Spotify instead of Last.fm. The response shape is the same. Without `provider`, or with `provider=lastfm`, they read from Last.fm

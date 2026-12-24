---
"lho-lambda": minor
---

`/api/now-playing`, `/api/recent-tracks`, and `/api/top-tracks` accept `provider=spotify` to read from Spotify, and any other value (or no `provider`) reads from Last.fm. The response shape is the same.

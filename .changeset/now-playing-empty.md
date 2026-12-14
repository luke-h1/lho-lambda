---
"lho-lambda": major
---

`/api/now-playing`, `/api/recent-tracks`, and `/api/top-tracks` do not call Last.fm. They return empty models and status 200 until there is another provider.

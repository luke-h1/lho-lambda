# Context

## Domain Terms

### Now Playing

The public music status exposed by this Lambda. The live route shape is `/api/now-playing`.

### Music Source

The `provider` query parameter selects the source of Now Playing, Recently Played and Top Tracks. The values are `lastfm` (default) and `spotify`. The value is not case-sensitive. Any other value gives `lastfm`.

`internal/lastfm` and `internal/spotify` are the HTTP clients. `internal/api/lastfm.go` and `internal/api/spotify.go` map the data of each provider to the same API view models, behind the `musicSource` interface.

#### Last.fm

Last.fm supplies the data for the account named by `LASTFM_USERNAME`. The API Lambda does not start without `LASTFM_API_KEY` and `LASTFM_USERNAME`. The account that owns the API key must have an active Last.fm Pro subscription. Without Pro, Last.fm answers every call with error 33.

#### Spotify

Spotify supplies the data for the account that authorized `SPOTIFY_REFRESH_TOKEN`. The client uses `SPOTIFY_CLIENT_ID`, `SPOTIFY_CLIENT_SECRET` and the refresh token to get an access token, and keeps that access token in memory until it expires. When Spotify rejects the access token with HTTP 401, the client gets a new one and sends the request again one time.

The API Lambda starts without the Spotify settings. Then only the requests with `provider=spotify` fail.

A refresh token expires 180 days after authorization. After that date, Spotify answers `invalid_grant` until you authorize the app again and replace `SPOTIFY_REFRESH_TOKEN`.

### Empty Responses on Failure

When a Last.fm or Spotify call fails, the music routes still answer HTTP 200 with empty data and `Cache-Control: no-cache`. The failure goes to the logs, and to Sentry when `SENTRY_DSN` is set:

- `/api/now-playing` returns the empty Now Playing view model with `status: 500` in the body.
- `/api/recent-tracks` and `/api/top-tracks` return `{"tracks":[]}`.

Last.fm error 33 (Pro required) goes to the logs only. The Sentry client ignores it (`IgnoreErrors` in `internal/observability/sentry.go`).

The error messages name the environment variable to check where one applies. A 2xx response from Last.fm that is not valid JSON also gives an error. That error contains the HTTP status, the content type and the first 300 bytes of the body. A non-2xx response with no known cause gives an error with the HTTP status and the start of the body.

### Now-Playing Cache Policy

Now Playing is cached in memory for 5 seconds, including the empty "nothing playing" result. Each provider has its own cache. Failures are not cached.

### Recently Played

The list of recently played tracks, at `/api/recent-tracks`. When a track is playing now, it is the first item, with `nowPlaying: true` and no `playedAt`. The other items are completed plays with a `playedAt` unix timestamp. Spotify does not include the current track in its recently played list, so `internal/api/spotify.go` gets it with a second call. The route accepts an optional `limit` query parameter (1-50, default 10) and is CDN-cached with a short revalidation window.

### Top Tracks

The most played tracks, at `/api/top-tracks`. The `time_range` query parameter accepts `short_term`, `medium_term` (default) and `long_term`. For the two providers, any other value gives `medium_term`. Spotify gets the value with no change. For Last.fm, the value maps to a period: `short_term` to `1month`, `medium_term` to `6month`, `long_term` to `overall`.

### Runtime Configuration

Runtime Configuration is the environment-backed settings that the Lambda functions need at execution time: music provider credentials, deployment metadata and observability settings. `internal/config` reads the environment once and is the only module that reads it.

Configuration validates lazily by section. Each Lambda asks only for the sections it needs, so a missing secret fails only the Lambda that needs it. Missing Sentry settings disable Sentry and do not fail requests.

### Lambda Invocation

A Lambda Invocation is the observability envelope around one handler execution. Beginning an invocation starts the Sentry transaction and the duration timer; completing it finishes the transaction and emits the structured request log and Sentry invocation metrics in one place.

Handlers should not talk to individual observability sinks per request. They begin an invocation, record failures on it, set late-bound tags (provider, time_range, reason) as they become known, and complete it with a status code. Completion must fire even when the handler re-throws.

All sinks should share one canonical snake_case tag vocabulary (`request_id`, `operation`, `route`, `method`, `status_code`, `duration_ms`, `outcome`, `consumer`, `provider`, `time_range`, `reason`). A tag key should never be spelled differently in logs, metrics, and Sentry.

### Consumer

A Consumer is the calling application identified by the `x-consumer` header. The valid consumers are `lhowsam-dev`, `lhowsam-prod`, and `lhowsam-local`.

Consumer identity belongs to Runtime Configuration (`config.ConsumerFromHeaders`). It reads the header case-insensitively and maps a valid value to itself, a missing header to no consumer, and any other value to `unknown`. The authorizer denies unknown consumers; observability tags requests with the normalised consumer.

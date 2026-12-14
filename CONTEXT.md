# Context

## Domain Terms

### Now Playing

The public music status exposed by this Lambda. The live route shape is `/api/now-playing`.

### ListenBrainz Now-Playing Source

ListenBrainz is the source of truth for Now Playing, Recently Played and Top Tracks. The ListenBrainz account links to Spotify in ListenBrainz settings. ListenBrainz then reads Spotify and records each play. It also submits the current Spotify track as "playing now". The Lambda does not call the Spotify Web API.

Last.fm was the source before. Last.fm now requires a Pro subscription for API access, so the Lambda does not use it.

### ListenBrainz Account Requirements

The Lambda reads the account named by `LISTENBRAINZ_USERNAME`. Read endpoints need no token. If the user does not exist, ListenBrainz answers HTTP 404, and the client error names the account and `LISTENBRAINZ_USERNAME`. Other errors keep the HTTP status and the raw ListenBrainz message.

### Album Art and Song Links

A listen that ListenBrainz has mapped to MusicBrainz gets its album art from the Cover Art Archive and its link from MusicBrainz. A "playing now" listen is not mapped. For that listen, the Lambda uses the Spotify track URL that ListenBrainz stores as the song link, and gets the album art from the public Spotify oEmbed endpoint. If the oEmbed request fails, the album art is empty and the track is still returned.

### Empty Now-Playing View Model

When the ListenBrainz lookup fails, `/api/now-playing` should still return an empty Now Playing view model with `status: 500` in the response body. This preserves the client-facing shape while making the failure visible to callers that inspect the model.

### Now-Playing Cache Policy

Now Playing is cached in memory for 5 seconds, including the empty "nothing playing" result. Failures are not cached. Cache behaviour belongs inside the Now Playing module so callers do not need to know provider-specific cache keys or freshness rules.

### Recently Played

The list of recent listens from ListenBrainz, exposed at `/api/recent-tracks`. When a track is playing now, it is the first item, with `nowPlaying: true` and no `playedAt`. The other items are completed listens with a `playedAt` unix timestamp. The route accepts an optional `limit` query parameter (1-50, default 10) and is CDN-cached with a short revalidation window.

### Top Tracks

The most played recordings from ListenBrainz user statistics, exposed at `/api/top-tracks`. The `time_range` query parameter maps to a ListenBrainz stats range: `short_term` to `month`, `medium_term` (default) to `half_yearly`, `long_term` to `all_time`. ListenBrainz calculates statistics daily. Before the first calculation, the route returns an empty list.

### Runtime Configuration

Runtime Configuration is the environment-backed settings required by the Lambda functions at execution time. It includes music provider credentials, deployment metadata, observability settings, and feature flags.

Runtime Configuration should be one shared module used by the API Lambda, authorizer, and observability code. Observability should not maintain a separate environment reader.

Runtime Configuration should validate lazily by section. A missing provider secret should fail only the path that needs that provider. Missing Sentry settings should disable that sink rather than fail requests. Missing authorizer API key should continue to deny authorization instead of throwing.

Runtime Configuration should expose typed section objects instead of raw environment-variable lookups. Sections should own their defaults, optional sink behaviour, and provider-specific credential rules.

Runtime Configuration should use typed `*Options` classes with `Section` constants, init properties/defaults, and targeted `IsValid(out errorMessage)` validation where a section has required values.

### Lambda Invocation

A Lambda Invocation is the observability envelope around one handler execution. Beginning an invocation starts the Sentry transaction and the duration timer; completing it finishes the transaction and emits the structured request log and Sentry invocation metrics in one place.

Handlers should not talk to individual observability sinks per request. They begin an invocation, record failures on it, set late-bound tags (provider, reason) as they become known, and complete it with a status code. Completion must fire even when the handler re-throws.

All sinks should share one canonical snake_case tag vocabulary (`request_id`, `operation`, `route`, `method`, `status_code`, `duration_ms`, `outcome`, `consumer`, `provider`, `reason`). A tag key should never be spelled differently in logs, metrics, and Sentry.

### Consumer

A Consumer is the calling application identified by the `x-consumer` header. The valid consumers are `lhowsam-dev`, `lhowsam-prod`, and `lhowsam-local`.

Consumer identity belongs to Runtime Configuration and should be one shared module. Normalisation maps a valid value to itself, a missing header to no consumer, and any other value to `unknown`. The authorizer denies unknown consumers; observability tags requests with the normalised consumer.

# lho-lambda

Lambda for lhowsam.com. Serves listening data from Last.fm or Spotify

## Tech Stack

- [AWS Lambda](https://aws.amazon.com/lambda/)
- [Terraform](https://www.terraform.io/)
- [Go](https://go.dev/)

## Music Provider

The music routes (`/api/now-playing`, `/api/recent-tracks` and `/api/top-tracks`) accept an optional `provider` query parameter:

| Value     | Source                                                        |
| --------- | ------------------------------------------------------------- |
| `lastfm`  | Last.fm. A missing or unknown value also gives this provider. |
| `spotify` | Spotify                                                       |

```
GET /api/top-tracks?provider=spotify&time_range=short_term
```

The two providers return the same response shape.

## Development

Run the tests:

```bash
go test ./...
```

Run the CI checks (gofmt, go vet, go test -race, the Lambda build and the bun tests):

```bash
bun run ci
```

Run the API on `http://localhost:7000/invoke`:

```bash
LASTFM_API_KEY=your-lastfm-api-key LASTFM_USERNAME=your-lastfm-username ./scripts/run-local.sh
```

The Last.fm API key must belong to an account with an active Pro subscription. Without Pro, the Last.fm provider returns empty data.

To use the Spotify provider, also set `SPOTIFY_CLIENT_ID`, `SPOTIFY_CLIENT_SECRET` and `SPOTIFY_REFRESH_TOKEN`. The refresh token must have these scopes:

- `user-read-currently-playing`
- `user-read-recently-played`
- `user-top-read`

A Spotify refresh token expires 180 days after authorization. Authorize the app again before that date and replace `SPOTIFY_REFRESH_TOKEN`. The owner of the Spotify app must have Spotify Premium.

Then send a request:

```bash
./scripts/test-routes.sh /api/now-playing
./scripts/test-routes.sh '/api/now-playing?provider=spotify'
```

Build the three Lambda binaries for `linux/arm64` into `.build/release`:

```bash
./scripts/build.sh
```

Run a built binary in the Lambda `provided.al2023` image with the [Runtime Interface Emulator](https://github.com/aws/aws-lambda-runtime-interface-emulator). This needs Docker. The script builds first, then serves `lambda-package` on port 9000:

```bash
LASTFM_API_KEY=your-lastfm-api-key LASTFM_USERNAME=your-lastfm-username bun run rie
```

Then send an API Gateway HTTP API (v2) event:

```bash
bun run rie:invoke '/api/recent-tracks?limit=5'
```

Pass a different package to run it, for example `bun run rie authorizer-package`. Set `SKIP_BUILD=1` to use the binary that is already in `.build/release`.

## Changelog

Release notes are changesets. A pull request adds a `.changeset/*.md` file with:

```bash
bun run changeset
```

Write one or two sentences for the person who uses the API, and pick the bump type. `major`, `minor` and `patch` select the heading (Breaking changes, New, Fixed). The `Changeset present` check fails a pull request that adds no changeset file, whatever it changes. A change with nothing to tell a user still has to add one:

```bash
bun run changeset -- --empty
```

A note with text and no bump, or a bump and no text, fails the check.

Every merge to `main` deploys live with a semantic version. The highest bump in the waiting changesets picks it (a release with no bump is a patch). The release workflow then writes the notes into `CHANGELOG.md` under that version, sets `package.json` to it, deletes the files, tags the commit `v<version>` and puts the same notes in the GitHub release. Preview the next version and the notes that are waiting:

```bash
bun run release:notes next
bun run release:notes pending
```

The Go build does not use Bun. Bun runs the changesets, the CI script (`bun run ci`) and the RIE commands, and `bun install` installs the commit hooks.

## Commit Hooks

`bun install` sets up the [husky](https://typicode.github.io/husky/) hooks:

- `pre-commit` stops when Go files have unstaged changes, then checks that the staged Go files are `gofmt`-formatted (it does not format them; run `gofmt -w`) and runs `go vet ./...`
- `commit-msg` runs [commitlint](https://commitlint.js.org/) with the conventional commit rules

Denote a breaking change by adding `!` after the type or scope, for example `feat!: drop legacy payload shape` or `feat(api)!: drop legacy payload shape`.

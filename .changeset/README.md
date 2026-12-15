# Changesets

Each file in this directory is one release note. A pull request adds one with:

```sh
bun run changeset
```

Write one or two sentences for the person who uses the API. The bump type sets
the heading the note lands under:

| Bump    | Heading          |
| ------- | ---------------- |
| `major` | Breaking changes |
| `minor` | New              |
| `patch` | Fixed            |

A change with nothing to tell a user (a refactor, a test, CI) still has to pass
the check. Add an empty note:

```sh
bun run changeset -- --empty
```

The notes stay here until the next live release. Every merge to `main` deploys
live with a semantic version. The highest bump in the waiting changesets picks
the next version from `package.json`: `major` gives `2.0.0` after `1.4.2`,
`minor` gives `1.5.0` and `patch` gives `1.4.3`. With no bump (only empty
changesets), the release is a patch. The release job then moves the notes into
`CHANGELOG.md` under that version, sets `package.json` to it, deletes the files
and tags the commit `v<version>`. The bump type also picks the heading. The
release job commits the new version before it deploys. When a deploy fails, the
version in `package.json` has a changelog section but no `v<version>` tag, so the
next run (a rerun or the next merge) deploys that version again and adds any new
notes to its section. Live deploys run only from `main`. Live releases and manual live deploys share one
concurrency group, so they run one at a time, and each one pulls `main` before
it picks its version.

A note with text and no bump, or a bump and no text, fails the check and the release.

Preview the notes that are waiting:

```sh
bun run release:notes pending
```

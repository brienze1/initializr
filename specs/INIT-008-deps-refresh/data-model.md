# Data model: INIT-008

No persisted data. These are the in-memory structures of `scripts/lockfiles` and the files it writes.

- **atom** (existing): `key`, `args`, `integrations`. One generated repository at `<work>/<key>`.
- **universe** (existing): `map[modulePath]version`, the highest version any atom requires.
- **seed** (new): a require line `\t<path> <version>` in `templates/go/base/go.mod.tmpl`.
  - Rule: after a run, `version == universe[path]` for every path present in the universe.
  - Lines starting with `[[` and the `go`/`toolchain` lines are never modified.
- **seedChange** (new): `path`, `from`, `to`, recorded only when `from != to`. Feeds the report.
- **heldBack** (new): `path`, `version` (kept), `reason` (last stderr line of `go get`, or
  `latest <v> not selectable`). Unique per path across atoms. Feeds the report and stdout.
- **report** (new, optional file): Markdown rendered from `[]seedChange` + `[]heldBack` (contracts/lockfiles-cli.md).
- **refresh PR** (GitHub): head `deps/template-refresh`, base `main`. At most one open.

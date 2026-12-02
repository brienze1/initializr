# INIT-002 — Release pipeline: GoReleaser + Homebrew tap

Issue: #12 · Branch: `init-002`

## Goal

`brew install brienze1/tap/initializr` installs a prebuilt binary; pushing a `vX.Y.Z` tag publishes everything.

## Decisions

- **GoReleaser v2** with `homebrew_casks` (the `brews` formula output is deprecated since v2.10). The cask is written to
  `Casks/initializr.rb` in the existing tap `brienze1/homebrew-tap`; the tap's `Formula/quant.rb` is untouched.
- Binaries are unsigned: the cask's postflight removes the `com.apple.quarantine` attribute on macOS so Gatekeeper
  does not block the first run. Signing/notarization is out of scope.
- `force_token: github` + explicit `release.github`: a `GITLAB_TOKEN` in a local environment must not switch the
  release target.
- Tap pushes use `HOMEBREW_TAP_TOKEN` — a fine-grained token, *Contents: read and write* on the tap only, created by
  the owner and stored as a repository secret. It never appears in the repo, logs or output.

## Requirements

- **FR-001** `.goreleaser.yaml`: `CGO_ENABLED=0`, `-trimpath`, darwin/linux × amd64/arm64, version/commit/date
  ldflags into `internal/infra/properties`, `tar.gz` archives with README, `checksums.txt`, GitHub changelog.
- **FR-002** Homebrew cask to `brienze1/homebrew-tap` (`Casks/`), `skip_upload: auto` so pre-release tags skip the tap.
- **FR-003** `.github/workflows/release.yml` on `v*` tags: checkout with full history, Go from `go.mod`,
  `goreleaser release --clean`, `contents: write` only.
- **FR-004** `make release-check` (`goreleaser check`) and `make release-snapshot` (local dry run into `dist/`, which is
  git-ignored). CI runs `goreleaser check` so a broken config fails the PR, not the release.
- **FR-005** README: Homebrew install/upgrade, release binaries, `go install`, and how to release.
- **FR-006** First release `v0.1.0` from `main` after merge; `brew install brienze1/tap/initializr` then
  `initializr version` prints `0.1.0`.

## Out of scope

Signing/notarization, deb/rpm, Windows.

## Testing

Build-block change only (no Go code), so no BDD scenarios. Verified by `goreleaser check`, a local
`make release-snapshot` (4 archives, cask with GitHub URLs, the darwin/arm64 binary reporting its version), the CI
check on the PR, and the v0.1.0 release itself.

## Tasks

- [x] T001 `.goreleaser.yaml` (FR-001, FR-002)
- [x] T002 `release.yml` workflow (FR-003)
- [x] T003 Make targets + CI `goreleaser check` (FR-004)
- [x] T004 README (FR-005)
- [ ] T005 Merge, tag `v0.1.0`, verify the brew install (FR-006)

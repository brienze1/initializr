# Feature Specification: Scheduled dependency refresh for template lockfiles

**Feature Branch**: `init-008`

**Created**: 2026-12-02

**Status**: Draft

**Input**: GitHub issue #18 (INIT-008). Keep the locked dependencies that generated Go repositories ship with
(`templates/go/modules/<atom>/{go.mod.lock,go.sum}` and `modules/corrections.json`) current and free of reachable
known vulnerabilities, without manual effort: an upgrade mode for the lockfile tool, a vulnerability scan over every
atom, a local make target, and a weekly + manual workflow that opens a refresh pull request. No auto-merge.

## Background (verified against `origin/main` @ `bcdc6c5`)

- `make templates-gomod` runs `scripts/lockfiles`. It moves `templates/go/modules/` aside, builds the CLI, generates
  one repository per **atom** (32 today: 4 entrypoint variants `api.auth-{jwt,none}.server-{fiber,gin}`, each alone
  and with one of 7 integration atoms), tidies each, raises every module to the highest version any atom uses (the
  shared *universe*), re-seeds and re-tidies until stable, writes the lockfiles, then generates and tidies every
  allowed combination (~508) and records what the union got wrong in `corrections.json`.
- `go mod tidy` never upgrades, so the only version input is the seed list in `templates/go/base/go.mod.tmpl`.
- The generator (`internal/integration/renderer/project_renderer.go` `lockDependencies` → `mergeLockfiles`) drops
  every seed require and replaces it with the atom locks. **Seeds therefore only feed the lockfile tool**, and a
  normal `make templates-gomod` regenerates locks from the seeds. Without rewriting the seeds, the next ordinary run
  would quietly undo a refresh.
- `main` requires the `validate` and `gate-full` checks (strict, GitHub Actions app). The generated-repo gate's
  `make validate` already runs `govulncheck` in 25 combinations (`generated_repo_gate.feature`).
- The repository setting "Allow GitHub Actions to create and approve pull requests" is currently **off**, so a
  pull request opened with `GITHUB_TOKEN` is refused until the owner turns it on.

## Clarifications

### Session 2026-12-02

- Q: How do the required checks run on a PR opened with GITHUB_TOKEN (which doesn't trigger CI)? → A: The refresh
  workflow dispatches `ci.yml` on the refresh branch via `workflow_dispatch`. `ci.yml` gains the trigger, and only the
  refresh workflow gets `actions: write` (D7, D9). Decided by the task owner.
- Q: The repository setting that lets Actions open PRs is off. Change it? → A: Not in this task. The owner decides
  separately. The workflow must work either way: when PR creation is refused it fails with a clear message after
  pushing the branch and dispatching CI (D8). Decided by the task owner.

## Decisions

- **D1 — Upgrade scope: direct dependencies only.** In refresh mode, each atom repository moves every *direct*
  require to `@latest` (the newest release in the same major version; `@latest` never crosses a major version), with
  the Go directive and toolchain pinned to the values the seed template declares (`go 1.26.0`, `toolchain go1.27.4`).
  Indirect modules move only as far as the direct ones need (minimal version selection).
  Evidence: `go get -u ./...` on an atom raised the directive to `go 1.26.10` and jumped `modernc.org/libc`
  v1.22 → v1.82 underneath `glebarez/sqlite`, which pins an older set on purpose. Direct-only with the pins kept
  `go 1.26.0`, built, and govulncheck reported 0 called vulnerabilities.
- **D2 — Held-back modules.** A direct module whose latest release cannot be selected under the pins (for example,
  it needs a newer Go) stays at its current version. The run prints it under `held back` with the reason, and the
  refresh continues. The workflow copies that list into the pull request body.
- **D3 — Seeds follow, in every run.** After the universe settles, the tool rewrites the version of every require
  line in `templates/go/base/go.mod.tmpl` (inside or outside `[[if]]` blocks) to the universe's version of that
  module, in both modes. Lines for modules absent from the universe are left untouched. Nothing else in the template
  changes. In an ordinary run this is a no-op unless minimal version selection raised a seeded module, and then the
  seed records what actually ships. Verified today: all 18 seeds equal the highest locked version. A BDD scenario
  keeps that invariant (plan.md).
- **D4 — Vulnerability scan.** Refresh mode runs `govulncheck ./...` (source mode) in every atom repository after
  the universe settles and before anything is written to `templates/`. A finding in called code (govulncheck exit
  status 3) fails the run and names the atom and the govulncheck output. Findings only in required-but-uncalled
  modules don't fail it. Combinations aren't scanned separately: every third-party call site lives in some atom's
  code, and the gate already runs govulncheck in 25 combinations. The remedy for a called finding in an indirect
  module is the existing pattern: add or raise a seed in `go.mod.tmpl` (as `quic-go` is today).
- **D4a — Failure leaves the tree as it was.** The tool already moves `templates/go/modules/` aside at start (so the
  CLI it builds generates from seeds). On any failure, in either mode, it now moves the previous modules back, and
  writes back the original `go.mod.tmpl`, before exiting. Today's behaviour on failure leaves `modules/` missing; the success path is unchanged.
- **D5 — Ordinary runs otherwise unchanged.** Without the refresh flag, `make templates-gomod` doesn't upgrade or
  scan. Its only differences are the seed rewrite (D3, a no-op on today's tree) and restore-on-failure (D4a).
- **D6 — Local entrypoint.** `make templates-refresh` runs the tool in refresh mode, using the `govulncheck` binary
  that `make setup` installs.
- **D7 — Workflow.** `.github/workflows/deps-refresh.yml` runs weekly (Monday 06:00 UTC) and on `workflow_dispatch`.
  It holds `contents: write`, `pull-requests: write` and `actions: write`, has a single-run concurrency group, and
  runs `make setup` and `make templates-refresh`. If `git status --porcelain` is empty, it ends successfully with
  "nothing to refresh". Otherwise it:
  1. commits to the fixed branch `deps/template-refresh` from the current `main` and force-pushes it;
  2. opens a pull request into `main` if none is open from that branch, or updates the body of the open one;
  3. runs `gh workflow run ci.yml --ref deps/template-refresh`. `workflow_dispatch` is the one event `GITHUB_TOKEN`
     may trigger, so the required `validate` and `gate-full` checks run on the PR head. `ci.yml` gains a
     `workflow_dispatch:` trigger. Only the refresh workflow gets `actions: write`.
  The PR body lists the upgraded seeds (old → new), the held-back list, and says CI was dispatched by the refresh
  workflow because `GITHUB_TOKEN` pull requests don't trigger CI by themselves. No auto-merge.
- **D8 — PR creation refused.** If GitHub refuses to create the pull request (the repository setting is off), the
  branch stays pushed, CI is still dispatched on it, and the job fails with an error annotation. The annotation says
  the refresh is on `deps/template-refresh`, that a maintainer must open the PR by hand or enable "Allow GitHub
  Actions to create and approve pull requests", and gives the compare URL.
- **D9 — Gates run once, as CI.** The refresh workflow doesn't run `make validate` / `make gate-full` itself. The
  dispatched `ci.yml` runs them on the PR head, which are the required checks. The workflow file runs only
  `make templates-refresh`, which itself re-verifies every combination with `go mod tidy`.
- **D10 — Toolchain policy unchanged.** The `go 1.26.0` / `toolchain go1.27.4` lines are read from the seed template
  and never rewritten by the tool.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Refresh the lockfiles locally (Priority: P1)

A maintainer runs `make templates-refresh`. Every atom's direct dependencies move to their latest same-major
release, the shared resolution and combination verification run as today, the seeds in `go.mod.tmpl` follow, and
the run fails if any atom calls vulnerable code.

**Why this priority**: it is the core capability. The workflow is only a scheduler around it.

**Independent Test**: on a tree whose seeds are behind, run `make templates-refresh`. Expect the lockfiles and seeds
to show newer versions, the go/toolchain lines unchanged, and a following `make templates-gomod` to produce no diff.

**Acceptance Scenarios**:

1. **Given** seeds older than the latest releases, **When** `make templates-refresh` runs, **Then** every changed
   direct module in `modules/*/go.mod.lock` is at its latest same-major version, `go.mod.tmpl` carries the same
   versions, and the `go`/`toolchain` lines are unchanged.
2. **Given** a refreshed tree, **When** `make templates-gomod` runs, **Then** `git status` shows no change.
3. **Given** an atom whose code calls a known-vulnerable function, **When** `make templates-refresh` runs, **Then** it
   exits non-zero, naming the atom, and `templates/go/` (seeds, lockfiles, corrections) is exactly as before the run.
4. **Given** a direct module whose latest release needs a newer Go, **When** the refresh runs, **Then** that module
   stays at its version, is printed under `held back`, and the run succeeds.

### User Story 2 - Weekly refresh pull request (Priority: P2)

Every Monday, or on demand, the workflow refreshes and, if anything changed, opens or updates one PR whose required
checks run without anyone poking it.

**Why this priority**: it delivers the "without manual effort" part, but depends on US1.

**Independent Test**: dispatch the workflow manually and check the outcome: the branch is pushed, the PR is
opened/updated (or the job fails with the D8 annotation), and a `ci` run on `deps/template-refresh` exists.

**Acceptance Scenarios**:

1. **Given** no upstream releases since the last refresh, **When** the workflow runs, **Then** it succeeds and pushes
   nothing.
2. **Given** changes, **When** the workflow runs and no refresh PR is open, **Then** one PR from
   `deps/template-refresh` into `main` is opened with the D7 body and a `ci` run is dispatched on that branch.
3. **Given** an open refresh PR, **When** the workflow runs again with changes, **Then** the branch is force-pushed,
   the same PR's body is updated, no second PR is opened, and CI is dispatched again.
4. **Given** the "Allow GitHub Actions to create … pull requests" setting is off, **When** the workflow has changes,
   **Then** the branch is pushed, CI is dispatched, and the job fails with the D8 message.
5. **Given** a called vulnerability, **When** the workflow runs, **Then** it fails at the refresh step and pushes
   nothing.

### Edge Cases

- **Upstream retracts or deletes a version**: `@latest` skips retracted versions, so nothing special is needed.
- **A direct module becomes deprecated** (e.g. `lestrrat-go/jwx/v2` today): it stays on its latest v2. A major
  migration is a separate, human task (out of scope).
- **The universe doesn't settle within the existing 5 rounds**: the run fails as today.
- **Refresh makes a combination need a correction**: `corrections.json` records it as today, and the gates on the PR
  prove it.
- **A maintainer pushes a fix onto `deps/template-refresh`**: the next run rebuilds the branch from `main` and
  force-pushes, discarding it. The branch belongs to the workflow, so a fix goes in its own PR (or the refresh PR is
  merged first). The PR body says this.
- **Nothing new since the open refresh PR**: when the fresh refresh has the same `templates/go` tree as the remote
  `deps/template-refresh`, the workflow updates the PR body only. It doesn't push or dispatch CI, so it doesn't spend
  another gate-full run on an unchanged PR.
- **`main` moves while the PR is open** (strict protection): the maintainer uses "Update branch". A push by a human
  triggers `pull_request` CI normally, and otherwise the next weekly run rebuilds from `main`.
- **govulncheck reports a called standard-library vulnerability**: the run fails (D4). The remedy is a separate task
  that raises the toolchain (D10 forbids the tool from doing it).
- **The local run is interrupted (Ctrl-C)**: restore-on-failure covers errors, not signals. Recover with
  `git checkout -- templates/go && git clean -fd templates/go`, the same as today.
- **A merged refresh turns out bad**: revert its merge commit. The next run proposes the same versions again, so hold
  the module back by pinning its seed (a manual `go.mod.tmpl` edit) until upstream is fixed.
- **The PR is merged or closed between runs**: the next run reuses the branch name from fresh `main` and opens a new
  PR.
- **Network or proxy failure during `go get` / `govulncheck`**: the run fails, `templates/go/` is restored (D4a),
  and the scheduled job shows red.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The lockfile tool MUST accept a refresh flag (`-upgrade`). Without it, it MUST NOT upgrade or scan,
  and on today's tree its output files MUST be identical to today's (D5).
- **FR-002**: With `-upgrade`, each atom repository MUST select `@latest` for every direct require under the seed's
  `go` and `toolchain` pins before shared resolution (D1). Modules that can't move MUST be kept and reported as held
  back (D2).
- **FR-003**: In both modes, after shared resolution the tool MUST rewrite every require version in
  `templates/go/base/go.mod.tmpl` to the resolved version, and MUST NOT touch any other line (D3, D10). Every seed
  MUST equal the highest version of that module across the atom lockfiles.
- **FR-004**: With `-upgrade`, the tool MUST run govulncheck in every atom repository before writing to
  `templates/`, and MUST exit non-zero, naming the atom, when govulncheck reports a called vulnerability (D4).
- **FR-004a**: On any failure the tool MUST restore `templates/go/modules/` and `templates/go/base/go.mod.tmpl` to
  their pre-run content (D4a).
- **FR-005**: `make templates-refresh` MUST run the tool with `-upgrade`, passing the `govulncheck` installed by
  `make setup` and an optional report path (`REFRESH_REPORT`). The report is a Markdown file listing upgraded seeds
  (old → new) and held-back modules, which the workflow uses as the PR body (D6, D7).
- **FR-006**: `.github/workflows/deps-refresh.yml` MUST run on a weekly cron and on `workflow_dispatch` with exactly
  the `contents`, `pull-requests` and `actions` write permissions, and MUST do nothing visible when the refresh
  changes nothing (D7).
- **FR-007**: When the refresh changes files, the workflow MUST push `deps/template-refresh`, open or update exactly
  one PR into `main`, and dispatch `ci.yml` on that branch. `ci.yml` MUST accept `workflow_dispatch` (D7).
- **FR-008**: When PR creation is refused, the workflow MUST fail with the D8 message after pushing and dispatching.
- **FR-009**: The PR body MUST list the upgraded seeds (old → new), the held-back modules, and the CI-dispatch note.
  The workflow MUST NOT enable auto-merge.
- **FR-010**: `CLAUDE.md` ("Working on templates") MUST document `make templates-refresh` and the seed-rewrite rule.

### Key Entities

- **Atom repository**: one generated repository per lock key. It is where upgrades, tidy and govulncheck run.
- **Universe**: the module → highest-version map shared by all atoms.
- **Seed list**: the require block of `templates/go/base/go.mod.tmpl`, the only version input to an ordinary run.
- **Refresh PR**: the single open PR from `deps/template-refresh` into `main`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: After a refresh, 100% of direct modules in the lockfiles are at their latest same-major release or
  listed as held back.
- **SC-002**: A `make templates-gomod` straight after a refresh produces zero changed files.
- **SC-003**: A refresh never produces lockfiles in which an atom calls a known-vulnerable function. Such runs fail
  instead.
- **SC-004**: A refresh PR reaches merge-ready (both required checks reported on its head) with zero manual steps,
  once the repository setting allows Actions to open pull requests.
- **SC-005**: At most one refresh PR is open at any time.

## Assumptions

- Upstream module proxies and the Go vulnerability database are reachable from GitHub-hosted runners.
- The owner decides separately whether to enable "Allow GitHub Actions to create and approve pull requests". The
  design works either way (D8). This decision does not block implementation.
- Out of scope: major-version upgrades, changing the Go directive/toolchain policy, upgrading initializr's own
  `go.mod`, upgrading the tool versions pinned in generated Makefiles, and auto-merge.

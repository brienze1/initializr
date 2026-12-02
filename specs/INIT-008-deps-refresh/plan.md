# Implementation Plan: Scheduled dependency refresh for template lockfiles

**Branch**: `init-008` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-008-deps-refresh/spec.md`

## Summary

Extend the lockfile tool (`scripts/lockfiles`) with an `-upgrade` mode. It moves each atom's direct dependencies to
`@latest` under the seed's `go`/`toolchain` pins, reports held-back modules, scans every atom with govulncheck, and
writes a Markdown report. In every run the tool rewrites the seeds in `templates/go/base/go.mod.tmpl` to the
resolved versions, and on any failure it restores `templates/go/`. A `make templates-refresh` target wraps it, and a
weekly + manual workflow `.github/workflows/deps-refresh.yml` pushes `deps/template-refresh`, opens or updates the
PR, and dispatches `ci.yml` on that branch. `ci.yml` gains `workflow_dispatch:`. No product code (`cmd/`,
`internal/`, `pkg/`, `templates/` payloads) changes.

## Technical Context

**Language/Version**: Go 1.27 (root `go.mod`). The generated repos stay on `go 1.26.0` / `toolchain go1.27.4`.

**Primary Dependencies**: `golang.org/x/mod/{modfile,semver}` (already used by the tool), `go` CLI, `govulncheck`
v1.9.0 (installed by `make setup`), `gh` CLI (preinstalled on GitHub-hosted runners).

**Storage**: files under `templates/go/` (lockfiles, `corrections.json`, `base/go.mod.tmpl`).

**Testing**: Godog BDD (`test/integration/`). The refresh's network-bound behaviour is proven by running it
(quickstart.md). BDD locks the structural contract and the seed ⇔ lock invariant.

**Target Platform**: developer macOS/Linux, plus `ubuntu-latest` GitHub-hosted runners.

**Project Type**: CLI repository with build tooling.

**Performance Goals**: the refresh job finishes within its 120-minute timeout. Upgrade adds one `go get` per atom,
with a per-module fallback only when the batch fails, and one govulncheck per atom (32).

**Constraints**: no new third-party actions. Use `GITHUB_TOKEN` only. No auto-merge. Keep the toolchain policy
(spec D10).

**Scale/Scope**: 32 atoms, ~508 combinations, 18 seeds.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Agent-first CLI**: ✅ the initializr CLI is untouched. The maintainer tool is non-interactive, and every
  failure exits non-zero with the failing atom or step named.
- [x] **II. Green on arrival**: ✅ the refresh re-verifies every combination with `go mod tidy`, and the refresh PR
  must pass `validate` + `gate-full` (the dispatched CI) before it can merge.
- [x] **III. Architecture skills**: ✅ no file under `internal/`, `cmd/`, `pkg/` or a template payload changes.
  `scripts/lockfiles` is build tooling, which belongs to the Build block (`makefile.md` + baseline `comments.md`,
  `naming-conventions.md`). Its new code is split by concern into files of package `main`.
- [x] **IV. BDD-first**: ✅ `test/integration/features/maintenance/dependency_refresh.feature` lists every
  requirement that a hermetic test can lock (FR-003 invariant, FR-005, FR-006–FR-009 structure, FR-010). The red
  ones are proven red before implementation, and the invariant scenario is proven to catch a seed/lock mismatch.
  Nothing is mocked. The network-bound refresh (FR-002/FR-004/FR-004a) is validated by running it (quickstart), not
  faked.
- [x] **V. Only what was selected**: ✅ generated output doesn't change shape, only versions. The golden excludes
  `go.mod`/`go.sum`, and `go.mod.tmpl` lines are replaced by the locks at generation time.
- [x] **VI. No secrets**: ✅ the workflow uses the ephemeral `GITHUB_TOKEN` through `GH_TOKEN` env only. Nothing is
  written to files or logs.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-008-deps-refresh/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── lockfiles-cli.md      # flags, exit status, output lines, report format
│   └── deps-refresh-workflow.md
├── checklists/
└── tasks.md
```

### Source Code (repository root)

```text
scripts/lockfiles/
├── main.go          # flags; flow: generate → tidy → [upgrade] → universe → [vulncheck] → write → seeds → verify; fail() restores
├── upgrade.go       # NEW: direct requires → go get @latest under go/toolchain pins; held-back detection
├── vulncheck.go     # NEW: govulncheck per atom, exit 3 → failure naming the atom
├── seeds.go         # NEW: rewrite require versions in base/go.mod.tmpl from the universe
└── report.go        # NEW: Markdown report (upgraded seeds old → new, held back)
Makefile             # templates-refresh target (+ .PHONY), REFRESH_REPORT ?=
.github/workflows/
├── ci.yml           # + workflow_dispatch:
└── deps-refresh.yml # NEW
test/integration/
├── features/maintenance/dependency_refresh.feature   # NEW
└── steps/then_lockfile_steps_test.go                 # NEW generic step: seeds equal highest locked version
                                                      # (+ registration in step_definitions_test.go)
CLAUDE.md            # "Working on templates": templates-refresh + seed rule
```

**Structure Decision**: tooling-only change. Build block for `scripts/`, `Makefile` and `.github/`; Tests block for
`test/`. Block order: Tests (red) → Build → Tests (green) → docs.

### Main flow (`scripts/lockfiles/main.go`)

1. Parse flags: `-upgrade`, `-govulncheck <path>` (default `govulncheck`), `-report <path>` (default none).
2. Snapshot `base/go.mod.tmpl` bytes, then move `modules/` aside as today. From here every fatal error goes through
   `fail()`, which removes any new `modules/`, moves the previous one back, rewrites the snapshot, and exits 1.
3. Generate each atom and `go mod tidy` it (unchanged).
4. **If `-upgrade`**, for each atom: read `go`/`toolchain` from its `go.mod` and collect its direct requires. Run
   `go get <m>@latest … go@<go> toolchain@<toolchain>` in one batch. If the batch fails, run it per module, and a
   module whose `go get` fails is held back with the last stderr line as the reason. Then `go mod tidy`. A module
   whose selected version is below its `go list -m <m>@latest` version after the step is also held back ("latest
   vX not selectable"). Held-back entries are deduplicated by module across atoms.
5. Universe rounds (unchanged).
6. **If `-upgrade`**: run govulncheck in every atom directory. Exit status 3 → `fail("atom %s calls vulnerable code:\n%s")`.
   Any other non-zero status → `fail` with the output.
7. Write lockfiles (unchanged). Then rewrite the seeds from the universe (both modes) and record each changed seed
   (old → new).
8. Rebuild, verify combinations, and write `corrections.json` (unchanged).
9. **If `-report`**: write the report (contracts/lockfiles-cli.md). Print `held back <module> <version>: <reason>`
   lines in both cases.

### BDD (`test/integration/features/maintenance/dependency_refresh.feature`, tag `@dependency_refresh`)

| Scenario | Locks | Red before code? |
|---|---|---|
| The Makefile offers a dependency refresh (`templates-refresh:` + `-upgrade`) | FR-005 | yes |
| The refresh workflow runs weekly and on demand, with exactly the three write permissions | FR-006 | yes (file missing) |
| The refresh workflow pushes one branch, opens or updates its PR, dispatches CI and never auto-merges | FR-007, FR-009 | yes |
| The refresh workflow fails loudly when it cannot open the PR | FR-008 | yes |
| CI can be dispatched on a branch (`workflow_dispatch:` in ci.yml) | FR-007 | yes |
| Every seed in `go.mod.tmpl` equals the highest locked version of that module | FR-003 | no: invariant holds today. Proven to catch a mismatch by temporarily lowering a seed |
| Scope guard: the refresh workflow never touches `.github/` and only commits `templates/go` | FR-007 | yes |
| `CLAUDE.md` documents `make templates-refresh` | FR-010 | yes |

New generic step (in `then_lockfile_steps_test.go`, file stays well under 200 lines): ``every require in the file
"<tmpl>" should have the highest version of that module among the files matching "<glob>"``. It parses
`\t<path> v<version>` lines (skipping template directives) and compares them with `semver.Max` over the requires of
every matching lockfile.

## Complexity Tracking

No constitution violations.

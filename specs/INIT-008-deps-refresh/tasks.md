# Tasks: Scheduled dependency refresh for template lockfiles

**Input**: `specs/INIT-008-deps-refresh/` (spec.md, plan.md, research.md, data-model.md, contracts/, quickstart.md)

**Tests**: mandatory (constitution IV). Write the scenarios first and prove them red, except the seed invariant
(T004), which holds today and is proven to catch a mismatch instead.

## Format: `[ID] [P?] [Story] Description`

Blocks (CLAUDE.md): `test/**` → Tests; `scripts/lockfiles/**`, `Makefile`, `.github/**` → Build
(`makefile.md` + `comments.md`, `naming-conventions.md`).

---

## Phase 1: Setup

- [ ] T001 Confirm the branch `init-008` is based on a freshly fetched `origin/main`, and that `make bdd-fast` is
  green before any change (baseline).

## Phase 2: Foundational (Tests block: red scenarios + generic step)

- [ ] T002 Load the Tests block skills (`bdd-testing.md`, `bdd-feature-files.md`, `bdd-step-definitions.md`,
  `testing-setup.md`, `mock-generic.md`).
- [ ] T003 Add the generic step ``every require in the file "<tmpl>" should have the highest version of that module
  among the files matching "<glob>"`` in `test/integration/steps/then_lockfile_steps_test.go`, and register it in
  `test/integration/steps/step_definitions_test.go`. Parse lines matching `^\t(\S+) (v\S+)$`. The highest version is
  `semver.Max` over the require blocks of every file matching the glob (`golang.org/x/mod/modfile`). On failure, list
  each mismatching module with its seed and locked version, and say to run `make templates-gomod`.
- [ ] T004 Create `test/integration/features/maintenance/dependency_refresh.feature` (`@all @maintenance
  @dependency_refresh`) with the 8 scenarios of plan.md § BDD, using the existing steps (`the file … should
  contain`, `… should not contain`, `… should exist`) and T003's step.
- [ ] T005 Run `make bdd TAG=@dependency_refresh`. Expect the 7 structural scenarios red and the seed invariant
  green. Then lower one seed in `templates/go/base/go.mod.tmpl` locally, see the invariant fail, and revert. Commit
  the red features (`/create-tests`).

## Phase 3: User Story 1 — Refresh the lockfiles locally (P1) 🎯 MVP

**Goal**: `make templates-refresh` upgrades, scans, rewrites seeds, and restores on failure.
**Independent test**: quickstart steps 2–4 and 6.

- [ ] T006 [US1] Load the Build block skills (`makefile.md`, `comments.md`, `naming-conventions.md`, plus
  `architecture.md` for the new files).
- [ ] T007 [US1] `scripts/lockfiles/main.go`:
  - add the flags `-upgrade`, `-govulncheck` and `-report` (contracts/lockfiles-cli.md);
  - snapshot `templates/go/base/go.mod.tmpl` before moving `modules/` aside;
  - replace `log.Fatal` in `check`/`run`/the settle loop with `fail()`, which deletes any partial `modules/`, moves
    `previous-modules` back, rewrites the snapshot, logs, and exits 1;
  - wire the steps in the order of plan.md § Main flow.
- [ ] T008 [P] [US1] `scripts/lockfiles/upgrade.go`: `upgrade(dir string) []heldBack`.
  - Read `go`/`toolchain` from `<dir>/go.mod` and list the direct requires (`!Indirect`).
  - Run `go get <m>@latest… go@<go> toolchain@<toolchain>` as one batch. If it fails, retry per module, and a
    failed module becomes a `heldBack` with the last stderr line.
  - Run `go mod tidy`. Compare each direct module's selected version with `go list -m -f {{.Version}} <m>@latest`;
    a lower selected version becomes `heldBack{reason: "latest <v> not selectable"}`. Print `upgraded <atom>`.
- [ ] T009 [P] [US1] `scripts/lockfiles/vulncheck.go`: `vulncheck(binary, dir, key string) error`. Runs
  `<binary> ./...` in `dir`. Exit 0 → print `vulncheck ok <key>`. Exit 3 → error `atom <key> calls vulnerable code:`
  + output. Any other failure → error with the output.
- [ ] T010 [P] [US1] `scripts/lockfiles/seeds.go`: `rewriteSeeds(path string, universe map[string]string)
  []seedChange`. Line-wise regex `^(\t)(\S+) (v\S+)$`. Replace the version when the universe has the module and it
  differs, and leave every other line byte-identical. Print `seed <m> <from> => <to>`.
- [ ] T011 [P] [US1] `scripts/lockfiles/report.go`: `writeReport(path string, changes []seedChange, held
  []heldBack)`, Markdown per contracts/lockfiles-cli.md (`None.` for empty sections). Held-back entries are unique
  by module and sorted, and `held back …` lines are printed in both cases.
- [ ] T012 [US1] `Makefile`:
  - add `templates-refresh` to `.PHONY`;
  - add `REFRESH_REPORT ?=`;
  - add the recipe `go run ./scripts/lockfiles -upgrade -govulncheck $(GOBIN_DIR)/govulncheck $(if
    $(REFRESH_REPORT),-report $(REFRESH_REPORT))`.
- [ ] T013 [US1] Run `go vet ./scripts/...`, then `make templates-gomod`. Expect `git status --porcelain
  templates/go` to be empty, which shows ordinary runs are unchanged on today's tree.
- [ ] T014 [US1] Run `make templates-refresh REFRESH_REPORT=<scratch>/refresh.md`, then check:
  - quickstart step 3;
  - `make templates-gomod` afterwards yields no diff (step 4);
  - restore-on-failure with a missing govulncheck (step 6) and a stub govulncheck that exits 3 (step 6b).
  Commit the refreshed `templates/go/` as its own commit.

## Phase 4: User Story 2 — Weekly refresh pull request (P2)

**Goal**: scheduled/manual workflow pushes the branch, opens/updates one PR, dispatches CI, and fails loudly when
the PR is refused.
**Independent test**: the BDD structural scenarios now, and a manual dispatch after merge (quickstart step 7).

- [ ] T015 [P] [US2] `.github/workflows/ci.yml`: add `workflow_dispatch:` under `on:`. Nothing else changes.
- [ ] T016 [US2] Create `.github/workflows/deps-refresh.yml` exactly per contracts/deps-refresh-workflow.md
  (triggers, permissions, concurrency, steps 1–8 incl. 3b unchanged-tree skip, the PR body note, the `::error::`
  fallback). No `gh pr merge` and
  no `--auto`.
- [ ] T017 [US2] Lint the workflow files with `actionlint` (`go run github.com/rhysd/actionlint/cmd/actionlint@latest
  .github/workflows/*.yml`), and fix every finding.

## Phase 5: Polish

- [ ] T018 Update `CLAUDE.md` § "Working on templates": a bullet on `make templates-refresh` (direct deps @latest
  under the go/toolchain pins, govulncheck per atom, seeds follow locks, weekly `deps-refresh` workflow).
- [ ] T019 Run `make bdd TAG=@dependency_refresh` (all green), then `make sort-imports`, `make validate` and
  `make gate-full`.
- [ ] T020 `/refactor-diff` until clean, rebase on `origin/main` (on conflict in `templates/go/modules/**` take
  origin's and rerun `make templates-gomod`), push, open the PR, and merge on green `validate` + `gate-full`.

---

## Dependencies & Execution Order

- T001 → T002–T005 (red first) → US1 (T006–T014) → US2 (T015–T017) → Polish (T018–T020).
- US2 depends on US1 only for the `templates-refresh` target name. Its files can be written in parallel with US1.
- Within US1, T008–T011 are separate files ([P]). T007 wires them and T012–T014 follow.

## Parallel Example: User Story 1

```
T008 upgrade.go   T009 vulncheck.go   T010 seeds.go   T011 report.go   (then T007 wires them)
```

## Implementation Strategy

MVP = US1: a maintainer can refresh locally and land a PR by hand. US2 automates it weekly.

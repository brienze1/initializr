# Research: INIT-008 dependency refresh

All findings were verified on 2026-12-02 against `origin/main` @ `bcdc6c5`, with go1.27.4.

## R1 — Upgrade scope

- **Decision**: direct requires only: `go get <m>@latest … go@1.26.0 toolchain@go1.27.4` in each atom repo.
- **Rationale**: tried on `api.server-gin+http-client+postgres+redis+sqs` (scratch generation).
  - `go get -u -t ./...` raised `go 1.26.0` → `go 1.26.10` and moved 30+ indirect modules, including
    `modernc.org/libc` v1.22.5 → v1.82.14 underneath `glebarez/sqlite`, which pins an older modernc set.
  - Direct-only with the pins moved 4 direct + 14 indirect modules (aws, redis, miniredis, x/sys) and kept
    `go 1.26.0`. It built, and govulncheck reported 0 called vulnerabilities.
- **Alternatives**: `-u` for everything (rejected: directive drift, untested indirect jumps); `-u=patch` (rejected:
  misses minor releases, which is most of the freshness).

## R2 — Seeds must follow

- **Decision**: rewrite `base/go.mod.tmpl` versions from the universe in every run.
- **Rationale**: `internal/integration/renderer/lockfile.go` `mergeLockfiles` drops every require from the rendered
  template and replaces it with the atom locks. The tool moves `modules/` aside and generates from seeds, so seeds
  are its only version input, and without the rewrite the next `make templates-gomod` would undo a refresh. All 18
  seeds equal the highest locked version today, so the rewrite is a no-op on the current tree.
- **Alternatives**: rewrite only in `-upgrade` (rejected: an ordinary run that raises a seeded module through MVS
  would leave the seed stale, and the BDD invariant would fail for contributors for no reason).

## R3 — Vulnerability scan

- **Decision**: `govulncheck ./...` in each atom repo. Exit status 3 means called findings and fails the run.
- **Rationale**: in source mode govulncheck exits 3 only when vulnerable symbols are reachable. Findings in
  required-but-uncalled modules are informational (exit 0), which is the issue's "affects called code". Every
  third-party call site exists in some atom, and the gate already runs govulncheck (`make validate`) in 25
  combinations.
- **Alternatives**: scan all ~508 combinations (rejected: about 4 hours of runner time for no new call sites).

## R4 — CI on a PR opened with GITHUB_TOKEN

- **Decision**: the refresh workflow runs `gh workflow run ci.yml --ref deps/template-refresh`. It needs
  `workflow_dispatch:` in `ci.yml` and `actions: write` in the refresh workflow only. Decided by the task owner.
- **Rationale**: events caused by `GITHUB_TOKEN` don't start workflows, except `workflow_dispatch` and
  `repository_dispatch`. Branch protection on `main` requires the `validate` + `gate-full` contexts from the GitHub
  Actions app (15368), strict. A dispatched run's check runs attach to the branch head SHA, which is the PR head, so
  they satisfy the requirement. Gates run inside the scheduled run would attach to `main`'s SHA instead.
- **Alternatives**: running the gates inside the refresh workflow (rejected: the checks land on the wrong SHA, so
  the PR is unmergeable without a manual close/reopen); a PAT or GitHub App token (rejected: the brief says
  `GITHUB_TOKEN`).

## R5 — PR creation permission

- **Decision**: when PR creation is refused, fail with an `::error::` annotation, after pushing and dispatching CI.
- **Rationale**: `GET /repos/brienze1/initializr/actions/permissions/workflow` returns
  `can_approve_pull_request_reviews: false`, so `gh pr create` with `GITHUB_TOKEN` is refused ("GitHub Actions is not
  permitted to create or approve pull requests"). The owner decides on the setting, and the design works either way.

## R6 — PR lifecycle

- **Decision**: fixed branch `deps/template-refresh`, recreated from `main` and force-pushed each run. Find an open
  PR with `gh pr list --head deps/template-refresh --base main --state open`, then edit its body, or create one.
- **Rationale**: guarantees at most one open refresh PR (SC-005). A merged or closed PR leads to a fresh one next run.

## R7 — Schedule and runtime

- **Decision**: cron `0 6 * * 1` (Mondays 06:00 UTC), `timeout-minutes: 120`, `concurrency: deps-refresh` without
  cancel-in-progress.
- **Rationale**: the current `make templates-gomod` dominates the runtime (508 tidies). Upgrade adds 32 `go get`
  batches and 32 govulncheck runs, each seconds to a minute with a warm module cache.

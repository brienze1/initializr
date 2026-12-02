# Quickstart: validating INIT-008

Prerequisites: `make setup` (installs govulncheck v1.9.0), network access to the module proxy and vuln DB.

1. **BDD contract**: `make bdd TAG=@dependency_refresh` → all scenarios pass.
2. **Ordinary run is a no-op on a fresh tree**: `make templates-gomod && git status --porcelain templates/go` →
   empty (seeds already equal locks).
3. **Refresh**: `make templates-refresh REFRESH_REPORT=/tmp/refresh.md` → exit 0. Then check:
   - stdout has `upgraded <atom>` ×32 and `vulncheck ok <atom>` ×32;
   - `git diff templates/go/base/go.mod.tmpl` changes only version tokens, and the `go 1.26.0` /
     `toolchain go1.27.4` lines are unchanged;
   - `/tmp/refresh.md` lists the same seed changes.
4. **Refresh is stable**: `make templates-gomod` straight after step 3 → `git status` shows no further change.
5. **Gates**: `make validate` and `make gate-full` pass on the refreshed tree.
6. **Restore on failure**: run `make templates-refresh GOBIN_DIR=/nonexistent` (govulncheck missing) → exit 1, and
   `git status --porcelain templates/go` shows only what was there before the run.
6b. **Called vulnerability fails and restores**: write a stub script that prints `Vulnerability #1: GO-0000-0000` and
   exits 3. Run `go run ./scripts/lockfiles -upgrade -govulncheck <stub>` → exit 1, the output contains
   `atom api.auth-jwt.server-fiber calls vulnerable code:`, and `git status --porcelain templates/go` is unchanged.
7. **Workflow** (after merge): Actions → deps-refresh → Run workflow. Expect either `nothing to refresh`, or the
   branch pushed, a `ci` run on `deps/template-refresh`, and the PR opened/updated. If the repository setting is
   still off, expect the job to fail with the D8 annotation.

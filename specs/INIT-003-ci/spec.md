# INIT-003 — CI for this repo

Issue: #13 · Branch: `init-003`

## Goal

Every pull request into `main` (and every push to `main`) runs the same gates `/implement-task` runs locally, so a PR
can only merge green.

## Requirements

- **FR-001** A GitHub Actions workflow `ci` runs on `pull_request` and on `push` to `main`.
- **FR-002** Job `validate`: Go toolchain from `go.mod` (`toolchain` directive), `make setup`, `make validate`
  (static checks, unit + BDD including the 6-combination `@gate`, coverage ≥ 65%).
- **FR-003** `validate` fails when `make validate` rewrote any tracked file (`goimports`, `betteralign` run with
  `-w`/`-apply`): `git diff --exit-code` after it.
- **FR-004** Job `gate-full`: `make setup`, `make gate-full` (the other 10 block combinations), in parallel with
  `validate`.
- **FR-005** Superseded runs on the same ref are cancelled; the workflow token is read-only.
- **FR-006** `main` requires both checks (`validate`, `gate-full`) to pass before a PR merges.

## Out of scope

Release publishing (INIT-002); CI inside generated repositories.

## Testing

Build-block change only: no Go code changes, so no BDD scenarios. The workflow proves itself on its own PR — both
checks must run and pass there before merge.

## Tasks

- [x] T001 Add `.github/workflows/ci.yml` (FR-001…FR-005)
- [x] T002 Open the PR and confirm both checks run green
- [x] T003 Require `validate` and `gate-full` on `main` (FR-006)

# Implementation Plan: Remote repo creation — git init, GitHub repo, initial push

**Branch**: `init-004` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-004-remote-repo/spec.md`

## Summary

`initializr new` gains `--git` (local repo on `main` with one commit), `--github owner/name` (implies `--git`;
creates the repo through the GitHub REST API and pushes `main`) and `--visibility private|public`. A preflight
(token accepted, name free) runs before anything is written; a failure after the write restores the target and, if
the repo was already created, deletes it. Git goes through go-git (token only in memory), GitHub through a `net/http`
webservice; a new error class `remote` (exit 5) covers git/GitHub failures. All decisions and their rationale:
[research.md](research.md); types: [data-model.md](data-model.md); CLI/API contract:
[contracts/cli-remote.md](contracts/cli-remote.md).

## Technical Context

**Language/Version**: Go 1.26 (toolchain go1.27.4, per `go.mod`)

**Primary Dependencies**: cobra (existing), go-playground/validator (existing), **new**: `github.com/go-git/go-git/v5`
v5.19.4. GitHub API via stdlib `net/http`.

**Storage**: local filesystem (target dir, `.git`); GitHub (remote)

**Testing**: Godog BDD in `test/integration/` running the real binary; fakes: generic `httptest` ApiMock
(`INITIALIZR_GITHUB_API_URL`) + local bare git repo (`clone_url`). Unit tests only for new domain logic
(`test/unit/domain/`: `RepositoryName.Validate`, `PublicationRequest`) — the domain is allowed unit tests by the
constitution (IV).

**Target Platform**: macOS/Linux CLI (Homebrew)

**Project Type**: CLI (agent-first)

**Performance Goals**: each GitHub API call ≤ 30 s (timeout), no retries (FR-017)

**Constraints**: token never on disk/logs/output (FR-005); generation without `--github` stays offline; no change to
`internal/domain/entity/generation_request.go`, `templates/go/**`, `scripts/lockfiles`,
`test/integration/testdata/golden/**` (owned by the parallel INIT-011 session); additive changes in `internal/infra/`
and `cmd/` (parallel MCP session #15) — in particular `dto.NewGenerateRequest`'s signature stays unchanged.

**Scale/Scope**: 4 GitHub endpoints, 1 git flow, ~30 new/changed Go files, ~5 feature files

## Constitution Check

- [x] **I. Agent-first CLI** — no prompts; JSON gains `git`/`github` objects; every failure has class + code + exit
  code (new `remote` = 5); `--dry-run` writes nothing and calls only read-only `GET`s; generation itself still
  needs no network (only the opt-in `--github`); the cobra command only maps flags into the DTO.
- [x] **II. Green on arrival** — no template changes; generated repos are byte-identical without the flags (golden
  test untouched and still green); `--git` commits exactly the generated files, so the gate combinations are
  unaffected.
- [x] **III. Architecture skills** — every file below has its layer and skill; work is ordered by block (Domain →
  Application → Integration·In → Integration·Out → Infrastructure → Packages → Tests → Build).
- [x] **IV. BDD-first** — feature files listed per requirement (BDD map below) and written red first; only GitHub
  (httptest) and the git remote (bare repo) are faked; unit tests only for domain entities.
- [x] **V. Only what was selected** — nothing reaches the generated repo except the `.git` directory when asked; no
  template or skill changes.
- [x] **VI. No secrets** — token read inline from properties, sent only as an HTTP header / in-memory BasicAuth, never
  stored in entities/DTOs (so never logged); BDD asserts its absence from stdout, stderr (with `LOG_LEVEL=debug`),
  generated files and `.git/config`; fixtures use an obviously fake value.

Post-design re-check: still all ✅ (no violations; Complexity Tracking empty).

## Project Structure

### Documentation (this feature)

```text
specs/INIT-004-remote-repo/
├── spec.md · plan.md · research.md · data-model.md · quickstart.md · tasks.md
├── contracts/cli-remote.md
└── checklists/requirements.md · checklists/remote-security.md
```

### Source Code (repository root) — by block

```text
# Domain (entities.md, enums.md)
internal/domain/enums/visibility.go                     NEW
internal/domain/enums/visibility/value.go               NEW
internal/domain/entity/repository_name.go               NEW
internal/domain/entity/account.go                       NEW
internal/domain/entity/remote_repository.go             NEW
internal/domain/entity/publication_request.go           NEW
internal/domain/entity/publication_result.go            NEW
internal/domain/entity/generation_result.go             + Publication field
internal/domain/entity/target_state.go                  + IsRepository()

# Application (usecases.md, services.md, adapters.md)
internal/application/usecase/validate_publication.go    NEW
internal/application/usecase/find_account.go            NEW
internal/application/usecase/ensure_repository_available.go NEW
internal/application/usecase/create_repository.go       NEW
internal/application/usecase/delete_repository.go       NEW
internal/application/usecase/commit_project.go          NEW
internal/application/usecase/push_project.go            NEW
internal/application/usecase/restore_target.go          NEW
internal/application/adapter/generate_project.go        Generate(ctx, request, publication)
internal/application/service/generate_project.go        orchestration per research R8

# Integration·In (controllers.md, error-handler.md, dtos.md, adapters.md)
internal/integration/entrypoint/dto/generate_request.go  + Git/GitHub/Visibility, WithPublication, ToPublicationEntity
internal/integration/entrypoint/dto/generate_response.go + Git/GitHub (omitempty)
internal/integration/entrypoint/dto/git_result.go        NEW
internal/integration/entrypoint/dto/github_result.go     NEW
internal/integration/entrypoint/controller/generate.go   passes request.ToPublicationEntity()
internal/integration/entrypoint/enums/errorclass/value.go + Remote (502)

# Integration·Out (webservices.md, persistence.md, dtos.md, adapters.md)
internal/integration/adapter/github_webservice.go       NEW
internal/integration/adapter/git_persistence.go         NEW
internal/integration/adapter/publication_validator.go   NEW
internal/integration/adapter/target_persistence.go      + usecase.RestoreTarget
internal/integration/webservice/github.go               NEW
internal/integration/webservice/dto/account.go          NEW
internal/integration/webservice/dto/repository.go       NEW
internal/integration/webservice/dto/create_repository_request.go NEW
internal/integration/webservice/dto/error_response.go   NEW
internal/integration/persistence/git.go                 NEW
internal/integration/persistence/target.go              + Restore
internal/integration/validation/publication_validator.go NEW

# Infrastructure (dependency-injection.md, properties.md, rest-router.md)
internal/infra/properties/properties.go                 + GitHub{ApiURL, Token()}
internal/infra/dependency/http/client.go                NEW (*http.Client, 30 s timeout; no setter — the BDD runs the
                                                        binary as a subprocess and fakes GitHub by URL, like assets/)
internal/infra/dependency/integration/github_webservice.go NEW
internal/infra/dependency/integration/git_persistence.go   NEW
internal/infra/dependency/integration/publication_validator.go NEW
internal/infra/dependency/application/generate_project.go  + new use cases
internal/infra/server/cli/generate_command.go           + --git, --github, --visibility
internal/infra/server/cli/exit_code.go                  + remote → 5
internal/infra/server/cli/presenter.go                  + text lines (FR-016)

# Packages (pkg-generic.md, pkg-errs.md)
pkg/errs/remote_error.go                                NEW
pkg/errs/detailed_error.go                              NEW (WithDetails)

# Tests (bdd-*.md, testing-setup.md, mock-generic.md, mock-api.md)
test/integration/mock/api.go                            NEW generic ApiMock
test/integration/steps/given_api_steps_test.go          NEW
test/integration/steps/then_api_steps_test.go           NEW
test/integration/steps/step_definitions_test.go         + ApiMock lifecycle, {{api}}
test/integration/steps/helpers_test.go                  + {{api}} expansion
test/integration/features/remote/*.feature              NEW (BDD map)
test/unit/domain/publication_request_test.go            NEW

# Build (makefile.md)
go.mod / go.sum                                         + go-git
```

**Structure Decision**: the existing single-module layout; every new file is placed per `architecture.md`'s
"Where does this go?" table. Git is a filesystem-backed store → `persistence`; GitHub is an external API →
`webservice`; input checks → the existing `integration/validation` package next to `generation_validator.go`.

## BDD map (written by `/create-tests`, all tagged `@remote`)

| Feature file | Covers |
|---|---|
| `test/integration/features/remote/git_commit.feature` | FR-001, FR-010, FR-012 (no flags → no `git`/`github`), FR-015, FR-016 (`--git` text), US1 |
| `test/integration/features/remote/github_publish.feature` | FR-002, FR-003, FR-005, FR-007, FR-014, FR-016, US2 (user owner, org owner, implies `--git`, default private, `GH_TOKEN` precedence, token absent everywhere, origin URL credential-free) |
| `test/integration/features/remote/github_errors.feature` | FR-004, FR-006, FR-008, FR-009, FR-017, US3 1–4 (missing/rejected token, existing repo, invalid `--github`/`--visibility` outline, API 5xx, create 422 name taken) — each asserts nothing was written and no `POST` was sent |
| `test/integration/features/remote/github_rollback.feature` | FR-011, US3 5–6 (create fails → target restored; push fails → repo deleted + restored; delete fails → `remoteCleanup: failed`; pre-existing files kept with `--force`) |
| `test/integration/features/remote/github_dry_run.feature` | FR-013, US4 (only `GET`s, nothing written, preflight errors identical, `--git` dry run offline) |

Commit failure (INIT-44502) cannot be provoked through the CLI without faking the local filesystem below git; it is
exercised by the same rollback path as create/push failures and needs no separate scenario.

## Complexity Tracking

No violations.

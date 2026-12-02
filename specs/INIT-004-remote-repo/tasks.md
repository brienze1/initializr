---
description: "Task list for INIT-004 remote repo creation"
---

# Tasks: Remote repo creation — git init, GitHub repo, initial push

**Input**: `specs/INIT-004-remote-repo/` (spec.md, plan.md, research.md, data-model.md, contracts/cli-remote.md). "Design decision Rn" means section Rn of research.md.

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Tests**: MANDATORY (constitution IV, BDD-first). Each user story begins with Godog feature files in
`test/integration/features/remote/` that are proven red before implementation.

**Organization**: grouped by user story. Inside each phase, files are grouped by block, following CLAUDE.md:
Domain → Application → Integration·In → Integration·Out → Infrastructure → Packages → Tests → Build. Load the
block's skills before touching its files.

**Off-limits** (parallel sessions): `internal/domain/entity/generation_request.go`, `templates/go/**`,
`scripts/lockfiles`, `test/integration/testdata/golden/**`. `dto.NewGenerateRequest` keeps its signature.

## Format: `[ID] [P?] [Story] Description`

---

## Phase 1: Setup

- [ ] T001 Add `github.com/go-git/go-git/v5@v5.19.4` to `go.mod`/`go.sum` (`go get`, then `go mod tidy` after first use) and confirm `make dependency-check` reports no vulnerabilities
- [ ] T002 [P] Create the generic HTTP mock `test/integration/mock/api.go` per `mock-api.md`: canned responses per method+path (default and per index), records method, path, headers and body of every request, `Reset()` between scenarios, `URL()`
- [ ] T003 Wire the ApiMock into `test/integration/steps/step_definitions_test.go` (one server per suite, reset in `before()`) and add the `{{api}}` placeholder to `expand` in `test/integration/steps/helpers_test.go`

---

## Phase 2: Foundational (blocks every story)

- [ ] T004 [P] Add `pkg/errs/remote_error.go` (`RemoteError`, status 502, `Unwrap`) and `pkg/errs/detailed_error.go` (`WithDetails` keeps code, status and description and appends details), per `pkg-generic.md`
- [ ] T005 Add `Remote enums.ErrorClass = "remote"` for `http.StatusBadGateway` in `internal/integration/entrypoint/enums/errorclass/value.go`, and map `errorclass.Remote` → 5 in `internal/infra/server/cli/exit_code.go`
- [ ] T006 [P] Add `enums.Visibility` in `internal/domain/enums/visibility.go` and `internal/domain/enums/visibility/value.go` (Private, Public, Unknown; `GetVisibility`)
- [ ] T007 [P] Add `entity.RepositoryName` (`internal/domain/entity/repository_name.go`), `entity.Account` (`account.go`) and `entity.RemoteRepository` (`remote_repository.go`) per data-model.md
- [ ] T008 Add `entity.PublicationRequest` (`internal/domain/entity/publication_request.go`, with the Field*/DefaultBranch/CommitMessage constants) and `entity.PublicationResult` (`publication_result.go`); add `Publication PublicationResult` to `internal/domain/entity/generation_result.go` and `IsRepository()` to `internal/domain/entity/target_state.go`
- [ ] T009 [P] Unit-test the domain rules in `test/unit/domain/publication_request_test.go`: repository name rules (FR-004 valid/invalid table), visibility defaults and errors, `Normalize` implying git, `ConflictsWith`, `PlannedResult`
- [ ] T010 Add the use case interfaces `internal/application/usecase/{validate_publication,find_account,ensure_repository_available,create_repository,delete_repository,commit_project,push_project,restore_target}.go` per data-model.md
- [ ] T011 Change `internal/application/adapter/generate_project.go` to `Generate(ctx, request, publication)`. Update the service method in `internal/application/service/generate_project.go` to accept it (no behaviour change when no publication is requested); the controller call is updated in T012, so do T011 and T012 as one compile unit
- [ ] T012 Add `Git`, `GitHub` and `Visibility` to `internal/integration/entrypoint/dto/generate_request.go` with `WithPublication(...)` and `ToPublicationEntity()`. Pass the publication to the service in `internal/integration/entrypoint/controller/generate.go`. Add the `--git`, `--github` and `--visibility` flags in `internal/infra/server/cli/generate_command.go` (chained through `WithPublication`)

**Checkpoint**: `make bdd-fast` green (existing behaviour unchanged).

---

## Phase 3: User Story 1 — local git repository (P1) 🎯 MVP

**Goal**: `--git` turns the target into a repo on `main` with one commit of exactly the generated files.
**Independent test**: `make bdd TAG=@git_commit`.

- [ ] T013 [US1] Write `test/integration/features/remote/git_commit.feature` (`@remote @git_commit`): commit created, its files equal `result.created`, `result.git.commit` matches `git rev-parse main`, no flags → no `git`/`github` objects, existing `.git` → exit 3 field `git` with the target unchanged, text output `Committed … on main`; with `HOME` set to the scenario root (no global git identity) `git log -1 --format=%an <%ae>|%s` shows `initializr <initializr@users.noreply.github.com>|Initial commit from initializr` (FR-015). Add any missing generic steps, e.g. "the stdout should contain the saved …", in the matching `test/integration/steps/*_test.go` file. Run it and prove it is red
- [ ] T014 [US1] Implement `internal/integration/validation/publication_validator.go` (`Validate` → INIT-40400 with every field error in details; `CheckTarget` → INIT-40409 when `ConflictsWith`), `internal/integration/adapter/publication_validator.go`, and the factory `internal/infra/dependency/integration/publication_validator.go`
- [ ] T015 [US1] Implement `internal/integration/persistence/git.go` (`gitPersistence.Commit`: `PlainInitWithOptions` on `refs/heads/main`, add exactly the generated paths, commit with the global identity or the `initializr` fallback and message `CommitMessage`, return the SHA; failures → INIT-44502 with a `dir: rolled back` detail), plus `internal/integration/adapter/git_persistence.go` and `internal/infra/dependency/integration/git_persistence.go`
- [ ] T016 [US1] Implement `Restore` in `internal/integration/persistence/target.go` (design decision R7) and embed `usecase.RestoreTarget` in `internal/integration/adapter/target_persistence.go`
- [ ] T017 [US1] Orchestrate in `internal/application/service/generate_project.go`: validate publication → inspect → `CheckTarget` → render → (dry run → `PlannedResult`) → write → commit (failure → restore). Result `CommittedResult`
- [ ] T018 [US1] Add `internal/integration/entrypoint/dto/git_result.go` and `github_result.go`, map them in `internal/integration/entrypoint/dto/generate_response.go` (omitempty pointers), and add the text lines in `internal/infra/server/cli/presenter.go` (FR-016)
- [ ] T019 [US1] `make sort-imports && make bdd TAG=@git_commit` green, then `make bdd-fast` green

---

## Phase 4: User Story 2 — create on GitHub and push (P1)

**Goal**: `--github owner/name [--visibility]` creates the repo (user or org endpoint) and pushes `main`; the token never leaks.
**Independent test**: `make bdd TAG=@github_publish`.

- [ ] T020 [US2] Write `test/integration/features/remote/github_publish.feature` (`@remote @github_publish`): user owner → `POST /user/repos`, org owner → `POST /orgs/acme/repos`, `private` default and `public`, implies `--git`, `GH_TOKEN` wins over `GITHUB_TOKEN` (Authorization header), bare remote `main` = `result.git.commit`, `origin` URL has no credentials, token absent from stdout, stderr (`LOG_LEVEL=debug`), generated files and `.git/config`, text `Pushed to <url>`. Add the generic API steps in `test/integration/steps/given_api_steps_test.go` and `then_api_steps_test.go`. Prove it is red
- [ ] T021 [US2] Add `GitHub{ApiURL, Token()}` to `internal/infra/properties/properties.go` (`INITIALIZR_GITHUB_API_URL` defaulting to `https://api.github.com`; `GH_TOKEN`, then `GITHUB_TOKEN`; re-read on every call; empty or whitespace-only values count as unset)
- [ ] T022 [P] [US2] Add the webservice DTOs `internal/integration/webservice/dto/{account,repository,create_repository_request,error_response}.go` per data-model.md (constructors, `ToEntity`, `IsNameTaken`)
- [ ] T023 [US2] Implement `internal/integration/webservice/github.go` (`Find`, `EnsureAvailable`, `Create`, `Delete` per contracts/cli-remote.md, with headers, codes INIT-41400/40502/41502/41409/42502/42409/43502/40500 and Debug Started/Finished logs without the token), `internal/integration/adapter/github_webservice.go`, `internal/infra/dependency/http/client.go` (30 s timeout) and `internal/infra/dependency/integration/github_webservice.go`
- [ ] T024 [US2] Implement `Push` in `internal/integration/persistence/git.go`: add `origin` with `RemoteRepository.CloneURL`, push `refs/heads/main:refs/heads/main`, set `BasicAuth{x-access-token, token}` only for `https://` URLs (never plain http or local paths); failure → INIT-45502
- [ ] T025 [US2] Extend the service orchestration in `internal/application/service/generate_project.go`: preflight (`Find`, `EnsureAvailable`) before render; after commit → `Create` → `Push`, giving result `PublishedResult`
- [ ] T026 [US2] `make sort-imports && make bdd TAG=@github_publish` green, then `make bdd-fast` green

---

## Phase 5: User Story 3 — typed failures and all-or-nothing rollback (P1)

**Goal**: every failure has its documented code, class and exit code, and leaves the target and GitHub as they were.
**Independent test**: `make bdd TAG="@github_errors || @github_rollback"`.

- [ ] T027 [US3] Write `test/integration/features/remote/github_errors.feature` (`@remote @github_errors`): missing token → 2 INIT-41400; 401 → 5 INIT-40502; repo exists → 3 INIT-41409; create 422 name taken → 3 INIT-42409; `GET /user` 500 → 5 INIT-41502; a Scenario Outline of invalid `--github` values and `--visibility` errors → 2 INIT-40400. Each asserts the target does not exist and that no `POST` was received when the failure comes before the write. Prove it is red
- [ ] T028 [US3] Write `test/integration/features/remote/github_rollback.feature` (`@remote @github_rollback`): create 500 → 5 INIT-43502 with the target gone and `dir: rolled back`; push to a missing bare path → 5 INIT-45502 with `DELETE /repos/acme/orders` received and `remoteCleanup: deleted acme/orders`; delete answering 403 → `remoteCleanup: failed: delete acme/orders by hand`; with `--force` and a pre-existing file, that file is kept and nothing else remains. Prove it is red
- [ ] T029 [US3] Implement `Delete` in `internal/integration/webservice/github.go`: `DELETE /repos/{o}/{n}`, returning `errs.WithDetails(cause, remoteCleanup detail)` for both outcomes
- [ ] T030 [US3] Complete the rollback in `internal/application/service/generate_project.go` (design decision R8): create or push failure → `Restore`; push failure → `Delete(remote, err)` and return what it gives back
- [ ] T031 [US3] `make sort-imports && make bdd TAG="@github_errors || @github_rollback"` green, then `make bdd-fast` green

---

## Phase 6: User Story 4 — dry run with read-only preflight (P2)

**Goal**: `--dry-run` reports the plan with only `GET`s and writes nothing.
**Independent test**: `make bdd TAG=@github_dry_run`.

- [ ] T032 [US4] Write `test/integration/features/remote/github_dry_run.feature` (`@remote @github_dry_run`): planned `git`/`github` objects (no commit, `pushed: false`, url `https://github.com/acme/orders`); the API received 0 `POST` requests; the target does not exist; no token → exit 2; existing repo → exit 3; `--dry-run --git` without the API → exit 0 and no `.git`; text `Would create private repository acme/orders`. Prove it is red
- [ ] T033 [US4] Make the dry-run branch in `internal/application/service/generate_project.go` return `PlannedResult` after the preflight, and the dry-run lines in `internal/infra/server/cli/presenter.go`
- [ ] T034 [US4] `make sort-imports && make bdd TAG=@github_dry_run` green

---

## Phase 7: Polish & cross-cutting

- [ ] T035 Update the root `README.md` usage section with the `--git`, `--github` and `--visibility` flags, the token env vars and exit code 5
- [ ] T036 Run `/refactor-diff` until clean; self-review every changed file against its block's skills (CLAUDE.md review checklist), including the step-definition files under ~200 lines
- [ ] T037 `make validate` green (coverage ≥ 65 %) and `make gate-full` green
- [ ] T038 Rebase onto a freshly fetched `origin/main` (INIT-011 and the MCP server may have landed; keep both sides on conflict), re-run `make validate`, push, open the PR, merge once `validate` and `gate-full` are green

---

## Dependencies & execution order

- Phase 1 → Phase 2 → US1 → US2 → US3. US3 depends on US2's webservice and push. US4 depends on US2's preflight.
- Inside each story: the red feature first, then the code by block, then the green run.

### Parallel opportunities

- T002 can run alongside T001. T004, T006 and T007 touch independent files. T009 can follow T008 alongside T010.
- T022 (DTOs) can run alongside T021 (properties).
- T027 and T028 (two feature files) can be written in parallel.

## Implementation strategy

MVP = Phases 1–3 (`--git`), which is shippable on its own. Then US2 (the headline), US3 (safety) and US4 (preview).
The PR ships all four together, as the issue asks.

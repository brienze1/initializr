---

description: "Task list for INIT-029 — tidy generated repositories instead of pre-computing lockfile corrections"
---

# Tasks: Tidy generated repositories instead of pre-computing lockfile corrections

**Input**: Design documents from `specs/INIT-029-tidy-generated-repos/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: MANDATORY (constitution IV, BDD-first). Feature files are written first and proven red (`/create-tests`),
then code goes green block by block (Domain → Application → Integration·In → Integration·Out → Infrastructure →
Tests → Build), loading each block's skills per `CLAUDE.md`.

**Organization**: grouped by user story; US1 and US2 are both P1 and share the foundational tidy port.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1 (generated repo arrives tidy), US2 (offline fallback), US3 (fast lockfile refresh)

---

## Phase 1: Setup

- [x] T001 Rebase the `init-029` branch on a freshly fetched `origin/main` and run `make build` to start from a green
  tree (`git fetch origin main && git rebase origin/main`).

---

## Phase 2: Foundational (blocking prerequisites)

**Purpose**: red scenarios and the domain/application contract both stories build on.

- [x] T002 [P] Write `test/integration/features/generate/generate_tidy.feature` (`@all @generate_tidy`) with the
  scenarios listed in plan.md "BDD feature files": online JSON (`warnings` 0 items, `go mod tidy` leaves saved
  `go.mod`/`go.sum` unchanged), online text (stderr does not contain `Warning:`), offline JSON (`GOPROXY=off`,
  `GOMODCACHE={{root}}/modcache`; exit 0; `repo/go.mod` contains `github.com/gofiber/fiber`; `result.warnings` has 1
  item where `code` is `INIT-48502`; stdout contains `go mod tidy`), Go missing (`PATH` set to `{{root}}/nobin`; same
  assertions), offline + `--git` (`result.git.commit` exists, 1 warning), offline text (stdout contains `Created`,
  stderr contains `Warning: go mod tidy did not run`), offline dry run (`result.warnings` has 0 items, path `repo`
  does not exist), credential proxy (`GOPROXY=https://user:s3cret@127.0.0.1:1`, `GOMODCACHE={{root}}/modcache`;
  exit 0, 1 warning, stdout and stderr do not contain `s3cret`). Reuse existing steps only.
- [x] T003 [P] Add scenario `@mcp_generate_offline` to `test/integration/features/mcp/mcp_generate.feature`: with
  `GOPROXY=off` and `GOMODCACHE={{root}}/modcache`, MCP tool `new` → `result.isError` does not exist,
  `result.structuredContent.result.warnings` has 1 item where `code` is `INIT-48502`.
- [x] T004 Run `make bdd TAG=@generate_tidy` and `make bdd TAG=@mcp_generate_offline` and record that the new
  scenarios fail (no `warnings` field yet); commit the red features.
- [x] T005 [P] Create `internal/domain/entity/warning.go`: `Warning{Code, Message string}`, const
  `TidyWarningCode = "INIT-48502"`, and `TidyWarning(target, reason string) Warning` with the message from
  contracts/generate-warnings.md.
- [x] T006 Edit `internal/domain/entity/generation_result.go`: add `Warnings []Warning` and
  `WithWarnings(warnings []Warning) GenerationResult` (value receiver, like `WithPublication`).
- [x] T007 Create `internal/application/usecase/tidy_project.go`: `TidyProject` interface,
  `Tidy(ctx context.Context, target entity.TargetState) []entity.Warning`.
- [x] T008 Create `internal/integration/entrypoint/dto/warning.go`: `Warning{Code \`json:"code"\`,
  Message \`json:"message"\`}` and `NewWarnings([]entity.Warning) []Warning` returning `[]Warning{}` for nil/empty.
- [x] T009 Edit `internal/integration/entrypoint/dto/generate_response.go`: add
  `Warnings []Warning \`json:"warnings"\`` set from `NewWarnings(result.Warnings)` in `NewGenerateResponse`.

**Checkpoint**: domain, application and response contracts compile (`go build ./...`).

---

## Phase 3: User Story 1 — A generated repository arrives tidy (P1) 🎯 MVP

**Goal**: every written repository is tidied before the optional commit; corrections are gone.

**Independent test**: `make bdd TAG=@generate_tidy` online scenarios (the online text scenario only asserts stderr
has no `Warning:`, so it is green before T017) + `make bdd` gate (`go mod tidy` changes nothing,
clean `git status`).

- [x] T010 [US1] Edit `internal/application/service/generate_project.go`: add `tidyProject usecase.TidyProject`
  (struct field + constructor parameter after `writeProject`); inside `if validRequest.ShouldWrite()` call
  `warnings := g.tidyProject.Tidy(ctx, target)` after `writeProject.Write` and before `g.publish`; build the result
  with `.WithWarnings(warnings)` (declare `var warnings []entity.Warning` before the `if` so dry runs keep nil).
- [x] T011 [P] [US1] Create `internal/integration/adapter/module_persistence.go`:
  `type ModulePersistence interface { usecase.TidyProject }`.
- [x] T012 [US1] Create `internal/integration/persistence/module.go`: `modulePersistence` + `NewModulePersistence()
  adapter.ModulePersistence`; `Tidy` runs `exec.CommandContext(timeoutCtx, "go", "mod", "tidy")` with
  `tidyTimeout = 5 * time.Minute`, `Dir = target.Path`, inherited environment, stderr captured; read `go.mod`/`go.sum` before running
  and write them back on any failure;
  success → `nil`; deadline exceeded → reason `timed out after 5m0s`; other error → reason = trimmed last non-empty
  stderr line, falling back to `err.Error()` when stderr is empty; returns
  `[]entity.Warning{entity.TidyWarning(target.Path, reason)}`; `logger.Debug` Started/Finished with target and
  outcome.
- [x] T013 [P] [US1] Remove corrections from the renderer: delete `internal/integration/renderer/lock_correction.go`;
  in `internal/integration/renderer/project_renderer.go` delete `lockCorrection` and its call, call
  `mergeLockfiles(output.files["go.mod"], atoms)`, remove the `encoding/json` import; in
  `internal/integration/renderer/lockfile.go` drop the `correction` parameter, the `correction.apply(...)` call and the
  `lockCorrection.apply` method; in `internal/integration/renderer/render_context.go` delete `lockKey()`.
- [x] T014 [P] [US1] Delete `templates/go/modules/corrections.json`.
- [x] T015 [US1] Create `internal/infra/dependency/integration/module_persistence.go` (`GetModulePersistence()`
  singleton, same shape as `git_persistence.go`) and pass `integration.GetModulePersistence()` in
  `internal/infra/dependency/application/generate_project.go` after the `WriteProject` argument.
- [x] T016 [US1] Run `make sort-imports`, `make bdd TAG=@generate_tidy` (online scenarios green),
  `make bdd TAG=@golden_output` and `make bdd` (6-combination `@gate` green, tidy-stable, clean `git status`).

**Checkpoint**: online generation is tidy; corrections file no longer exists or is read.

---

## Phase 4: User Story 2 — Generation still works offline (P1)

**Goal**: tidy failures become an `INIT-48502` warning in JSON, MCP and text (stderr), exit 0. The JSON/MCP
`warnings` field (T008–T009) and the failure→warning path (T012) land earlier; this phase adds the text-mode stderr
line and proves every offline scenario.

**Independent test**: `make bdd TAG=@generate_tidy` offline / Go-missing / dry-run scenarios and
`make bdd TAG=@mcp_generate_offline`.

- [x] T017 [US2] Edit `internal/infra/server/cli/presenter.go`: in `success`, text mode, after `text(p.stdout)` call
  `warningsText(p.stderr, result)`; `warningsText` prints `Warning: <message>\n` for each warning of a
  `*dto.GenerateResponse` or `dto.GenerateResponse` result and nothing for other results.
- [x] T018 [US2] Run `make sort-imports`, `make bdd TAG=@generate_tidy` and `make bdd TAG=@mcp_generate` — all green.

**Checkpoint**: US1 + US2 complete; generation never fails because tidy could not run.

---

## Phase 5: User Story 3 — Refreshing the lockfiles takes minutes (P2)

**Goal**: `make templates-gomod` locks atoms only.

**Independent test**: `time make templates-gomod` finishes in minutes, prints `locked N atoms`, writes no
corrections file, and `git diff --stat templates/go/modules` touches only atom lockfiles.

- [x] T019 [US3] Edit `scripts/lockfiles/main.go`: delete `correction`, `correctedRequire`, `verifyCombinations`,
  `lockfile`, `readLockfile`, `diffLockfiles`, `combinations`, the second `go build`, the corrections marshal/write and
  its print; remove the `atom.integrations` field and its assignment in `withIntegrations`; remove the `sync` and
  `runtime` imports; print `locked %d atoms` at the end; keep atom generation, settle rounds and lockfile copy.
- [x] T020 [US3] Run `time make templates-gomod`; verify the wall time is under 10 minutes (SC-001), that it ends with
  `locked 104 atoms` (or the current atom count),
  that `templates/go/modules/corrections.json` is absent afterwards, and commit any lockfile changes it produces.
- [ ] T021 [US3] Run `make gate-full` — every `@gate_full` repository green and tidy-stable.

---

## Phase 6: Polish & cross-cutting

- [x] T022 [P] Edit `CLAUDE.md` "Working on templates" lockfile bullet: replace the "tidies every allowed combination
  … `modules/corrections.json`" clause with the generation-time tidy + `INIT-48502` offline fallback wording from
  plan.md.
- [x] T023 [P] Edit `README.md`: generation section — new modules are tidied online, offline generation succeeds with a
  `Warning:` / `INIT-48502` and the user runs `go mod tidy`; contributor section — `make templates-gomod` locks atoms
  only.
- [x] T024 Run `grep -rn "corrections" --exclude-dir=.git --exclude-dir=specs .` and verify it prints nothing.
- [ ] T025 Run `make validate` and `make bdd` (full suite incl. pre-existing scenarios) — green.

---

## Dependencies & execution order

- Phase 1 → Phase 2 (T002–T004 red tests, then T005 → T006 → T007 → T008 → T009) → Phase 3 → Phase 4 → Phase 5 → Phase 6.
- US1 (T010–T016) needs T005–T009. US2 (T017–T018) needs US1's T010/T012/T015 (the tidy produces the warnings it
  presents). US3 (T019–T021) needs T013/T014 (renderer no longer reads corrections) and is otherwise independent.
- Within a phase, follow block order: Domain → Application → Integration·In → Integration·Out → Infrastructure.

## Parallel opportunities

- T002 ∥ T003 (different feature files); T005 ∥ T002/T003.
- T011 ∥ T013 ∥ T014 (different files); T008 ∥ T007.
- T022 ∥ T023.

## Implementation strategy

1. MVP = Phases 1–3 (US1): repos tidied, corrections removed, gates green.
2. Add US2 (warnings surface) — required before merge (constitution I: generation must work offline).
3. Add US3 (script) and polish; `make gate-full` and `make validate` before the PR.

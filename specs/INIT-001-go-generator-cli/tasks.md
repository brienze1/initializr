---
description: "Tasks for INIT-001 Go project generator CLI with selectable blocks"
---

# Tasks: Go project generator CLI with selectable blocks

**Input**: Design documents from `specs/INIT-001-go-generator-cli/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/cli.md, contracts/generated-repo.md

**Tests**: MANDATORY (constitution IV, BDD-first). Every user story starts with Godog feature files in
`test/integration/features/` that must be proven red before implementation. Unit tests only for domain and `pkg/`.

**Organization**: Tasks are grouped by user story; inside a story they follow the block order from `CLAUDE.md`
(Tests red → Domain → Application → Integration·In → Integration·Out → Infrastructure → Packages → Templates).
Load each block's skills when entering it.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: US1–US4 from spec.md

---

## Phase 1: Setup

- [x] T001 Extend `go.mod` (created with godog by /create-tests) (`module github.com/brienze1/initializr`, `go 1.25`) with requires `github.com/spf13/cobra`, `golang.org/x/mod`, `github.com/cucumber/godog`, `github.com/google/uuid`
- [x] T002 Extend the `Makefile` (bdd, bdd-fast, gate-full exist from /create-tests) per `.claude/skills/makefile.md` with targets `setup`, `sort-imports`, `fix-struct-alignment`, `vet`, `check-dead-code`, `dependency-check`, `tests` (unit tests + BDD with `INITIALIZR_COVER_PKGS=./internal/...,./pkg/...` and `GOCOVERDIR`, merged with `go tool covdata` so subprocess runs count toward coverage), `validate-coverage`, `validate` (steps 1–7 of makefile.md, then `bdd` excluding `@gate_full` — so `@gate` and `@maintenance` are part of it), `bdd` (all scenarios), `bdd-fast` (`~@gate && ~@gate_full`), `gate-full` (`@gate_full`, all 16 combinations), `unit` (`go test ./test/unit/...`), `build` (`CGO_ENABLED=0`, ldflags version/commit/date), `sync-skills`, `templates-gomod`
- [x] T003 [P] Extend `.gitignore` with `/initializr`, `dist/`, `coverage*.out`, `test/integration/**/tmp/`
- [x] T004 [P] Create directory skeleton with `.gitkeep` where empty: `cmd/initializr/`, `internal/{domain,application,integration,infra}/`, `pkg/`, `templates/shared/`, `templates/go/{base,blocks,claude}/`, `test/integration/{features,steps,mock}/`, `test/unit/`

---

## Phase 2: Foundational (blocks all stories)

**Purpose**: CLI plumbing, error model, catalog and the BDD harness every story's scenarios run on.

### Tests block (harness)

- [x] T005 Create godog suite runner `test/integration/steps/step_definitions_test.go` (TestFeatures, `-scenarios` tag flag, builds `./cmd/initializr` once — with `-cover -coverpkg=$INITIALIZR_COVER_PKGS` when set — Before hook resetting mock state per `testing-setup.md`)
- [x] T006 [P] Create `test/integration/mock/filesystem.go`: per-scenario temp root, helpers to pre-populate files and make directories read-only (write failures are produced by the real filesystem, so production code has no fault-injection hook)
- [x] T007 [P] Create generic command steps in `test/integration/steps/when_command_steps_test.go`: `I run initializr with args "..."` runs the built binary as a subprocess in the scenario root (real stdout, stderr, exit code); `I run "<command>" in "<dir>"`; `{{root}}` / `{{repo}}` expansion
- [x] T008 [P] Create generic output steps in `test/integration/steps/then_output_steps_test.go` and `then_json_steps_test.go`: exit code; stdout/stderr contains/matches/empty; JSON field equals/exists; JSON array length/contains/items-where
- [x] T009 [P] Create generic file steps in `test/integration/steps/then_files_steps_test.go`: file/dir exists, is absent, contains text, does not contain text, count of files under path, no path under target matches a glob

### Domain block

- [x] T010 [P] Create enums `internal/domain/enums/block_kind.go` + `blockkind/value.go`, `block_status.go` + `blockstatus/value.go`, `error_class.go` + `errorclass/value.go` per `enums.md`
- [x] T011 [P] Create entities `internal/domain/entity/block_option.go`, `block.go`, `language.go`, `catalog.go`, `field_error.go` per data-model.md A

### Packages block

- [x] T012 [P] Create `pkg/errs/` per `pkg-errs.md` (BaseError with code + class + field + details) and `test/unit/pkg/errs_test.go`
- [x] T013 [P] Create `pkg/logger/` per `pkg-logger.md`, writing only to stderr and only when `INITIALIZR_DEBUG=1`

### Application block

- [x] T014 Create `internal/application/adapter/catalog_reader.go` and use case `internal/application/usecase/list_catalog.go`

### Integration·Out block

- [x] T015 Create `templates/go/catalog.json` with the 10 blocks of contracts/cli.md (id, kind, status, description, skills list per design decision R3)
- [x] T016 Create `assets.go` (package `initializr`, `//go:embed all:templates`, exported `Templates embed.FS`)
- [x] T017 Create `internal/integration/template/embedded_catalog_reader.go` reading every `templates/<lang>/catalog.json` from the injected `fs.FS`

### Integration·In block

- [x] T018 [P] Create DTOs `internal/integration/entrypoint/dto/{catalog_response_dto,block_dto,version_response_dto,error_response_dto,field_error_dto}.go` per contracts/cli.md
- [x] T019 Create `internal/integration/entrypoint/controller/error_handler.go` mapping error class → contract error envelope and `internal/integration/entrypoint/controller/catalog_controller.go`, `version_controller.go`

### Infrastructure block

- [x] T020 Create `internal/infra/properties/properties.go` (version/commit/date from ldflags, default `dev`)
- [x] T021 Create `internal/infra/server/cli/presenter.go` (text vs JSON rendering, success → stdout, error → stderr) and `exit_code.go` (class → 0/1/2/3/4)
- [x] T022 Create `internal/infra/server/cli/root_command.go` (`-o/--output`, `SilenceUsage`, `SilenceErrors`, unknown flag/command → `invalid_input`), `catalog_command.go`, `version_command.go`
- [x] T023 Create DI factories under `internal/infra/dependency/` per `dependency-injection.md` (setter only for the template `fs.FS`; no test hooks) and `internal/infra/application.go`; `cmd/initializr/main.go` calls `application.Run(os.Args, os.Stdout, os.Stderr)` and exits with its code

**Checkpoint**: `initializr version -o json` and `initializr catalog -o json` run; harness runs.

---

## Phase 3: User Story 1 — Generate a Go REST service with chosen integrations (P1) 🎯 MVP

**Goal**: `initializr new go …` writes a repo that is green on arrival for every block combination.

**Independent Test**: `make bdd TAG=@gate` — each matrix example generates a repo and its `make validate`, `make bdd`,
`make unit` pass and `go mod tidy` is a no-op.

### Tests (write first, prove red) ⚠️

- [x] T024 [P] [US1] Write `test/integration/features/generate/generate_success.feature` (`@generate_success`): generate with `api` only and with all integrations into an empty dir; exit 0; JSON `result.targetDir`, `integrations` sorted, `created` lists `go.mod`, `CLAUDE.md`, `cmd/server/main.go`; missing parent dirs are created; `--dir` defaults to `./<name>`; omitting `--entrypoint` yields `entrypoint: "api"`; generation succeeds with `GOPROXY=off` and proxies unset (offline, FR-031)
- [x] T025 [P] [US1] Write `test/integration/features/generate/generate_selection.feature` (`@selection`): Scenario Outline over `api`, each integration alone, all → assert presence of the block's paths from contracts/generated-repo.md and absence of every other block's paths (code, mock, feature, skill, compose service, env var, go.mod require); no `docker-compose.yml` when none of postgres/redis/sqs; `.github/workflows` never present; no file under target contains `BEGIN PRIVATE KEY` or a token-looking literal
- [x] T026 [P] [US1] Write `test/integration/features/gate/generated_repo_gate.feature` (`@gate`): Scenario Outline with two Examples tables — `@gate` (the 6 combinations of design decision R9) and `@gate_full` (the remaining 10 of the 16) → generate, then in the target run `make setup`, `make validate`, `make bdd`, `make unit`, and assert `go.mod`/`go.sum` unchanged by `go mod tidy`
- [x] T027 [US1] Add generic step `I run "<command>" in "<dir>"` with exit-code + output capture and `the file "<path>" is unchanged after running "<command>" in "<dir>"` in `test/integration/steps/gate_steps_test.go`
- [x] T028 [US1] Run `make bdd TAG=@generate_success`, `@selection`, `@gate`; confirm all red (undefined generate command), record output in the PR description

### Domain block

- [x] T029 [P] [US1] Create `internal/domain/entity/project_name.go` (regex rule, `IssuePrefix()` per R11) and `module_path.go` (`RepoSlug()` per R11) + `test/unit/domain/project_name_test.go`
- [x] T030 [P] [US1] Create `internal/domain/entity/generation_request.go` (`Normalize`, `Validate(catalog)` returning all field errors) + `test/unit/domain/generation_request_test.go`
- [x] T031 [P] [US1] Create `internal/domain/entity/generated_file.go`, `generation_plan.go`, `generation_result.go`

### Application block

- [x] T032 [US1] Create adapters `internal/application/adapter/{template_renderer,target_inspector,file_writer,module_path_checker}.go`
- [x] T033 [US1] Create use cases `internal/application/usecase/{check_module_path,build_generation_plan,write_generation_plan}.go`
- [x] T034 [US1] Create `internal/application/service/generation_service.go`: normalize → validate (+ module check) → build plan → inspect target → write → result

### Integration·Out block

- [x] T035 [US1] Create `internal/integration/template/template_renderer.go`: walk `templates/go/base` + selected `templates/go/blocks/<id>`, render `.tmpl` with `[[ ]]` delimiters and the render context (name, module, prefix, slug, entrypoint, integrations, `Has "<block>"` func), copy shared tree, apply the combination lockfile from `templates/go/modules/<key>/` last (it overrides the base `go.mod`, R8), map skills from `templates/go/claude/skills/core` + `blocks/<id>` (folders are empty until T070 — an empty folder yields no files, not an error); duplicate relative path between base and an overlay → internal error
- [x] T036 [P] [US1] Create `internal/integration/filesystem/target_inspector.go` (exists / is file / is empty / writable) and `file_writer.go` (creates parents, records created files and dirs; modes `0644` files, `0755` dirs and `.specify/scripts/bash/*.sh`)
- [x] T037 [P] [US1] Create `internal/integration/module/module_path_checker.go` using `golang.org/x/mod/module.CheckPath`

### Integration·In block

- [x] T038 [P] [US1] Create `internal/integration/entrypoint/dto/generate_request_dto.go` (validator tags, `ToEntity`) and `generate_response_dto.go`
- [x] T039 [US1] Create `internal/integration/entrypoint/controller/generate_controller.go`

### Infrastructure block

- [x] T040 [US1] Create `internal/infra/server/cli/new_command.go` (`new <language>`, flags of contracts/cli.md, `--with` comma-separated and repeatable) and wire its factories in `internal/infra/dependency/`

### Templates block — Go core (paths inside templates follow the block of their inner path)

- [x] T041 [US1] Create `templates/go/base/` domain: `internal/domain/entity/item.go` (+ validation rules), unit test `test/unit/domain/item_test.go`
- [x] T042 [US1] Create `templates/go/base/` application: item use cases (create/get/list/update/delete), list-JWK use case, `internal/application/service/item_service.go.tmpl` calling only selected adapters in the order of design decision R10, adapter interfaces (store, jwk; cache/publisher/enricher interfaces live in their overlays)
- [x] T043 [US1] Create `templates/go/base/` integration·in: health + item controllers, error handler, item DTOs per contracts/generated-repo.md
- [x] T044 [US1] Create `templates/go/base/` integration·out: in-memory item store `internal/integration/persistence/memory/item_memory_store.go.tmpl` wrapped in a template condition on `postgres` being unselected, so it renders empty (and is dropped) when `postgres` is selected, JWK webservice under `internal/integration/webservice/jwk/`
- [x] T045 [US1] Create `templates/go/base/` infrastructure: Fiber router + authorization validator per `rest-router.md` implementing FR-012a exactly (RS256/ES256 only, 30 s skew, optional `JWT_ISSUER`/`JWT_AUDIENCE`, space-delimited `scope`, `items:read`/`items:write`, key cache 10 min with one refetch on unknown `kid`, 503 when no key set loads, Authorization header never logged, public liveness-only `/health`), `properties.go.tmpl`, DI factories `.tmpl`, `application.go`, `cmd/server/main.go`
- [x] T046 [US1] Create `templates/go/base/` packages: `pkg/errs`, `pkg/logger`, `pkg/timeutils`, `pkg/utils`, `pkg/http` + `test/unit/pkg/utils_test.go`
- [x] T047 [US1] Create `templates/go/base/` tests: godog runner, generic step catalog (HTTP request/response, JSON path, mock assertions), JWKS + API mock (`httptest`, RSA key generated per run, token-minting step with scopes), `features/health/health.feature`, `features/items/items_crud.feature.tmpl` (all CRUD + 404 + 400), `features/items/items_auth.feature` (401 missing / malformed / expired / not-yet-valid / `alg: none` / HS256-signed / wrong issuer or audience when configured; 403 wrong scope; unknown `kid` triggers one key refetch; key-set endpoint down → 503; health public); `items_crud.feature.tmpl` list is newest first
- [x] T048 [US1] Create `templates/go/base/` build files: `go.mod.tmpl` (direct requires per block, `toolchain go1.27.4`), `Makefile.tmpl` (makefile.md pipeline + `setup`, `bdd`, `unit`, `run`, `compose-up/down` when any of postgres/redis/sqs, `migrate-up/down` when postgres), `.gitignore`, `.env.example.tmpl`, `docker-compose.yml.tmpl` rendering only when postgres/redis/sqs is selected (renderer drops a `.tmpl` whose output is empty)
- [x] T049 [US1] Create overlay `templates/go/blocks/postgres/`: GORM item persistence + model, migrations runner (golang-migrate `iofs`) invoked from the generated `internal/infra/application.go` startup through the DI factory `.tmpl`, `migrations/000001_create_items.{up,down}.sql`, pure-Go SQLite mock `test/integration/mock/db.go`, `features/items/items_persistence.feature`
- [x] T050 [US1] Create overlay `templates/go/blocks/redis/`: cache inside item persistence per `persistence.md` Rule 8 (cache-aside, TTL 5m, invalidate on update/delete; conditionals in the persistence `.tmpl`s), `pkg/redis`, miniredis mock, `features/items/items_cache.feature` (hit, miss-then-fill, invalidate on update/delete, Redis down → request still served from the store)
- [x] T051 [US1] Create overlay `templates/go/blocks/sqs/`: publisher adapter + implementation, event type enum, `pkg/aws` (SQS only), SQS mock per `mock-sqs.md`, `features/items/items_events.feature` (created/updated/deleted payloads; publish failure → 500 with error code and the change still stored)
- [x] T052 [US1] Create overlay `templates/go/blocks/http-client/`: enricher adapter + webservice (`POST /v1/validate-item`, timeout, 502 mapping), `features/items/items_enrichment.feature` (success, non-2xx, timeout → nothing stored, no event)
- [x] T053 [US1] Run `make templates-gomod` to produce the 16 lockfiles; run `make bdd TAG=@generate_success`, `@selection`, `@gate` → green

**Checkpoint**: MVP — every gate example green.

---

## Phase 4: User Story 2 — Drive the tool non-interactively as an AI agent (P1)

**Goal**: catalog, dry run, structured errors, force and rollback behave per contracts/cli.md.

**Independent Test**: `make bdd TAG=@agent`.

### Tests (write first, prove red) ⚠️

- [x] T054 [P] [US2] Write `test/integration/features/catalog/catalog.feature` (`@agent @catalog`): text table lists `go` blocks; JSON has 10 blocks with id/kind/status/description/options; 5 available, 5 planned
- [x] T055 [P] [US2] Write `test/integration/features/generate/generate_dry_run.feature` (`@agent @dry_run`): text mode prints `Would create <N> files in <dir>` and no ANSI escapes; JSON `dryRun: true`, `created` equals the real run's list, target absent afterwards; with `--force` on a non-empty dir lists `overwritten` and changes nothing
- [x] T056 [P] [US2] Write `test/integration/features/generate/generate_errors.feature` (`@agent @errors`): Scenario Outline → planned block, unknown block, entrypoint given as integration, bad name, bad module, missing `--name` and `--module` together (both in `details`), unknown flag, non-empty target (exit 3), target containing only `.DS_Store` (exit 3), target is a file (exit 4); every case: exit code, `error.class`, `error.field`, nothing written; text mode prints `error [<code>]` on stderr; duplicate/uppercase `--with` values succeed and collapse
- [x] T057 [P] [US2] Write `test/integration/features/generate/generate_force.feature` (`@agent @force`): non-empty target with an unrelated file + a file at a generated path → exit 0, `overwritten` lists only the generated path, unrelated file untouched
- [x] T058 [P] [US2] Write `test/integration/features/generate/generate_rollback.feature` (`@agent @rollback`): a read-only `test/` directory inside a forced target makes a write fail → exit 4, every created file and dir removed, pre-existing files intact
- [x] T059 [P] [US2] Write `test/integration/features/generate/version.feature` (`@agent @version`): `version -o json` → `result.version` is `dev` in tests
- [x] T060 [US2] Run `make bdd TAG=@agent`; confirm the new scenarios are red for the behaviour not yet built (dry run, force, rollback, error details)

### Implementation (block order)

- [x] T061 [US2] Domain: `GenerationRequest.Validate` collects every field error into `details`; dry-run/force flags on the request (`internal/domain/entity/generation_request.go`)
- [x] T062 [US2] Application: dry-run branch (plan + inspect, no write, overwritten computed) and force semantics in `internal/application/service/generation_service.go`
- [x] T063 [US2] Integration·Out: rollback in `internal/integration/filesystem/file_writer.go` (remove created files, then created dirs deepest first; overwritten files listed in error details)
- [x] T064 [US2] Integration·In: `details` in `error_response_dto.go`; error codes table in `internal/integration/entrypoint/controller/error_handler.go` per `error-handler.md`
- [x] T065 [US2] Infrastructure: text-mode error line, text success lines + `Next steps:` block, JSON envelopes, no ANSI/colour, in `internal/infra/server/cli/presenter.go`; text catalog table
- [x] T066 [US2] Run `make bdd TAG=@agent` → green

---

## Phase 5: User Story 3 — AI session guided correctly in the generated repo (P2)

**Goal**: generated `.claude/`, `.specify/`, `CLAUDE.md`, `README.md` per contracts/generated-repo.md "AI workspace".

**Independent Test**: `make bdd TAG=@workspace`.

### Tests (write first, prove red) ⚠️

- [x] T067 [US3] Write `test/integration/features/workspace/workspace_contents.feature` (`@workspace`): Scenario Outline over the matrix → core skills present; exactly the selected blocks' skills present; `speckit-*` skills, `.specify/templates`, `.specify/scripts/bash`, empty `specs/` present; 5 commands present; `CLAUDE.md` contains name, module, entrypoint, each selected integration and no unselected one; every `.claude/skills/*.md` / command referenced in `CLAUDE.md` exists (SC-005); `implement-task.md` contains "open the pull request" and no `gh pr merge`; commands use prefix `ORDERS` and `--repo acme/orders` for module `github.com/acme/orders`, and no `--repo` for module `example.com/orders`; `README.md` has sections Overview, Blocks, Configuration, Run, Test, Validate, Working with AI
- [x] T068 [US3] Add generic step `every reference matching "<regex>" in "<file>" exists under "<dir>"` in `test/integration/steps/then_files_steps_test.go`
- [x] T069 [US3] Run `make bdd TAG=@workspace` → red

### Templates block

- [x] T070 [US3] Move the shipped Go skills into `templates/go/claude/skills/core/` and `templates/go/claude/skills/blocks/<block>/` per design decision R3 (copy from `.claude/skills/`; `api` gets controllers, error-handler, rest-router, dtos, webservices, mock-api, pkg-http; `http-client` gets none)
- [x] T071 [P] [US3] Write new skill `templates/go/claude/skills/core/unit-testing.md` (scope: domain logic + `pkg/` helpers only; location `test/unit/<area>/`; table-driven `testing` style; no mocks of internal layers; relation to BDD) and amend `bdd-testing.md`'s "never create unit tests" rule to point to it (FR-032)
- [x] T072 [P] [US3] Create `templates/shared/.specify/` (scripts, templates, `init-options.json`, `integration.json`, `memory/constitution.md` filled for generated repos: architecture law, BDD-first, unit-test scope, no secrets) and `templates/shared/claude/skills/{speckit-*,github-issues.md}` with prefix/slug placeholders as `.tmpl`
- [x] T073 [US3] Create `templates/go/claude/commands/<command>.md.tmpl` for each of the five task-flow commands named in spec FR-024 from this repo's commands with `[[.Prefix]]`, `[[.RepoFlag]]`; `implement-task` Phase 9 replaced by "open the pull request and stop" with gate `make validate` + `make bdd` green
- [x] T074 [US3] Create `templates/go/claude/CLAUDE.md.tmpl` (sections per contracts/generated-repo.md; block table rows guarded by `Has`) and `templates/go/base/README.md.tmpl`
- [x] T075 [US3] Run `make bdd TAG=@workspace` → green

---

## Phase 6: User Story 4 — Maintain generators and skills from one source (P3)

**Goal**: drift between `.claude/skills/` and `templates/` fails validation; overlay collisions fail tests.

**Independent Test**: `make bdd TAG=@maintenance`.

### Tests (write first, prove red) ⚠️

- [x] T076 [P] [US4] Write `test/integration/features/workspace/skill_drift.feature` (`@maintenance @skill_drift`): every file under `templates/go/claude/skills/**` and `templates/shared/claude/skills/**` (non-`.tmpl`) is byte-identical to `.claude/skills/<name>`; a scenario that copies the repo's skills to a temp dir, edits one, and runs the drift check against it → fails naming that file
- [x] T077 [P] [US4] Write `test/integration/features/generate/template_integrity.feature` (`@maintenance`): no relative path exists in both `templates/go/base` and any `templates/go/blocks/*`; every block in `catalog.json` with status `available` has an overlay folder and a skills folder
- [x] T078 [US4] Run `make bdd TAG=@maintenance` → red

### Implementation

- [x] T079 [US4] Drift comparison implemented as generic BDD steps (`I compare the files under … with the files of the same name|relative path under …`) in `test/integration/steps/then_compare_steps_test.go` — no production code needed
- [x] T080 [US4] Implement `make sync-skills` (copy shipped skills templates → `.claude/skills/`) and run it; (`@maintenance` already runs inside `make validate` via the full `bdd`, T002)
- [x] T081 [US4] Run `make bdd TAG=@maintenance` → green

---

## Phase 7: Polish & Cross-Cutting

- [x] T082 [P] Update `CLAUDE.md`: remove _(planned)_ markers, layout matches the real tree, add `make bdd-fast` / `@gate` notes and the `templates/` block rule
- [x] T083 [P] Update `README.md` with install (`go install …/cmd/initializr@latest`), `catalog`, `new go` examples, exit codes link to `specs/INIT-001-go-generator-cli/contracts/cli.md`
- [x] T084 Run `/refactor-diff` until CLEAN
- [x] T085 Run `make validate` (includes `@gate`, `@maintenance`) and `make gate-full` (all 16 combinations) → green; run quickstart.md sections 2–6 by hand and confirm the outputs shown there
- [x] T086 (measured 0.51 s, all four integrations) Verify SC-002: `time initializr new go … --with postgres,redis,sqs,http-client` < 2 s on the dev machine; record the timing in the PR description

---

## Dependencies & Execution Order

- Setup → Foundational → US1 (MVP) → US2 → US3 → US4 → Polish.
- US2 depends on US1's generate command (T040). US3 depends on US1's renderer (T035) and base templates; the renderer already maps skill folders, which T070 fills. US4
  depends on US3's skill move (T070).
- Inside each story: tests red → Domain → Application → Integration·In/Out → Infrastructure → Templates → green.

## Parallel Opportunities

- T003/T004; T006–T009; T010–T013; T018; T024–T026; T029–T031; T036–T038; T054–T059; T071–T072; T076–T077; T082–T083.

## Parallel Example: User Story 2

```bash
Task: "Write catalog.feature"         Task: "Write generate_dry_run.feature"
Task: "Write generate_errors.feature" Task: "Write generate_force.feature"
Task: "Write generate_rollback.feature"
```

## Implementation Strategy

1. Setup + Foundational → `catalog` and `version` work.
2. US1 → MVP: generate green repos (gate green). Stop and validate.
3. US2 → agent-grade errors, dry run, force, rollback.
4. US3 → AI workspace.
5. US4 → drift + integrity guards; Polish; `make validate` green.

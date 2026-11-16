# Implementation Plan: Go project generator CLI with selectable blocks

**Branch**: `init-001` | **Date**: 2026-11-16 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `specs/INIT-001-go-generator-cli/spec.md`

## Summary

Build `initializr`, a Go CLI that generates Go service repositories from embedded templates: a base tree plus
per-block overlays, with `text/template` (`[[ ]]` delimiters) only for files whose content depends on the selection
(research R1). Commands: `catalog`, `new go`, `version`, all agent-first (JSON, structured errors, exit codes, dry
run, no prompts). initializr itself follows the custom Clean Architecture with cobra as its "router". Generated repos
ship a Fiber + JWT REST API with a health check and an `item` CRUD that touches every selected integration
(Postgres with migrations, Redis cache, SQS events, outbound HTTP), a godog BDD suite with per-integration fakes, unit
tests for domain and `pkg/`, a Makefile pipeline, a compose file for selected deps, and an AI workspace (Go core +
selected blocks' skills, task-flow commands ending at an open PR, Spec Kit, rendered `CLAUDE.md`/`README.md`).
Correctness of every combination is enforced by a generate → build → test BDD gate.

## Technical Context

**Language/Version**: Go — `go 1.26.0` (raised by dependencies) with `toolchain go1.27.4` in initializr and in generated repos

**Primary Dependencies**: initializr — `spf13/cobra`, `golang.org/x/mod`, `cucumber/godog` (tests). Generated repos —
Fiber v2, go-playground/validator v10, lestrrat-go/jwx v2, GORM + postgres driver + SQLite (tests), golang-migrate
v4, go-redis v9 + miniredis, aws-sdk-go-v2 (SQS), godog, google/uuid (research R7)

**Storage**: initializr — none (writes files to the target directory). Generated — Postgres or in-memory store

**Testing**: godog BDD (`test/integration/`), `go test` unit tests (`test/unit/`, domain + `pkg/` only)

**Target Platform**: macOS, Linux, Windows (single static binary, `CGO_ENABLED=0`)

**Project Type**: CLI + code generator

**Performance Goals**: generation < 2 s (SC-002); `make bdd-fast` < 60 s

**Constraints**: offline generation, no container runtime, no prompts, nothing for unselected blocks, no secrets

**Scale/Scope**: 1 language, 1 available entrypoint, 4 integrations → 16 supported combinations; `make validate` gates 6, `make gate-full` all 16 (R9)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Agent-first CLI** — `contracts/cli.md`: no prompts, `-o json` everywhere, error envelope on stderr,
      exit codes 0–4, `--dry-run`; templates embedded (R2) so generation is offline; cobra commands are thin
      adapters onto controllers.
- [x] **II. Green on arrival** — `@gate` scenario outline over 6 combinations runs each generated repo's `make
      validate`, `make bdd`, `make unit` and a `go mod tidy` no-op check (R9); part of `make validate`.
- [x] **III. Architecture skills** — every initializr file is placed by layer below; template files mirror the
      generated layout of `architecture.md`; work is sequenced block by block (Domain → Application →
      Integration·In → Integration·Out → Infrastructure → Packages → Tests → Build → Templates).
- [x] **IV. BDD-first** — feature files listed per requirement (below); fakes only at the outermost boundary (temp
      filesystem root, stdout/stderr capture; in generated repos: DB, Redis, SQS, HTTP/JWKS); unit tests only
      domain + `pkg/` (new `unit-testing.md` skill, FR-032).
- [x] **V. Only what was selected** — overlays per block, `.tmpl` conditionals, per-combination lockfiles (R8), block skill
      sets (R3); `@selection` scenarios assert absence across the matrix; `@skill_drift` keeps this repo's Go skills
      identical to the shipped ones.
- [x] **VI. No secrets** — generated config holds names + local defaults; `.env.example` only; BDD JWT keys
      generated in memory per run; compose password is a documented local default (contracts/generated-repo.md).

Post-design re-check: all ✅, no Complexity Tracking entries.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-001-go-generator-cli/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── cli.md
│   └── generated-repo.md
├── checklists/
└── tasks.md
```

### Source Code (repository root) — grouped by block

```text
assets.go                                   ← package initializr; //go:embed all:templates  (Infrastructure)
cmd/initializr/main.go                      ← Infrastructure

internal/domain/                            ── Domain
├── entity/  language.go block.go block_option.go catalog.go project_name.go module_path.go
│            generation_request.go generated_file.go generation_plan.go generation_result.go field_error.go
└── enums/   block_kind.go + blockkind/  block_status.go + blockstatus/  error_class.go + errorclass/

internal/application/                       ── Application
├── usecase/ list_catalog.go  build_generation_plan.go  write_generation_plan.go  check_module_path.go
├── service/ generation_service.go          (normalize → validate → plan → inspect target → write | dry-run → result)
└── adapter/ catalog_reader.go  template_renderer.go  target_inspector.go  file_writer.go  module_path_checker.go

internal/integration/entrypoint/            ── Integration·In
├── controller/ catalog_controller.go  generate_controller.go  version_controller.go  error_handler.go
└── dto/  generate_request_dto.go  generate_response_dto.go  catalog_response_dto.go  block_dto.go
          version_response_dto.go  error_response_dto.go  field_error_dto.go

internal/integration/                       ── Integration·Out
├── template/   embedded_catalog_reader.go  template_renderer.go   (walks embed.FS: base + selected overlays,
│               renders .tmpl with [[ ]], assembles go.sum fragments, maps skill sets)
├── filesystem/ target_inspector.go  file_writer.go                (tracks created paths, rollback)
└── module/     module_path_checker.go                             (golang.org/x/mod)

internal/infra/                             ── Infrastructure
├── server/cli/ root_command.go  catalog_command.go  new_command.go  version_command.go  presenter.go  exit_code.go
├── properties/ properties.go               (build info via ldflags)
├── dependency/ … factories per dependency-injection.md
└── application.go

pkg/                                        ── Packages
├── errs/  (pkg-errs.md)    └── logger/ (pkg-logger.md, writes to stderr only in debug)

templates/                                  ── Templates (each file uses the block of its inner path)
├── shared/  .specify/…  claude/skills/speckit-*/  claude/skills/github-issues.md
└── go/
    ├── catalog.json                        (block metadata: id, kind, status, description, skills)
    ├── base/        (contracts/generated-repo.md minus [block] paths; .tmpl for service, DI, properties,
    │                 go.mod, Makefile, CLAUDE.md, README.md, steps registry, crud feature, .env.example)
    ├── blocks/{api,postgres,redis,sqs,http-client}/   (overlay files)
    ├── modules/<lock key>/                            (go.mod.tmpl + go.sum per combination, R8)
    └── claude/{skills/core, skills/blocks/<block>, commands/*.md.tmpl, CLAUDE.md.tmpl}

test/integration/                           ── Tests
├── features/
│   ├── catalog/catalog.feature                       FR-001, FR-002
│   ├── generate/generate_success.feature             FR-003, FR-008 (force), FR-010 (version), US2-3/5
│   ├── generate/generate_dry_run.feature             FR-004, edge: dry-run + force
│   ├── generate/generate_errors.feature              FR-005, FR-006, FR-007, edge cases (planned block,
│   │                                                  bad name/module, target is file, non-empty, missing fields)
│   ├── generate/generate_rollback.feature            FR-009 (fake write failure at the filesystem root)
│   ├── generate/generate_force.feature               FR-008
│   ├── generate/version.feature                      FR-010
│   ├── generate/template_integrity.feature           R1 (no base/overlay collisions), catalog ↔ overlays
│   ├── generate/generate_selection.feature           FR-013–FR-018b, FR-017 absence, SC-004
│   ├── workspace/workspace_contents.feature          FR-023–FR-027, SC-005
│   ├── workspace/skill_drift.feature  @skill_drift   FR-028, FR-029, SC-006
│   └── gate/generated_repo_gate.feature @gate        FR-011, FR-012, FR-012a, FR-019–FR-022, FR-030, SC-001
├── steps/   given_*_steps_test.go  when_cli_steps_test.go  then_output_steps_test.go  then_files_steps_test.go
│            then_exit_steps_test.go  gate_steps_test.go   (generic: run CLI with args, assert JSON path, assert
│            file exists/absent/contains, run command in dir)
└── mock/    filesystem_mock.go (temp roots + injectable write failure)

test/unit/                                  ── Tests (domain + pkg only)
├── domain/ project_name_test.go  generation_request_test.go  catalog_test.go
└── pkg/    errs_test.go

.claude/skills/unit-testing.md              ── new Go skill (FR-032), also in templates/go/claude/skills/core/
Makefile  .gitignore                        ── Build (setup, sort-imports, validate, bdd, bdd-fast, unit,
                                               sync-skills, templates-gomod, build)
```

**Structure Decision**: single Go module at the repo root (`github.com/brienze1/initializr`), layered per
`architecture.md`; templates embedded from the root package (R2). `CLAUDE.md` layout section is updated to drop its
_(planned)_ markers once these paths exist.

## Implementation order (block by block)

1. **Tests (red)** — feature files above + generic steps + filesystem mock; prove red.
2. **Domain** — entities, enums, validation, prefix/slug derivation (+ unit tests).
3. **Application** — adapters, use cases, generation service.
4. **Integration·Out** — embedded catalog reader, renderer, filesystem writer with rollback, module checker.
5. **Integration·In** — DTOs, controllers, error handler (error class → code).
6. **Infrastructure** — cobra commands, presenter, exit codes, DI, `assets.go`, `cmd/initializr`.
7. **Packages** — `pkg/errs`, `pkg/logger`.
8. **Templates** — shared + Go core skills (source of truth moved here, `make sync-skills`), `unit-testing.md`,
   base tree, then one overlay at a time (`api` → `postgres` → `redis` → `sqs` → `http-client`), each followed by
   its gate example going green; lockfiles via `make templates-gomod`.
9. **Build** — Makefile targets; `make validate` (includes gate + drift) green.
10. **Docs** — `CLAUDE.md` layout finalized, `README.md` usage section.

## Complexity Tracking

No constitution violations.

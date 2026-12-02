---
description: "Task list for INIT-007 initializr upgrade"
---

# Tasks: `initializr upgrade` for generated repos

**Input**: `specs/INIT-007-upgrade/` (spec.md, plan.md, research.md, data-model.md, contracts/)

**Tests**: MANDATORY (constitution IV, BDD-first). `/create-tests` writes the feature files of each story and proves
them red before any implementation task below starts.

**Organization**: Grouped by user story. Within a phase, work follows CLAUDE.md block order (Domain → Application →
Integration·In → Integration·Out → Infrastructure → Templates → Tests → Build). After each Go batch: `make
sort-imports` and the story's BDD tag.

## Phase 1: Setup (generic test steps)

- [x] T001 Add the generic steps `I replace "<a>" with "<b>" in the file "<f>"` (error when `<a>` is absent), `I copy the file "<a>" to "<b>"` and `I delete the path "<p>"` in test/integration/steps/given_fs_steps_test.go
- [x] T002 Add `I save the sha256 of the file "<f>" as "<name>"` in test/integration/steps/then_compare_steps_test.go, and `{{saved.<name>}}` expansion in `expand` in test/integration/steps/helpers_test.go

## Phase 2: Foundational (manifest written by `new`, managed CLAUDE.md block) — blocks every story

**Goal**: Every generated repo has `.initializr.json` and a marked CLAUDE.md (FR-001, FR-002, FR-013).

**Independent test**: `make bdd TAG=@manifest` and `make bdd TAG=@golden`.

- [x] T003 [P] Write test/integration/features/generate/generate_manifest.feature (`@all @manifest`): the manifest fields (`schemaVersion` "1", `initializrVersion` "dev", name, module, language, entrypoint, `integrations` [] / sorted ids with `--with`, `options` with defaults), `managed` holding `CLAUDE.md`, a `.claude/skills/` file, a `.claude/commands/` file and a `.specify/scripts/bash/` file but not `go.mod`, `README.md`, `.specify/memory/constitution.md` or `.initializr.json`; `.initializr.json` in `result.created` and in dry-run `created`; CLAUDE.md contains both markers. Run it and prove it red.
- [x] T004 Add `IsManaged`, `ManagedContent`, `Checksum`, `WithManagedContentOf` to internal/domain/entity/generated_file.go (data-model.md rules)
- [x] T005 Create internal/domain/entity/manifest.go (`Manifest`, `ManifestPath`, `NewManifest`, `GenerationRequest`, `ManagedPaths`, `RecordedChecksum`)
- [x] T006 [P] Add test/unit/domain/generated_file_test.go (managed-path table, block extraction incl. malformed markers, splice keeps outside text, checksum of block only)
- [x] T007 Create internal/application/usecase/encode_manifest.go and internal/application/usecase/read_version.go
- [x] T008 Change internal/application/service/generate_project.go: build the manifest after render, encode it, append it to the written files (constructor gains `usecase.ReadVersion`, `usecase.EncodeManifest`)
- [x] T009 Create internal/integration/persistence/model/manifest.go (JSON model, `ToEntity`, `NewManifest`, non-nil `integrations`/`options`/`managed`)
- [x] T010 Create internal/integration/persistence/manifest.go (`NewManifestPersistence`; `Encode`: 2-space indent and trailing newline, `INIT-21500` on marshal error) and internal/integration/adapter/manifest_persistence.go
- [x] T011 Create internal/integration/persistence/version.go (`NewVersionPersistence`, inline `properties.Properties().Build.Version`) and internal/integration/adapter/version_persistence.go
- [x] T012 Create internal/infra/dependency/integration/manifest_persistence.go and internal/infra/dependency/integration/version_persistence.go; pass them in internal/infra/dependency/application/generate_project.go
- [x] T013 Wrap templates/go/claude/root/CLAUDE.md.tmpl in `<!-- initializr:begin -->` / `<!-- initializr:end -->` and add the project-rules section after the end marker
- [x] T014 Regenerate test/integration/testdata/golden/default.sha256 and default.files from `new go --name orders --module github.com/acme/orders` (CLAUDE.md recipe); run `make bdd TAG=@golden` and `make bdd TAG=@manifest` green

## Phase 3: User Story 1 — Upgrade an outdated repository (P1) 🎯 MVP

**Goal**: `initializr upgrade` creates, updates and removes managed files and rewrites the manifest, without
touching anything else.

**Independent test**: `make bdd TAG=@upgrade`.

- [x] T015 [US1] Write test/integration/features/upgrade/upgrade_success.feature (`@all @upgrade_all @upgrade`): fresh repo → no changes and a byte-identical manifest; outdated skill (sha256 swap in the manifest) + `initializrVersion` "0.0.1" → `updated` holds the skill and `.initializr.json`, `fromVersion` "0.0.1", `toVersion` "dev", skill equals a fresh generation's; deleted skill → `created`; deleted `.specify/scripts/bash/common.sh` → `created` with mode 0755; retired file (copy of a skill under a new name, its manifest key renamed) → `removed` and gone; edited `internal/`, `go.mod`, `README.md` and `specs/` files unchanged; `--dir out` and, for a repo generated with `--dir .`, a plain `upgrade` (the binary runs in the scenario root, so no `--dir` means the current directory); a second run reports nothing; text output `Upgraded … from 0.0.1 to dev` and `is up to date`. Prove it red.
- [x] T016 [P] [US1] Create internal/domain/entity/upgrade_request.go, project_snapshot.go, skipped_file.go and upgrade_result.go
- [x] T017 [US1] Create internal/domain/entity/upgrade_plan.go (classification table of data-model.md, next manifest, `Writes`, `Removals`, `Target`, `ResultFor`, `Conflicts`, `HasConflicts`)
- [x] T018 [P] [US1] Add test/unit/domain/upgrade_plan_test.go covering every row of the classification table and the ignored tampered keys (`go.mod`, `../x`, `/abs`, `.claude/skills/../../x`)
- [x] T019 [US1] Create internal/application/usecase/read_manifest.go, read_project.go, remove_files.go and validate_upgrade.go
- [x] T020 [US1] Create internal/application/adapter/upgrade_project.go and internal/application/service/upgrade_project.go (orchestration of plan.md; writes and removes only when `ShouldWrite`)
- [x] T021 [US1] Create internal/integration/entrypoint/dto/upgrade_request.go, upgrade_response.go and skipped_file.go
- [x] T022 [US1] Create internal/integration/entrypoint/controller/upgrade.go and internal/integration/adapter/upgrade_controller.go
- [x] T023 [US1] Add `Read` to internal/integration/persistence/manifest.go (`INIT-21400` field `dir` when missing/not a directory, `INIT-22400` field `manifest` for invalid JSON or schema, `INIT-21507` for other I/O)
- [x] T024 [US1] Add `ReadFiles(ctx, dir, paths)` (`INIT-22507`, `INIT-24507`) and `Remove(ctx, target, paths)` (`INIT-23507`) to internal/integration/persistence/target.go; extend internal/integration/adapter/target_persistence.go with `usecase.ReadProject` and `usecase.RemoveFiles`
- [x] T025 [US1] Create internal/integration/validation/upgrade_validator.go (`INIT-21409`, one `modified` detail per path) and internal/integration/adapter/upgrade_validator.go
- [x] T026 [US1] Create internal/infra/dependency/integration/upgrade_validator.go, internal/infra/dependency/application/upgrade_project.go and internal/infra/dependency/entrypoint/upgrade_controller.go
- [x] T027 [US1] Create internal/infra/server/cli/upgrade_command.go (`--dir`, `--dry-run`, `--force`), register it in internal/infra/server/cli/root_command.go, and add `upgradeText` to internal/infra/server/cli/presenter.go
- [x] T028 [US1] Run `make sort-imports` and `make bdd TAG=@upgrade` green

## Phase 4: User Story 2 — Local edits are never silently lost (P1)

**Independent test**: `make bdd TAG=@upgrade_conflicts`.

- [x] T029 [US2] Write test/integration/features/upgrade/upgrade_conflicts.feature (`@all @upgrade_all @upgrade_conflicts`): an edited skill → exit 3, class `target_conflict`, field `modified`, a details item with the path, skill and manifest unchanged; `--force` → exit 0, skill in `updated` and restored; an edit equal to the new rendering (after a sha256 swap that makes the record stale) → exit 0 and nothing reported; a modified retired file → exit 3, and with `--force` removed; an unmanaged file at a managed path (deleted from the manifest via replace, content changed) → conflict; a manifest key renamed to `go.mod` (tampered) → `go.mod` untouched, not reported, and absent from the rewritten manifest; `--dry-run` on an edited skill → exit 3 as well (D5). Prove it red (written by `/create-tests` before any implementation, so `upgrade` does not exist yet).
- [x] T030 [US2] Make the scenarios green (adjust upgrade_plan.go / upgrade_validator.go where they fail) and run `make bdd TAG=@upgrade_conflicts`

## Phase 5: User Story 3 — CLAUDE.md keeps the project's own rules (P1)

**Independent test**: `make bdd TAG=@upgrade_claude_md`.

- [x] T031 [US3] Write test/integration/features/upgrade/upgrade_claude_md.feature (`@all @upgrade_all @upgrade_claude_md`): text appended after the end marker survives and is not reported; an edit inside the block → exit 3 on `CLAUDE.md`, and with `--force` the block is restored with the appended text kept; markers removed (replace both marker lines) → exit 0, `skipped` item `CLAUDE.md` with a reason containing `initializr:begin`, the file byte-identical, and the same with `--force`. Prove it red.
- [x] T032 [US3] Make the scenarios green (CLAUDE.md rows of upgrade_plan.go, skipped reason, kept checksum) and run `make bdd TAG=@upgrade_claude_md`

## Phase 6: User Story 4 — Preview an upgrade (P2)

**Independent test**: `make bdd TAG=@upgrade_dry_run`.

- [x] T033 [US4] Write test/integration/features/upgrade/upgrade_dry_run.feature (`@all @upgrade_all @upgrade_dry_run`): an outdated repo with `--dry-run -o json` → `dryRun` true; save `updated`/`created`/`removed`; the skill and manifest are unchanged; a real run reports the saved lists; text `Would upgrade` without ANSI. Prove it red.
- [x] T034 [US4] Make it green and run `make bdd TAG=@upgrade_dry_run`

## Phase 7: User Story 5 — Clear errors (P2)

**Independent test**: `make bdd TAG=@upgrade_errors`.

- [x] T035 [US5] Write test/integration/features/upgrade/upgrade_errors.feature (`@all @upgrade_all @upgrade_errors`): an empty dir, a missing dir and a file as `--dir` → exit 2, code `INIT-21400`, field `dir`; manifest `{` and manifest with schemaVersion "9" → exit 2, `INIT-22400`, field `manifest`; manifest entrypoint replaced by `nope` → exit 2, field `entrypoint`; manifest option `server` replaced by `tomcat` → exit 2, field `server`; JSON envelope `command` "upgrade" with stdout empty; text-mode `error [INIT-21400]`; a deleted skill whose directory `.claude/skills` is read-only → exit 4, code `INIT-03507`; a retired file in a read-only directory → exit 4, code `INIT-23507`. Prove it red.
- [x] T036 [US5] Make it green and run `make bdd TAG=@upgrade_errors`

## Phase 8: Polish & cross-cutting

- [x] T037 [P] Document `initializr upgrade` and `.initializr.json` in README.md (usage block, managed set, `--force`, the CLAUDE.md markers)
- [x] T038 MCP `upgrade` tool (PR #24, INIT-005, merged into `origin/main` before implementation started): add internal/infra/server/mcp/upgrade_tool.go wired to `entrypoint.GetUpgradeController()` (input schema from `dto.UpgradeRequest`, unknown arguments → `INIT-05400`), register it in server.go, add test/integration/features/mcp/mcp_upgrade.feature and the third tool in mcp_server.feature
- [ ] T039 Run `/refactor-diff` until clean, then `make validate` (coverage ≥ 65%) and `make gate-full`
- [ ] T040 Rebase onto a freshly fetched `origin/main` (modules → take main + `make templates-gomod`; golden → regenerate), rerun `make validate`, push, open the PR (golden regeneration called out), wait for `validate` and `gate-full`, `gh pr merge --merge`, comment on #17

## Dependencies & execution order

- Phase 1 → Phase 2 → Phase 3 (MVP). Phases 4–7 depend on Phase 3's command existing. All feature files are written
  and proven red first by `/create-tests`, before any implementation.
- Within phases: domain → application → integration·in → integration·out → infra (CLAUDE.md block order).
- T014 (golden) depends on T008–T013.

## Parallel opportunities

- T003, T006: different files from the domain code.
- T015, T029, T031, T033, T035: five independent feature files, written together by `/create-tests`.
- T016 and T018: separate files.

## Implementation strategy

MVP = Phases 1–3 (manifest + upgrade happy path). Then conflicts (US2), CLAUDE.md (US3), dry run (US4) and errors
(US5) harden it. The whole set ships in one PR, as the task flow requires.

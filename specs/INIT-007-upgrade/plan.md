# Implementation Plan: `initializr upgrade` for generated repos

**Branch**: `init-007` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-007-upgrade/spec.md`

## Summary

`new` writes a manifest (`.initializr.json`) recording the version, selection and checksums of the managed content.
The generated CLAUDE.md wraps its content in `initializr:begin/end` markers. A new `upgrade` command reads the
manifest, re-validates the selection and re-renders through the **existing** validator and renderer. A domain
`UpgradePlan` compares that rendering with the files on disk and the recorded checksums; it decides
created/updated/removed/skipped/conflicts and splices the CLAUDE.md block. Then `upgrade` writes through the existing
target persistence and removes retired files. Errors and exit codes reuse the `new` contract.

## Technical Context

**Language/Version**: Go 1.26 (module `github.com/brienze1/initializr`)

**Primary Dependencies**: cobra (CLI, infra only), stdlib `crypto/sha256`, `encoding/json`, `io/fs`; no new modules

**Storage**: Local filesystem (the generated repo) + embedded templates

**Testing**: Godog BDD (`test/integration/`, the real binary as a subprocess, temp-dir filesystem fake); domain
unit tests in `test/unit/domain/` for the pure rules (checksums, CLAUDE.md block, plan classification)

**Target Platform**: macOS/Linux CLI (Homebrew)

**Project Type**: CLI (agent-first)

**Performance Goals**: An upgrade re-renders one selection (≈150 files), well under a second; nothing to tune

**Constraints**: No network; never touch files outside the managed set (FR-005); deterministic manifest bytes
(sorted keys, 2-space indent, trailing newline), so the golden stays stable

**Scale/Scope**: One new command, one new manifest file, a ~10-line template change

## Constitution Check

- [x] **I. Agent-first CLI**: `upgrade` never prompts, uses the `-o json` envelope, structured errors with exit codes
  2/3/4/1 and `--dry-run`, and needs no network. The cobra command is a thin adapter onto `controller.NewUpgrade`.
- [x] **II. Green on arrival**: the template change (markers in CLAUDE.md) and the new manifest reach every
  combination. The existing `@gate`/`@gate_full` suites cover them unchanged. The manifest is JSON with no code
  impact.
- [x] **III. Architecture skills**: every new file has its layer and folder below, and the work is ordered block by
  block (Domain → Application → Integration·In → Integration·Out → Infrastructure → Templates → Tests → Build).
  Coded errors originate in integration (services.md Rule 7): manifest persistence, the upgrade validator, target
  persistence.
- [x] **IV. BDD-first**: the feature files are listed below and are written red first by `/create-tests`. Only the
  filesystem root is faked. Unit tests cover domain rules only.
- [x] **V. Only what was selected**: the manifest records only the selection. `upgrade` renders through the same
  `sourcesFor`, so no unselected block's skill appears. The skill-drift check is untouched.
- [x] **VI. No secrets**: the manifest holds name, module, block ids, options and checksums, nothing secret.

## Design

### Domain (`internal/domain/`)

- `entity/generated_file.go`: add `IsManaged() bool` (D2 rule: `.claude/skills/`, `.claude/commands/`, `.specify/`
  minus `.specify/memory/`, `CLAUDE.md`), `ManagedContent() ([]byte, bool)` (CLAUDE.md → the D3 block, false when
  markers are missing or malformed; other files → whole content), `Checksum() (string, bool)` (sha256 hex of managed
  content) and `WithManagedContentOf(rendered GeneratedFile) GeneratedFile` (CLAUDE.md: splice the rendered block into
  this file's content; others: the rendered content).
- `entity/manifest.go` (new): `Manifest{Version, Name, Module, Language, Entrypoint, Integrations, Options,
  Checksums map[string]string}` plus `NewManifest(version, request, files)`, `GenerationRequest() GenerationRequest`,
  `ManagedPaths(rendered) []string` (union of recorded and rendered managed paths, plus `ManifestPath`),
  `RecordedChecksum(path)`. Const `ManifestPath = ".initializr.json"`.
- `entity/upgrade_request.go` (new): `UpgradeRequest{TargetDir, DryRun, Force}` with `Normalize()` (empty dir → `.`)
  and `ShouldWrite()`.
- `entity/project_snapshot.go` (new): `ProjectSnapshot{Path, Files []GeneratedFile}` (the existing files among the
  requested paths) with `Find(path)` and `TargetState()`.
- `entity/upgrade_plan.go` (new): `NewUpgradePlan(request, recorded Manifest, generation GenerationRequest,
  rendered []GeneratedFile, snapshot ProjectSnapshot, version string) UpgradePlan`. It classifies every managed path
  (table in data-model.md) and exposes `Conflicts()`, `HasConflicts()` (conflicts without force),
  `Manifest() Manifest` (next manifest), `Writes(manifestFile) []GeneratedFile`, `Removals() []string`,
  `Target() TargetState` and `ResultFor(manifestFile) UpgradeResult`.
- `entity/skipped_file.go` (new): `SkippedFile{Path, Reason}`.
- `entity/upgrade_result.go` (new): `UpgradeResult{TargetDir, FromVersion, ToVersion, Language, Entrypoint,
  Integrations, Options, Created, Updated, Removed, Skipped, DryRun}` with `ChangeCount()`.
- `entity/generation_plan.go`: unchanged; the manifest file is appended to `files` before the plan is built.

### Application (`internal/application/`)

- `usecase/read_manifest.go`: `ReadManifest{ Read(ctx, dir string) (entity.Manifest, error) }`.
- `usecase/encode_manifest.go`: `EncodeManifest{ Encode(ctx, manifest entity.Manifest) (entity.GeneratedFile, error) }`.
- `usecase/read_version.go`: `ReadVersion{ Version(ctx) string }`.
- `usecase/read_project.go`: `ReadProject{ ReadFiles(ctx, dir string, paths []string) (entity.ProjectSnapshot, error) }`.
- `usecase/remove_files.go`: `RemoveFiles{ Remove(ctx, target entity.TargetState, paths []string) error }`.
- `usecase/validate_upgrade.go`: `ValidateUpgrade{ Validate(ctx, plan entity.UpgradePlan) error }`.
- `adapter/upgrade_project.go`: `UpgradeProjectService{ Upgrade(ctx, request entity.UpgradeRequest) (entity.UpgradeResult, error) }`.
- `service/upgrade_project.go`: orchestrates read manifest → validate generation (existing) → render (existing) →
  read project → read version → plan → validate upgrade → encode manifest → write (existing `WriteProject`) + remove
  (only when `ShouldWrite`) → `plan.ResultFor`.
- `service/generate_project.go`: after render, `entity.NewManifest(readVersion.Version(ctx), request, files)` →
  `encodeManifest.Encode` → append the manifest file to `files`. Two new constructor parameters.

### Integration·In (`internal/integration/entrypoint/`, `internal/integration/adapter/`)

- `dto/upgrade_request.go`: `UpgradeRequest{Dir, DryRun, Force}`, `NewUpgradeRequest`, `ToEntity()`.
- `dto/upgrade_response.go`: the response of contracts/cli-upgrade.md (`FileCount`-like `ChangeCount` hidden from
  JSON for the text presenter).
- `dto/skipped_file.go`: `SkippedFile{Path, Reason}`.
- `controller/upgrade.go`: same pattern as `generate.go` (validator, `ToEntity`, service, panic recovery, error
  handler).
- `adapter/upgrade_controller.go`: `UpgradeController{ Handle(ctx, dto.UpgradeRequest) (*dto.UpgradeResponse, error) }`.

### Integration·Out

- `persistence/model/manifest.go`: JSON model (`schemaVersion`, `initializrVersion`, `name`, `module`, `language`,
  `entrypoint`, `integrations`, `options`, `managed`) with `ToEntity()` and `NewManifest(entity)`.
- `persistence/manifest.go`: `NewManifestPersistence()` implements `ReadManifest` + `EncodeManifest`. Read errors:
  missing file / missing dir / not a dir → `BadRequestError` `INIT-21400` field `dir`; invalid JSON → `BadRequestError` `INIT-22400`,
  unsupported `schemaVersion` → `INIT-23400`, both field `manifest`; other I/O → `StorageError` `INIT-21507` field
  `dir`. Encode marshal failure → `InternalServerError` `INIT-21500`.
- `persistence/version.go`: `NewVersionPersistence()` implements `ReadVersion` from
  `properties.Properties().Build.Version` (inline, allowed by architecture.md for integration).
- `persistence/target.go`: add `ReadFiles(ctx, dir, paths)` (absent paths are skipped; unresolvable dir →
  `StorageError` `INIT-24507`; I/O error → `StorageError` `INIT-22507`) and `Remove(ctx, target, paths)` (error → `StorageError` `INIT-23507` with the path). `Write` is
  reused as is.
- `validation/upgrade_validator.go`: `NewUpgradeValidator()` implements `ValidateUpgrade`: `plan.HasConflicts()` →
  `ConflictError` `INIT-21409` "managed files were modified locally; use --force to overwrite them", details
  `{field: "modified", messages: plan.Conflicts()}`.
- `adapter/manifest_persistence.go`, `adapter/version_persistence.go`, `adapter/upgrade_validator.go`;
  `adapter/target_persistence.go` gains `usecase.ReadProject` and `usecase.RemoveFiles`.

### Infrastructure (`internal/infra/`)

- `server/cli/upgrade_command.go`: `upgrade` with `--dir`, `--dry-run` and `--force`, registered in
  `root_command.go`.
- `server/cli/presenter.go`: `upgradeText` (FR-012).
- `dependency/application/upgrade_project.go`, `dependency/entrypoint/upgrade_controller.go`,
  `dependency/integration/{manifest_persistence,version_persistence,upgrade_validator}.go`; `generate_project.go`
  getter passes the two new dependencies.

### Templates

- `templates/go/claude/root/CLAUDE.md.tmpl`: first line `<!-- initializr:begin -->`, last line
  `<!-- initializr:end -->`, followed by a short project-rules section outside the block ("Project rules — kept by
  `initializr upgrade`"). No imports change, so there is no lockfile regeneration. Skills are untouched, so there is
  no `sync-skills`.

### Packages / Build / Docs

- No `pkg/` change and no Makefile change.
- `README.md`: document `initializr upgrade` and the manifest.
- `test/integration/testdata/golden/default.{sha256,files}`: regenerated (D7) with the CLAUDE.md recipe.

### BDD feature files (written red by `/create-tests`)

Every upgrade feature is tagged `@all @upgrade_all` at feature level, plus its own tag.


- `test/integration/features/generate/generate_manifest.feature` (`@manifest`): manifest written with version,
  selection, resolved options and checksums for exactly the managed set (no `go.mod`, no
  `.specify/memory/constitution.md`, `CLAUDE.md` present); listed in `created` and in dry-run `created`; CLAUDE.md
  markers.
- `test/integration/features/upgrade/upgrade_success.feature` (`@upgrade`): up-to-date no-op (manifest
  byte-identical); outdated file updated + version bump; missing file created; retired file removed; `--dir` vs
  current directory; application code / go.mod / README / specs unchanged; second run is a no-op; text output.
- `test/integration/features/upgrade/upgrade_conflicts.feature` (`@upgrade_conflicts`): modified file → exit 3 +
  details + nothing changed; `--force` overwrites; edit equal to the new rendering is not a conflict; modified
  retired file conflict / forced removal; unmanaged file at a managed path.
- `test/integration/features/upgrade/upgrade_claude_md.feature` (`@upgrade_claude_md`): project text outside the
  block kept; edit inside the block → conflict, `--force` replaces only the block; markers removed → skipped with
  reason, untouched with and without `--force`.
- `test/integration/features/upgrade/upgrade_dry_run.feature` (`@upgrade_dry_run`): same lists as the real run,
  nothing written; text `Would upgrade`.
- `test/integration/features/upgrade/upgrade_errors.feature` (`@upgrade_errors`): no manifest / missing dir / file
  dir → exit 2 field `dir`; invalid JSON / unsupported schema → exit 2 field `manifest`; unknown block or option
  value in the manifest → exit 2 with the `new` field; JSON error envelope `command: "upgrade"`.
- `test/integration/features/generate/golden_output.feature`: unchanged; its data is regenerated.

New **generic** steps (in `given_fs_steps_test.go`, `then_compare_steps_test.go`):
`I replace "<a>" with "<b>" in the file "<f>"` (fails when `<a>` is absent), `I copy the file "<a>" to "<b>"`,
`I delete the path "<p>"`, `I save the sha256 of the file "<f>" as "<name>"`, and `{{saved.<name>}}` expansion in
`expand`.

Not BDD-covered, on purpose: `INIT-21507` and `INIT-22507` (an existing but unreadable manifest or managed file).
The generic catalog fakes permissions per directory only, and `new`'s equivalent read errors (`INIT-05507`,
`INIT-06507`) are likewise covered by review. Both are plain `StorageError` returns at their origin.

Domain unit tests: `test/unit/domain/generated_file_test.go` (managed rule, block extraction/splice, checksum) and
`test/unit/domain/upgrade_plan_test.go` (classification table).

## Project Structure

### Documentation (this feature)

```text
specs/INIT-007-upgrade/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── cli-upgrade.md
│   └── manifest.md
├── checklists/
└── tasks.md
```

### Source Code (repository root)

```text
internal/domain/entity/        generated_file.go* manifest.go upgrade_request.go project_snapshot.go
                               upgrade_plan.go skipped_file.go upgrade_result.go
internal/application/usecase/  read_manifest.go encode_manifest.go read_version.go read_project.go
                               remove_files.go validate_upgrade.go
internal/application/adapter/  upgrade_project.go
internal/application/service/  upgrade_project.go generate_project.go*
internal/integration/adapter/  upgrade_controller.go manifest_persistence.go version_persistence.go
                               upgrade_validator.go target_persistence.go*
internal/integration/entrypoint/controller/ upgrade.go
internal/integration/entrypoint/dto/        upgrade_request.go upgrade_response.go skipped_file.go
internal/integration/persistence/           manifest.go version.go target.go*  model/manifest.go
internal/integration/validation/            upgrade_validator.go
internal/infra/server/cli/                  upgrade_command.go root_command.go* presenter.go*
internal/infra/dependency/...               upgrade_project.go upgrade_controller.go manifest_persistence.go
                                            version_persistence.go upgrade_validator.go generate_project.go*
templates/go/claude/root/CLAUDE.md.tmpl*
test/integration/features/{generate,upgrade}/  test/integration/steps/*  test/unit/domain/*
test/integration/testdata/golden/*  README.md*
(* = modified)
```

**Structure Decision**: The existing single-module layout. Every file goes in the layer folder `architecture.md`
assigns it.

## Parallel-work notes

INIT-011 (database blocks), the MCP server (#15) and the remote-repo work touch `generation_request.go`, the CLI,
`templates/go/**` and the golden. This plan does not modify `generation_request.go` (the manifest builds a request
via its exported fields), adds new files rather than editing shared ones where possible, and rebases onto
`origin/main` before the PR. On conflict: `templates/go/modules/**` → take main and rerun `make templates-gomod`;
golden → regenerate. #15 (PR #24) merged before implementation started, so an `upgrade` MCP tool wired to
`GetUpgradeController()` is added (`internal/infra/server/mcp/upgrade_tool.go`, `features/mcp/mcp_upgrade.feature`).

## Complexity Tracking

No violations.

# Implementation Plan: Tidy generated repositories instead of pre-computing lockfile corrections

**Branch**: `init-029` | **Date**: 2026-12-07 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-029-tidy-generated-repos/spec.md` (GitHub issue #58)

## Summary

Generation keeps writing `go.mod`/`go.sum` as the union of the selected atoms' lockfiles, but no longer applies the
pre-computed `templates/go/modules/corrections.json`. Instead, after the files are written and before the optional
initial commit, a new **TidyProject** use case — implemented by a new outer-boundary `modulePersistence` that runs
`go mod tidy` (5-minute timeout, inherited environment) in the target directory — tidies the module. Any tidy failure yields a
structured warning (`INIT-48502`) on the generation result instead of an error; the CLI prints it on stderr in text
mode and both the CLI JSON and the MCP result carry it in a `warnings` array. `scripts/lockfiles` drops the
exhaustive combination pass and stops writing the corrections file, so `make templates-gomod` scales with the atom
count (104 today) instead of the combination count (~24.5k).

## Technical Context

**Language/Version**: Go (version from `go.mod`; unchanged)

**Primary Dependencies**: cobra (CLI), MCP Go SDK, go-git, `golang.org/x/mod` (renderer + script) — no new
dependency; tidy uses `os/exec` against the user's Go toolchain.

**Storage**: Local filesystem (target directory), embedded templates.

**Testing**: Godog BDD suite in `test/integration/` running the real binary (`make bdd-fast`, `make bdd`,
`make gate-full`).

**Target Platform**: macOS/Linux developer machines and CI (GitHub Actions).

**Project Type**: CLI (+ MCP server over the same controllers).

**Performance Goals**: warm-cache tidy ≈ 0.8 s per generated repository (measured on the default selection);
`make templates-gomod` < 10 min (SC-001) — it now runs only the 104 atom tidies plus the settle rounds.

**Constraints**: generation must succeed without network (constitution I) → tidy is best-effort; tidy bounded by a
5-minute timeout; text-mode stdout unchanged.

**Scale/Scope**: ~10 Go files in `internal/`, 1 script, 1 deleted template file, 2 docs, 1 new feature file + edits to
2 existing feature files.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Agent-first CLI** — ✅ no prompts; the warning is structured (`code`, `message`) in JSON and MCP; exit
  codes unchanged (a warning is exit 0); dry run still writes nothing and does not tidy; generation still needs no
  network — tidy is best-effort and falls back to the atom union offline; CLI and MCP stay thin adapters (the warning
  flows through the same controller response).
- [x] **II. Green on arrival** — ✅ every `@gate`/`@gate_full` example keeps the "`go mod tidy` changes nothing" and
  "`git status --porcelain` is empty" assertions, which now prove the generator tidied before committing.
- [x] **III. Architecture skills** — ✅ use case in `internal/application/usecase/`, integration adapter in
  `internal/integration/adapter/`, implementation in `internal/integration/persistence/`, factory in
  `internal/infra/dependency/integration/`, domain entity in `internal/domain/entity/`, DTO in
  `internal/integration/entrypoint/dto/`; work ordered Domain → Application → Integration·In → Integration·Out →
  Infrastructure → Tests → Build.
- [x] **IV. BDD-first** — ✅ feature files listed below; the only fake is the outer boundary itself (environment of the
  Go toolchain: `GOPROXY=off` + empty `GOMODCACHE`, or an empty `PATH`); no new unit tests (none needed — no domain
  logic beyond a constructor-style value).
- [x] **V. Only what was selected** — ✅ tidy only removes what the selection does not use; nothing is added to
  generated repos.
- [x] **VI. No secrets** — ✅ the warning carries tidy's own error text, in which the Go toolchain redacts URL
  passwords (`user:***@`, measured); a BDD scenario with `GOPROXY=https://user:s3cret@127.0.0.1:1` locks that `s3cret`
  never reaches stdout/stderr (FR-016); the environment is never logged.

## Design by layer (block order)

### Domain — `internal/domain/entity/`

- **New** `warning.go`: `type Warning struct { Code, Message string }` plus
  `func TidyWarning(target, reason string) Warning` building the `INIT-48502` tidy warning (message text fixed in
  [contracts/generate-warnings.md](contracts/generate-warnings.md)).
- **Edit** `generation_result.go`: add `Warnings []Warning` and `WithWarnings(warnings []Warning) GenerationResult`.

### Application — `internal/application/`

- **New** `usecase/tidy_project.go`: `type TidyProject interface { Tidy(ctx context.Context, target
  entity.TargetState) []entity.Warning }` — returns no error by design (FR-003).
- **Edit** `service/generate_project.go`: add a `tidyProject usecase.TidyProject` dependency (constructor parameter
  placed after `writeProject`); in `Generate`, inside `if validRequest.ShouldWrite()`, call
  `warnings := g.tidyProject.Tidy(ctx, target)` right after `writeProject.Write` and before `publish`; attach with
  `result.WithWarnings(warnings)`. Dry runs never reach it (FR-009).

### Integration·In — `internal/integration/entrypoint/dto/`

- **New** `warning.go`: `type Warning struct { Code string \`json:"code"\`; Message string \`json:"message"\` }` and
  `NewWarnings([]entity.Warning) []Warning` returning `[]Warning{}` for nil (FR-006: always present).
- **Edit** `generate_response.go`: add `Warnings []Warning \`json:"warnings"\`` filled by `NewWarnings`.
- Controller and route declarations unchanged (the response struct carries the field).

### Integration·Out — `internal/integration/`

- **New** `adapter/module_persistence.go`: `type ModulePersistence interface { usecase.TidyProject }`.
- **New** `persistence/module.go`: `modulePersistence` implementing it — `exec.CommandContext` with
  `context.WithTimeout(ctx, 5*time.Minute)` running `go mod tidy` in `target.Path` with the inherited environment; reads `go.mod`/`go.sum` before
  tidying and writes them back unchanged on any failure (FR-003); on any error (`exec.ErrNotFound`, non-zero exit, deadline) returns
  `[]entity.Warning{entity.TidyWarning(target.Path, reason)}` where reason is the trimmed last line of stderr, or the
  Go error text when stderr is empty, or `timed out after 5m0s` on deadline; on success returns `nil`. Logs
  Started/Finished at debug level (FR-015).
- **Edit** `renderer/project_renderer.go`: delete `lockCorrection` method and its call; `lockDependencies` calls
  `mergeLockfiles(output.files["go.mod"], atoms)`; remove the `encoding/json` import (its only use was the
  corrections parse).
- **Edit** `renderer/lockfile.go`: drop the `correction` parameter, the `correction.apply(...)` call and the
  `lockCorrection.apply` method; `strings` stays imported (`collectSums` uses it).
- **Delete** `renderer/lock_correction.go`; delete `renderContext.lockKey()` in `renderer/render_context.go` (its only
  caller was `lockCorrection`; `lockAtoms()` stays).
- **Delete** `templates/go/modules/corrections.json` (FR-010). Error code `INIT-15500` disappears with it.

### Infrastructure — `internal/infra/`

- **New** `dependency/integration/module_persistence.go`: `GetModulePersistence()` singleton factory (same shape as
  `git_persistence.go`).
- **Edit** `dependency/application/generate_project.go`: pass `integration.GetModulePersistence()` after the
  `WriteProject` argument.
- **Edit** `server/cli/presenter.go`: in `success`, text mode, after `text(p.stdout)` call `warningsText(p.stderr,
  result)` which, for `*dto.GenerateResponse` (and `dto.GenerateResponse`), prints `Warning: <message>` per warning
  (FR-007). JSON mode unchanged (the envelope already marshals `warnings`). MCP needs no change: `success` marshals the
  same response.

### Packages — none.

### Build / scripts / docs

- **Edit** `scripts/lockfiles/main.go`: remove `correction`, `correctedRequire`, `verifyCombinations`, `lockfile`,
  `readLockfile`, `diffLockfiles`, `combinations`, the second `go build`, the corrections write and the
  `sync`/`runtime` imports; keep `withIntegrations` (still used by `catalogAtoms`/`pairAtoms`) and remove the
  `atom.integrations` field and its assignment (only `combinations` read it); `encoding/json`, `slices`, `strings`,
  `maps` stay.
  Final message: `locked N atoms`.
- **Edit** `CLAUDE.md` "Working on templates" lockfile bullet: replace "then tidies every allowed combination and
  records what the union got wrong in `modules/corrections.json` — the gate's `go mod tidy` check proves the result"
  with "generation writes the union and runs `go mod tidy` in the new repository (falling back to the plain union with
  an `INIT-48502` warning when tidy cannot run, e.g. offline) — the gate's `go mod tidy` check proves the result".
- **Edit** `README.md`: in the generation section, one paragraph — the generator tidies the new module online; offline
  it still generates and warns to run `go mod tidy`; and in the contributor section, `make templates-gomod` locks atoms
  only.

## BDD feature files

| Feature file | Change | Locks |
|---|---|---|
| `test/integration/features/generate/generate_tidy.feature` (**new**, tag `@generate_tidy`) | online: `warnings` has 0 items and `go mod tidy` changes nothing; offline (`GOPROXY=off`, `GOMODCACHE={{root}}/modcache`): exit 0, files written, `go.mod` holds the atom requirement, one warning with code `INIT-48502` whose message contains `go mod tidy`; Go missing (`PATH` set to `{{root}}/nobin`): same; offline + `--git`: commit created (`git.commit` exists) and warning; text mode offline: stdout contains `Created`, stderr contains `Warning:` and `go mod tidy`; text mode online: stderr does not contain `Warning:`; dry run offline: 0 warnings, nothing written; credential proxy (`GOPROXY=https://user:s3cret@127.0.0.1:1`, empty `GOMODCACHE`): 1 warning, stdout and stderr do not contain `s3cret` | FR-001, FR-003, FR-005–FR-009, FR-016, US1, US2 |
| `test/integration/features/mcp/mcp_generate.feature` (**edit**) | new scenario: offline MCP `new` → no `isError`, `result.structuredContent.result.warnings` has 1 item with code `INIT-48502` | FR-006, US2 AS5 |
| `test/integration/features/gate/generated_repo_gate.feature` (**unchanged**, already asserts tidy-stable + clean `git status`) | — | FR-012, US1, SC-002 |
| `test/integration/features/generate/golden_output.feature` (**unchanged**) | — | FR-013, SC-004 |

No new step definitions: `the "X" env var is set to "Y"`, `JSON array … should have N items`, `… should contain an
item where …`, `the stderr should contain`, `the file … should contain` and `I save the content of the file` all
exist. The 5-minute timeout (FR-004) is not exercised by BDD (it would take 5 minutes); it is a constant in
`persistence/module.go` and covered by review.

FR-010/FR-011 (no corrections file, script locks atoms only) are verified by `template_integrity` remaining green after
the file deletion and by running `make templates-gomod` once in the implementation (quickstart step 4).

## Project Structure

### Documentation (this feature)

```text
specs/INIT-029-tidy-generated-repos/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── generate-warnings.md
│   └── lockfile-refresh.md
├── checklists/
└── tasks.md
```

### Source Code (repository root)

```text
internal/
├── domain/entity/{warning.go (new), generation_result.go}
├── application/usecase/tidy_project.go (new)
├── application/service/generate_project.go
├── integration/entrypoint/dto/{warning.go (new), generate_response.go}
├── integration/adapter/module_persistence.go (new)
├── integration/persistence/module.go (new)
├── integration/renderer/{project_renderer.go, lockfile.go, render_context.go, lock_correction.go (deleted)}
└── infra/{dependency/integration/module_persistence.go (new), dependency/application/generate_project.go,
          server/cli/presenter.go}
scripts/lockfiles/main.go
templates/go/modules/corrections.json (deleted)
test/integration/features/{generate/generate_tidy.feature (new), mcp/mcp_generate.feature}
CLAUDE.md, README.md
```

**Structure Decision**: single Go project; changes follow the existing 4-layer layout exactly.

## Complexity Tracking

No constitution violations.

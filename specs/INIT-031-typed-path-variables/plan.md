# Implementation Plan: Typed path variables — one generic declaration validates and reads

**Branch**: `init-031` | **Date**: 2026-12-07 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-031-typed-path-variables/spec.md`

## Summary

Replace the generated api block's enum-driven path validator (`enums.VarType` + `vartype.UUID` +
`adapter.PathValidator` + `middleware/path_validator.go` + `GetPathValidator`) with two generic packages: the
framework-free `pkg/varkind` (`Kind[T]` interface with `Parse`/`Rule`; values `PositiveInt`, `Uint`, `UUID`,
`Text`) and the entrypoint `pathvar` (`Var[T]`: `New`, `Validate(code)`, `ValidateWith(err)`, `Get(ctx) T`). The
item, internal-item and s3 attachment routes declare `itemId` once and read it typed; their controllers take
`uuid.UUID`. Generated `pkg/` unit tests cover every kind. The generated skills (and initializr's synced copies)
teach the new pattern, including the skill-only query/form values rewritten onto the same kinds. Golden files are regenerated. See [research.md](research.md) for every
decision and [contracts/pathvar.md](contracts/pathvar.md) for the exact surface.

## Technical Context

**Language/Version**: Go (initializr and generated repos; generics required — Go ≥ 1.18, repos already on a newer toolchain)

**Primary Dependencies**: generated — `github.com/google/uuid` (already locked), fiber v2.52.16 / gin v1.12.0
through `adapter.MiddlewareContext`; initializr — godog BDD harness

**Storage**: N/A

**Testing**: initializr Godog BDD (`test/integration/`, generic step catalog, `@gate`, golden); generated repos'
own `make validate`, BDD and `test/unit/` (new `test/unit/pkg/varkind_test.go`)

**Target Platform**: initializr CLI (macOS/Linux); generated services (Linux server / Lambda)

**Project Type**: CLI code generator (template change)

**Performance Goals**: N/A (one parse per request, same as today)

**Constraints**: rendered Go stable under the generated `make validate` (goimports, golines 150, betteralign);
INIT-030 single-use detector (no unexported function called once — research R6); skills byte-identical to
`.claude/skills` copies; no new module dependency

**Scale/Scope**: 5 template files removed, 2 added (+1 test), ~9 template files edited, 6 skill files edited
(+5 synced copies), 2 initializr feature files (1 edited, 1 new), golden regenerated

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Agent-first CLI** — no CLI surface change; generation stays offline and prompt-free.
- [x] **II. Green on arrival** — every combination with the api block changes; the `@gate` (6 combos incl. `--with
  s3`), lambda deploy gate (gin + s3) and `gate-full` run each generated repo's build, `make validate`, BDD and unit
  tests, so all touched combinations are covered.
- [x] **III. Architecture skills** — `pathvar` sits in `internal/integration/entrypoint/` (Integration·In; it is
  entrypoint input handling like `middleware/`), depends only on the integration adapter, `pkg/errs` and
  `pkg/varkind`; `pkg/varkind` follows `pkg-generic.md` (no `internal/`, no other `pkg/`, exported interface over an
  unexported implementation). The architecture skill's tree shows both. Work is planned block by block (below).
- [x] **IV. BDD-first** — initializr requirements are locked by `generate_path_variables.feature` (new) and the
  updated `generate_routes.feature`, red before templates change. Generated unit tests cover only `pkg/varkind`
  (a `pkg/` helper — within IV and the generated `unit-testing.md` Rule 1); `pathvar` is entrypoint code, covered by
  the generated BDD (user decision, research R8).
- [x] **V. Only what was selected** — `pathvar` ships with the api block only; s3 route changes stay in the s3
  overlay; the gin skill variant changes only under `options/server/gin`.
- [x] **VI. No secrets** — no credentials involved.

Post-design re-check: unchanged, all ✅.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-031-typed-path-variables/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/pathvar.md
├── checklists/
└── tasks.md
```

### Source Code (repository root)

Blocks in order (CLAUDE.md block rule; template paths map to the generated block they render into).

```text
# Tests (red first) — initializr harness
test/integration/features/generate/generate_path_variables.feature   NEW  @typed_path_variables
test/integration/features/generate/generate_routes.feature           EDIT @generate_routes_contract expectations

# Packages — templates/go/blocks/api/pkg/
varkind/kind.go.tmpl                    NEW   Kind[T] interface, kind[T], PositiveInt, Uint, UUID, Text

# Integration·In (generated entrypoint layer) — templates/go/blocks/api/internal/integration/entrypoint/
pathvar/var.go.tmpl                     NEW   key, Var[T], New, Validate, ValidateWith, Get, validation[T].Handle
route/item.go.tmpl                      EDIT  var itemId; drop path field/param + vartype import; itemId.Validate/Get
route/item_internal.go.tmpl             EDIT  drop path field/param + vartype import; itemId.Validate
controller/item.go.tmpl                 EDIT  Get/Update/Delete take uuid.UUID; id.String() to services/logs
middleware/path_validator.go.tmpl       DELETE
enums/var_type.go.tmpl                  DELETE
enums/vartype/value.go.tmpl             DELETE
templates/go/blocks/s3/internal/integration/entrypoint/
route/item_attachment.go.tmpl           EDIT  drop path field/param; itemId.Validate/Get
controller/item_attachment.go.tmpl      EDIT  RequestUpload/Confirm/Download take uuid.UUID

# Integration adapters — templates/go/blocks/{api,s3}/internal/integration/adapter/
api: item_controller.go.tmpl            EDIT  uuid.UUID ids
api: path_validator.go.tmpl             DELETE
s3:  item_attachment_controller.go.tmpl EDIT  uuid.UUID ids

# Infrastructure
templates/go/blocks/api/internal/infra/dependency/entrypoint/path_validator.go.tmpl   DELETE
templates/go/options/server/fiber/internal/infra/dependency/server/router.go.tmpl     EDIT drop GetPathValidator args
templates/go/options/server/gin/internal/infra/dependency/server/router.go.tmpl       EDIT drop GetPathValidator args

# Tests (generated side)
templates/go/blocks/api/test/unit/pkg/varkind_test.go.tmpl   NEW  package pkg_test, table-driven Parse/Rule per kind

# Skills (source of truth, then make sync-skills → .claude/skills/)
templates/go/claude/skills/options/server/fiber/rest-router.md   EDIT  (→ .claude/skills/rest-router.md)
templates/go/claude/skills/options/server/gin/rest-router.md     EDIT
templates/go/claude/skills/blocks/api/controllers.md             EDIT  (→ .claude/skills/controllers.md)
templates/go/claude/skills/core/architecture.md                  EDIT  (→ .claude/skills/architecture.md)
templates/go/claude/skills/core/dependency-injection.md          EDIT  (→ .claude/skills/dependency-injection.md)
templates/go/claude/skills/core/unit-testing.md                  EDIT  (→ .claude/skills/unit-testing.md) layout shows varkind_test.go
templates/go/claude/commands/refactor-diff.md.tmpl               EDIT  Step 5 item 8 "Path variables" (refactor-loop check)
.claude/commands/refactor-diff.md                                EDIT  same item (initializr's own copy; not synced by make sync-skills)

# Build / golden
test/integration/testdata/golden/default.files, default.sha256   REGENERATE
templates/go/modules/*                                           make templates-gomod (expected no diff)
```

**Structure Decision**: single Go module (initializr) whose payload is `templates/go/`; the feature is a template +
skill change locked by initializr's BDD harness and the generated repos' own suites.

### Skill content (FR-014–FR-017, research R10)

- **rest-router.md (fiber, gin)**: new section "Path variables — `pathvar` and `varkind`" with the `varkind` and
  `pathvar` code (identical to the templates), the route example, `Validate` vs `ValidateWith`, kind-by-contract table (`PositiveInt` id never
  0; `Uint` callers may send 0 and expect it to reach the lookup; `UUID`; `Text`; ported route keeps the original's
  kind), "a new kind is one value in `pkg/varkind`" with `Bool`/`Float`/`Date`/`CommaList` examples; query/form
  sections rewritten to `queryvar.New(kind, name, fallback)` / `formvar.New(kind, name, fallback)` (skill-only); remove the VarType enum, `PathValidator`,
  `QueryValidator`, `FormValidator` interfaces and implementations, `typedValue`; replace every route example's
  `i.path.Validate("…", vartype.UUID, "id")` / `ctx.Locals("id").(string)` with `itemId.Validate("…")` /
  `itemId.Get(ctx)`; route constructors and wiring examples lose the path parameter; rule text "The path validator
  stores … string" replaced; review checklist gains the four findings (FR-015) and a refactor-loop check.
- **controllers.md**: route example uses `itemId`; controllers taking a path id take the typed value; finding "a
  controller that parses a path string".
- **architecture.md**: entrypoint tree shows `pathvar/` (var.go) instead of `middleware/path_validator.go` and
  `enums/vartype/`, and the `pkg/` tree shows `varkind/` (kind.go); the data-flow line "Controller receives validated data via ctx.Locals()" becomes "Route
  reads validated values typed (`pathvar` `Get`, payload Locals) and passes them to the controller"; findings list.
- **dependency-injection.md**: wiring example drops `entrypoint.GetPathValidator()`; rule "path variables need no
  getter and no injected validator".
- **unit-testing.md**: the Rule 2 layout lists `pkg/varkind_test.go` under `test/unit/pkg/` as an example of a `pkg/`
  test (no new exception).

### BDD lock (initializr) — `generate_path_variables.feature` (`@typed_path_variables`)

Scenarios (all via existing generic steps):
1. Default generate → `pkg/varkind/kind.go` contains the `Kind[T]` interface, the four kind declarations and their
   rules and imports nothing from `internal/` or `pkg/`; `pathvar/var.go` contains
   `func New[T any](kind varkind.Kind[T], name string) Var[T]`, `Validate(errorCode string) adapter.Middleware`,
   `ValidateWith(refusal error) adapter.Middleware`, the nil-refusal panic text `needs a non-nil refusal`, `Get(ctx adapter.MiddlewareContext) T` and the panic text.
2. Default generate → paths `entrypoint/enums`, `middleware/path_validator.go`, `adapter/path_validator.go`,
   `infra/dependency/entrypoint/path_validator.go` do not exist; `no file under "out" should match
   "vartype|VarType|PathValidator|Locals\(\"id\"\)"`.
3. Outline fiber/gin with `--with s3` → `route/item_attachment.go` contains `itemId.Validate("ATT-05400")` etc. and
   `itemId.Get(ctx)`; controller adapters contain `id uuid.UUID`.
4. `test/unit/pkg/varkind_test.go` generated for the default repo; no `test/unit/entrypoint/` directory.
5. Skills: `no file under "{{repo}}/.claude/skills" should match "vartype|VarType|PathValidator"` and the same
   for `{{repo}}/templates/go/claude` (workspace-scoped, like `@skill_drift`); the generated
   `out/.claude/skills/rest-router.md` contains `pathvar.New(varkind.` and the four findings, for fiber and gin, and the generated
   `out/.claude/commands/refactor-diff.md` contains `**Path variables**` (Step 5 item 8).
6. Scope guards ("Y stays unchanged"): without `--with s3` no `route/item_attachment.go` is generated; the payload
   validator still stores under the entity name (`payload_validator.go` contains `ctx.Locals(p.entity.Name()`), and
   `route/item.go` still reads the payload with `ctx.Locals("CreateItem").(*dto.CreateItem)`. (A repo without the
   api block is impossible: every entrypoint requires `api` in `catalog.json`.)

`generate_routes.feature` `@generate_routes_contract`: expected route texts switch to `itemId.Validate(...)` /
`itemId.Get(ctx)` and add `var itemId = pathvar.New(varkind.UUID, "id")`.

Behaviour (unchanged 400s, typed reads, panics) is proven by the `@gate` running each generated repo's
`items_crud.feature` (detailed 400) and `varkind_test.go` (every kind). `ValidateWith` and the unvalidated-read
panic are locked by the source assertions of scenario 1 and by the compiler (spec Clarifications).

## Complexity Tracking

No violations.

---

description: "Task list for INIT-031 typed path variables"
---

# Tasks: Typed path variables — one generic declaration validates and reads

**Input**: Design documents from `specs/INIT-031-typed-path-variables/`

**Prerequisites**: plan.md, spec.md, research.md (decisions R1–R12), data-model.md, contracts/pathvar.md, quickstart.md

**Tests**: MANDATORY (constitution IV, BDD-first). initializr's Godog features are written and proven red first;
generated-side unit tests cover only the `pkg/varkind` helper (FR-013, decision R8).

**Organization**: grouped by user story; inside a story, files are grouped by CLAUDE.md block (Integration·In →
Integration·Out adapters → Infrastructure → Packages → Tests → Build). Template paths are relative to `templates/go/`.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an incomplete task)
- **[Story]**: US1–US4 from spec.md

---

## Phase 1: Setup

- [x] T001 Confirm the branch `init-031` is rebased on a freshly fetched `origin/main` (INIT-030 merged at `b4a1d62`) and `make build && make bdd-fast` is green before any change (baseline)

---

## Phase 2: Tests first (red) — initializr harness

**Purpose**: lock every requirement in Gherkin before templates change (Tests block: load `bdd-testing.md`,
`bdd-feature-files.md`, `bdd-step-definitions.md`, `testing-setup.md`). Only existing generic steps are used
(`the file … should contain the text`, `should (not) contain`, `the path … should not exist`,
`no file under … should match …`); no new step definitions.

- [x] T002 [P] Create `test/integration/features/generate/generate_path_variables.feature` (`@all @typed_path_variables`) with the six scenarios of plan.md "BDD lock": (1) default generate → `out/pkg/varkind/kind.go` contains `type Kind[T any] interface`, `Parse(value string) (T, error)`, `Rule() string`, the declarations `PositiveInt Kind[uint64]`, `Uint Kind[uint64]`, `UUID Kind[uuid.UUID]`, `Text Kind[string]` and the four rule texts, and does not contain `/internal/` nor `/pkg/`; `out/internal/integration/entrypoint/pathvar/var.go` contains `func New[T any](kind varkind.Kind[T], name string) Var[T]`, `Validate(errorCode string) adapter.Middleware`, `ValidateWith(refusal error) adapter.Middleware`, `Get(ctx adapter.MiddlewareContext) T`, `needs a non-nil refusal` and `read without Validate`; (2) the paths `out/internal/integration/entrypoint/enums`, `out/internal/integration/entrypoint/middleware/path_validator.go`, `out/internal/integration/adapter/path_validator.go`, `out/internal/infra/dependency/entrypoint/path_validator.go` do not exist and no file under `out/internal` matches `vartype|VarType|PathValidator|Locals\("id"\)`; (3) Scenario Outline over `fiber`/`gin` with `--with s3` → `out/internal/integration/entrypoint/route/item_attachment.go` contains `itemId.Validate("ATT-05400")`, `itemId.Validate("ATT-07400")`, `itemId.Validate("ATT-09400")` and `itemId.Get(ctx)`, `out/internal/integration/adapter/item_controller.go` and `item_attachment_controller.go` contain `id uuid.UUID`; (4) default generate → `out/test/unit/pkg/varkind_test.go` exists and the path `out/test/unit/entrypoint` does not exist; (5) no file under `{{repo}}/.claude/skills` nor `{{repo}}/templates/go/claude` matches `vartype|VarType|PathValidator`, and for `fiber`/`gin` the generated `out/.claude/skills/rest-router.md` contains `pathvar.New(varkind.`, `ValidateWith(`, `itemId.Get(ctx)` and the review-finding lines, and the generated `out/.claude/commands/refactor-diff.md` contains `**Path variables**`; (6) scope guards — without `--with s3` the path `out/internal/integration/entrypoint/route/item_attachment.go` does not exist, `out/internal/integration/entrypoint/middleware/payload_validator.go` contains `ctx.Locals(p.entity.Name(), entity)` and `route/item.go` still contains `ctx.Locals("CreateItem").(*dto.CreateItem)`
- [x] T003 [P] Update `test/integration/features/generate/generate_routes.feature` `@generate_routes_contract` (fiber/gin outline at lines ~66–150): replace every `i.path.Validate("ITM-0N400", vartype.UUID, "id")` expectation with `itemId.Validate("ITM-0N400")`, `ctx.Locals("id").(string)` with `itemId.Get(ctx)`, and add an expectation that `route/item.go` contains `var itemId = pathvar.New(varkind.UUID, "id")`
- [x] T004 Run `make bdd TAG="@typed_path_variables || @generate_routes_contract"` and record that every new/changed scenario is red for the expected reason (missing `pathvar`, old route text present); commit nothing yet

---

## Phase 3: Foundational — `pkg/varkind` and `pathvar` (blocks US1–US3)

- [x] T005 Packages block (load `pkg-generic.md`, `comments.md`, `naming-conventions.md`, `architecture.md`): create `templates/go/blocks/api/pkg/varkind/kind.go.tmpl` per contracts/pathvar.md and data-model.md — `type Kind[T any] interface { Parse(value string) (T, error); Rule() string }`; unexported `type kind[T any] struct { parse func(string) (T, error); rule string }` (betteralign order) with methods `Parse` and `Rule`; `var (PositiveInt Kind[uint64] = kind[uint64]{…}; Uint …; UUID Kind[uuid.UUID] = kind[uuid.UUID]{parse: uuid.Parse, …}; Text Kind[string] = …)` with parse funcs as function literals (`strconv.ParseUint(value, 10, 64)`; `PositiveInt` returns `errors.New("zero")` for 0; `Text` returns `errors.New("empty")` for `""`); imports only `errors`, `strconv`, `github.com/google/uuid` (decisions R6, R12)
- [x] T006 Integration·In block (load `controllers.md`, `error-handler.md`, `dtos.md`, `adapters.md` + baseline): create `templates/go/blocks/api/internal/integration/entrypoint/pathvar/var.go.tmpl` — `type key string`; `type Var[T any] struct { kind varkind.Kind[T]; name string }`; `New[T any](kind varkind.Kind[T], name string) Var[T]`; `Validate(errorCode)` returning `v.ValidateWith(errs.BadRequestError("invalid path variable "+v.name, errorCode, errs.ErrorDetails{Attribute: v.name, Messages: []string{v.kind.Rule()}}))`; `ValidateWith(refusal error)` panicking `fmt.Sprintf("path variable %q needs a non-nil refusal", v.name)` when `refusal == nil`, else returning `validation[T]{refusal: refusal, variable: v}`; `validation[T].Handle` (parse `ctx.PathParam(name)` with `kind.Parse` → `return refusal` on error, else `ctx.Locals(key(name), value)` and `return ctx.Next()`); `Get` with comma-ok assertion on `ctx.Locals(key(v.name))` panicking `fmt.Sprintf("path variable %q read without Validate", v.name)`

**Checkpoint**: both packages render and compile in a default generated repo (built in US1).

---

## Phase 4: User Story 1 — Declare once, read typed (P1) 🎯 MVP

**Goal**: item, internal-item and s3 attachment routes use `itemId`; controllers take `uuid.UUID`; the old pattern
is gone. **Independent test**: T002 scenarios 1–3 and 6, T003, and the `@gate` (`items_crud.feature` 400s
unchanged).

### Integration·In (routes + controllers)

- [x] T007 [US1] Edit `templates/go/blocks/api/internal/integration/entrypoint/route/item.go.tmpl`: add `var itemId = pathvar.New(varkind.UUID, "id")` (imports `pathvar` and `<module>/pkg/varkind`); remove the `path` field, the `path adapter.PathValidator` parameter of `Item(...)` and the `vartype` import; use `itemId.Validate("ITM-02400")`, `("ITM-03400")`, `("ITM-05400")`; read `itemId.Get(ctx)` in the update and delete handlers and in `getItem`
- [x] T008 [US1] Edit `templates/go/blocks/api/internal/integration/entrypoint/route/item_internal.go.tmpl`: struct keeps only `controller`; `ItemInternal(controller adapter.ItemController) Routes`; middleware `itemId.Validate("ITM-06400")`; drop the `vartype` import
- [x] T009 [US1] Edit `templates/go/blocks/s3/internal/integration/entrypoint/route/item_attachment.go.tmpl`: remove `path` field/parameter and `vartype` import; `itemId.Validate("ATT-05400"|"ATT-07400"|"ATT-09400")`; pass `itemId.Get(ctx)` to the controller
- [x] T010 [P] [US1] Edit `templates/go/blocks/api/internal/integration/entrypoint/controller/item.go.tmpl`: `Get`, `Update`, `Delete` take `id uuid.UUID`; call services with `id.String()`; log `map[string]any{"id": id.String()}`; `recoverAndHandle` input passes `id.String()` where it passed `id`
- [x] T011 [P] [US1] Edit `templates/go/blocks/s3/internal/integration/entrypoint/controller/item_attachment.go.tmpl`: `RequestUpload`, `Confirm`, `Download` take `id uuid.UUID`; services and log fields get `id.String()`
- [x] T012 [US1] Delete `templates/go/blocks/api/internal/integration/entrypoint/middleware/path_validator.go.tmpl`, `templates/go/blocks/api/internal/integration/entrypoint/enums/var_type.go.tmpl` and `templates/go/blocks/api/internal/integration/entrypoint/enums/vartype/value.go.tmpl` (removes the whole `enums/` folder)

### Integration adapters

- [x] T013 [P] [US1] Edit `templates/go/blocks/api/internal/integration/adapter/item_controller.go.tmpl`: `Get/Update/Delete` take `id uuid.UUID` (import `github.com/google/uuid`); delete `templates/go/blocks/api/internal/integration/adapter/path_validator.go.tmpl`
- [x] T014 [P] [US1] Edit `templates/go/blocks/s3/internal/integration/adapter/item_attachment_controller.go.tmpl`: `RequestUpload/Confirm/Download` take `id uuid.UUID`

### Infrastructure (load `dependency-injection.md`, `properties.md`, `rest-router.md`)

- [x] T015 [US1] Delete `templates/go/blocks/api/internal/infra/dependency/entrypoint/path_validator.go.tmpl`
- [x] T016 [P] [US1] Edit `templates/go/options/server/fiber/internal/infra/dependency/server/router.go.tmpl` and `templates/go/options/server/gin/internal/infra/dependency/server/router.go.tmpl`: remove every `entrypoint.GetPathValidator()` argument (lines ~32–43) so `route.Item(...)`, `route.ItemAttachment(...)` and `route.ItemInternal(entrypoint.GetItemController())` match the new constructors

### Verify

- [x] T017 [US1] Run `make templates-gomod` (expected: no lockfile diff — `uuid` already locked, decision R5), then generate default fiber and `--server gin --with s3` repos into the scratch dir and run `make validate`, `go test ./test/unit/...` and `make bdd` in each; then `make bdd TAG="@generate_routes_contract"` and T002 scenarios 1–3, 6 green

---

## Phase 5: User Story 2 — A new kind is one value (P2)

**Goal**: every kind's edge inputs are proven in the generated repo. **Independent test**: generated
`go test ./test/unit/pkg/` green; T002 scenarios 1 and 4 green.

**Block**: Tests (generated side) — load `unit-testing.md`, `testing-setup.md`.

- [x] T018 [US2] Create `templates/go/blocks/api/test/unit/pkg/varkind_test.go.tmpl` (package `pkg_test`, black-box, standard `testing`, table-driven with `t.Run`): `PositiveInt.Parse` refuses `0`, `-1`, `abc`, ` 5`, `+5`, `18446744073709551616`, `""` and parses `42` → 42; `Uint.Parse` parses `0` → 0 and `42` → 42 and refuses `-1`, `abc`, ` 5`, `+5`, overflow, `""`; `UUID.Parse` parses `123e4567-e89b-12d3-a456-426614174000` to `uuid.MustParse` of it and refuses `not-a-uuid` and `""`; `Text.Parse` refuses `""` and returns `abc` unchanged; `Rule()` of each kind equals `must be a positive integer`, `must be a non-negative integer`, `must be a valid UUID`, `must not be empty`; failure messages state input, got and want (unit-testing.md Rule 3); no helper function, so the single-use check stays green
- [x] T019 [US2] Generate a default repo and run `go test ./test/unit/...` there (incl. `test/unit/architecture/` single-use check) — green; T002 scenarios 1 and 4 green

---

## Phase 6: User Story 3 — Route-specific refusal (P2)

**Goal**: `ValidateWith(err)` returns exactly the route's error; `Get` on an unvalidated variable panics with its
name. **Independent test**: T002 scenario 1's source assertions on `var.go` green and every generated combination
compiles (no runtime test — entrypoint code is BDD-only and no generated route uses `ValidateWith`; spec
Clarifications, decision R8).

- [x] T020 [US3] Confirm T006's `var.go.tmpl` implements `ValidateWith` as the single place that builds the middleware (`Validate` delegates to it), that its nil-refusal panic text is `needs a non-nil refusal` and that `Get`'s panic text is `read without Validate`; T002 scenario 1 green for these assertions

---

## Phase 7: User Story 4 — Skills teach only the new pattern (P1)

**Goal**: FR-014–FR-017. **Independent test**: T002 scenario 5 and `@skill_drift` green; skills' route examples
equal the generated templates.

**Block**: skills are documentation; edit the template sources only, then sync.

- [x] T021 [P] [US4] Edit `templates/go/claude/skills/options/server/fiber/rest-router.md`: add section "Path variables — `pathvar` and `varkind`" containing the exact `pkg/varkind/kind.go` and `pathvar/var.go` code from T005/T006, `Validate` vs `ValidateWith`, kind-by-contract (`PositiveInt` ids never 0; `Uint` when callers may send 0 and expect it to reach the lookup; `UUID`; `Text`; a ported route keeps the kind its original parsed), "a new kind is one value in `pkg/varkind`" with `Bool`/`Float`/`Date`/`CommaList` examples; rewrite the query/form sections to `queryvar.New(kind, name, fallback)` / `formvar.New(kind, name, fallback)` (packages `internal/integration/entrypoint/queryvar` and `formvar`) with `Validate`/`ValidateWith`/`Get` (missing or empty value → fallback; present value breaking the rule → refusal), marked add-when-needed (decision R10); delete the VarType enum block (~lines 775–800), the `QueryValidator`/`PathValidator`/`FormValidator` adapter interfaces (~835–862), their middleware implementations and `typedValue` (~960–1290); replace every route/wiring example (`i.path.Validate(…, vartype.UUID, "id")`, `ctx.Locals("id").(string)`, `path adapter.PathValidator`, `entrypoint.GetPathValidator()`, the `i.query.Validate(…, vartype.Int, …)` mention ~line 450) with the generated shapes from T007–T009/T016; replace the rule "The path validator stores the parameter as a plain `string`" (~line 322) with "read path variables with their declaration's `Get(ctx)`"; add the four review findings (FR-015) to the checklist (~line 2026) (the refactor loop is T027)
- [x] T022 [P] [US4] Apply the same changes to `templates/go/claude/skills/options/server/gin/rest-router.md` (equivalent lines ~377, 536–557, 630–633, 796–892, 989–1310, 1677–1862, 2107, 2129), keeping its gin-specific wording
- [x] T023 [P] [US4] Edit `templates/go/claude/skills/blocks/api/controllers.md`: route example (~lines 69–71) uses `itemId.Validate("ITM-02400")` and `itemId.Get(ctx)`; state that a controller receiving a path id takes the typed value and converts for the service; add finding "a controller that parses a path string"
- [x] T024 [P] [US4] Edit `templates/go/claude/skills/core/architecture.md`: entrypoint tree (~lines 110–117) shows `pathvar/` (`var.go`) instead of `middleware/path_validator.go` and `enums/vartype/`, and the `pkg/` tree (~lines 168–176) shows `varkind/` (`kind.go`); data-flow line ~319 becomes "Route reads validated values typed (`pathvar` `Get`, payload `Locals`) and passes them to the controller"; add the four findings to its review list
- [x] T025 [P] [US4] Edit `templates/go/claude/skills/core/dependency-injection.md`: wiring example (~lines 150–154) drops `entrypoint.GetPathValidator()`; add the rule "path variables (`pathvar`) need no getter and no injected validator"
- [x] T026 [P] [US4] Edit `templates/go/claude/skills/core/unit-testing.md`: the Rule 2 layout shows `varkind_test.go` under `test/unit/pkg/` (package `pkg_test`) as an example `pkg/` test; Rule 1 unchanged (no new exception)
- [x] T027 [P] [US4] Add item `8. **Path variables**:` to Step 5 (cross-layer pass) of `templates/go/claude/commands/refactor-diff.md.tmpl` and of `.claude/commands/refactor-diff.md`: flag `ctx.Locals(<path var>).(T)`, `ctx.PathParam` outside `pathvar` and the context adapter, a controller that parses a path string, and `Get` on a variable its route never validated → declare with `pathvar.New(varkind.<Kind>, name)`, validate with `Validate`/`ValidateWith`, read with `Get` (`rest-router.md`)
- [x] T028 [US4] Run `make sync-skills` (updates `.claude/skills/rest-router.md`, `controllers.md`, `architecture.md`, `dependency-injection.md`, `unit-testing.md`), then `grep -rE 'vartype|VarType|PathValidator' templates/go/claude .claude` returns nothing and `make bdd TAG="@skill_drift || @typed_path_variables"` is green

---

## Phase 8: Polish & cross-cutting

- [x] T029 Regenerate `test/integration/testdata/golden/default.files` and `default.sha256` from `new go --name orders --module github.com/acme/orders` (per CLAUDE.md "Working on templates"); `make bdd TAG=@golden` green
- [x] T030 `make sort-imports`, `make bdd` (incl. 6-combination `@gate`), `make gate-full` and `make validate` all green
- [x] T031 Run quickstart.md steps 1–6 and confirm each expected outcome; self-review every changed file against its block's skills (CLAUDE.md review checklist)

---

## Dependencies & execution order

- Phase 1 → Phase 2 (red) → Phase 3 (varkind + pathvar) → US1 → US2/US3 (need a building generated repo) → US4
  (skills copy the final template code) → Polish.
- US2 (T018) depends only on T005; US3 (T020) only on T006.
- US4 can start after T005–T009/T016 are final (examples must equal the templates).

### Parallel opportunities

- T002 ∥ T003; T010 ∥ T011 ∥ T013 ∥ T014 ∥ T016; T021 ∥ T022 ∥ T023 ∥ T024 ∥ T025 ∥ T026 ∥ T027.

## Implementation strategy

MVP = Phases 1–4 (US1): the defect is removed and every generated repo is green. US2 adds the kinds' unit-test proof; US3 locks `ValidateWith` and the unvalidated-read panic by source;
US4 stops the skills from reintroducing the pattern; Polish regenerates the golden and runs the full gates. Each
phase leaves the tree green.

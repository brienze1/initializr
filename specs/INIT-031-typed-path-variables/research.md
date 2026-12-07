# Research: Typed path variables (INIT-031)

All findings are against `origin/main` at `b4a1d62` (INIT-030 merged, v0.14.0).

## R1 — What the old pattern consists of today

- **Decision**: remove exactly these generated files:
  `templates/go/blocks/api/internal/integration/entrypoint/enums/var_type.go.tmpl`,
  `.../entrypoint/enums/vartype/value.go.tmpl` (the whole `entrypoint/enums/` folder — nothing else lives there),
  `.../entrypoint/middleware/path_validator.go.tmpl`,
  `templates/go/blocks/api/internal/integration/adapter/path_validator.go.tmpl`,
  `templates/go/blocks/api/internal/infra/dependency/entrypoint/path_validator.go.tmpl`.
- **Rationale**: `grep -rlE 'vartype|VarType|PathValidator'` over `templates/go` returns these plus the routes
  (`route/item.go.tmpl`, `route/item_internal.go.tmpl`, s3 `route/item_attachment.go.tmpl`), the two server
  wirings (`options/server/{fiber,gin}/internal/infra/dependency/server/router.go.tmpl`) and the skills. No other
  generated code references them (`context_from_locals.go.tmpl` and `payload_validator.go.tmpl` only use `Locals`).
- **Alternatives considered**: keeping `PathValidator` as a thin wrapper — rejected, the issue removes it and Go
  methods cannot carry type parameters, so a wrapper could not return a typed value.

## R2 — Where the typed value goes and who consumes it

- **Decision**: controllers that receive the item id take `uuid.UUID`:
  `adapter.ItemController.Get/Update/Delete` (`blocks/api/internal/integration/adapter/item_controller.go.tmpl`)
  and `adapter.ItemAttachmentController.RequestUpload/Confirm/Download`
  (`blocks/s3/internal/integration/adapter/item_attachment_controller.go.tmpl`), with their implementations in
  `controller/item.go.tmpl` and s3 `controller/item_attachment.go.tmpl`. Each converts with `id.String()` when it
  calls the application service; log fields use `id.String()` too.
- **Rationale**: the issue's route example passes `itemId.Get(ctx)` (a `uuid.UUID`) straight to the controller.
  Application services (`base/internal/application/service/get_item.go.tmpl`, `delete_item.go.tmpl`, update,
  s3 services) and the domain keep `string` ids (spec Assumptions); the controller is the integration boundary
  that converts, per `controllers.md`.
- **Alternatives considered**: `itemId.Get(ctx).String()` in the route — rejected: it re-stringifies at the route
  and leaves the controller contract untyped, which is the defect.

## R3 — Storage key and framework compatibility

- **Decision**: store under `key(name)` where `type key string` is unexported in `pathvar`.
- **Rationale**: `adapter.MiddlewareContext.Locals(key any, ...)`. Fiber v2.52.16 `c.Locals` takes `interface{}`
  keys (fasthttp user values); gin v1.12.0 `c.Set/Get` take `any` keys (`gin.go.tmpl` `Locals` delegates to them).
  A private key type cannot collide with the payload validator's `entity.Name()` keys or
  `NewContextFromLocalsMiddleware` string keys, and only `pathvar` can read the value.

## R4 — Integer parsing edge cases

- **Decision**: both integer kinds use `strconv.ParseUint(value, 10, 64)`; `PositiveInt` additionally refuses 0.
- **Rationale**: `ParseUint` refuses `-1`, `abc`, ` 5` (space), `+5` (it accepts no sign), the empty string, and
  `18446744073709551616` (`ErrRange`), and accepts `007` as 7 — exactly the spec's edge cases.

## R5 — UUID parsing

- **Decision**: `UUID` uses `uuid.Parse` from `github.com/google/uuid` (already in every api atom lockfile; the old
  validator imports it). No lockfile change expected; `make templates-gomod` is still run to prove it.
- **Rationale**: keeps today's accepted set (canonical, `{...}`, `urn:uuid:`, 32-hex) so no caller is newly refused.
  The generated `import-allowlist.txt` already lists `integration github.com/google/uuid` (controllers, adapters
  and `pathvar` may import it), and `pkg/` may import any module, so `make check-imports` needs no new line.

## R6 — Single-use detector (INIT-030) compatibility

- **Decision**: in `pkg/varkind`, parse functions are function literals inside the kind values (`PositiveInt`,
  `Uint`, `Text`), `UUID` references `uuid.Parse`; the unexported `kind[T]` struct has only exported methods
  (`Parse`, `Rule`). In `pathvar`, `Validate` builds the detailed error and calls `ValidateWith` (exported); the
  middleware is an unexported generic struct whose only method is the exported `Handle`. No unexported function or
  method exists in either package, so `test/unit/architecture/single_use_test.go` has nothing to flag.
- **Rationale**: the detector flags unexported functions/methods called from one place; exported names and
  function literals are not candidates (`single_use_test.go.tmpl` cases "exported function", "function literals").

## R7 — Panic on an unvalidated read

- **Decision**: `Get` does a comma-ok assertion on `ctx.Locals(key(name))`; on a miss it panics with
  `path variable "<name>" read without Validate`.
- **Rationale**: both servers already recover handler panics into a 500 (fiber `app.Use(recover.New())` in
  `options/server/fiber/internal/infra/server/router/router.go.tmpl`; gin `gin.RecoveryWithWriter(io.Discard)` in
  the gin router), so nothing else changes.

## R8 — Generated unit tests (user decision: kinds move to `pkg/`)

- **Decision**: the kinds live in `pkg/varkind` (template `templates/go/blocks/api/pkg/varkind/kind.go.tmpl`) and
  are unit-tested by `templates/go/blocks/api/test/unit/pkg/varkind_test.go.tmpl` (package `pkg_test`, black-box,
  table-driven over `Parse` and `Rule`). `pathvar` (entrypoint) has no unit test.
- **Rationale**: the generated `unit-testing.md` Rule 1 and constitution IV allow unit tests only for domain logic
  and `pkg/` helpers; the issue asks for kind unit tests and only `UUID` is reachable through a generated route.
  The user chose to make the kinds a `pkg/` helper rather than add an exception. The generated `Makefile` runs
  `go test ./test/unit/...`; blocks already ship `test/unit/pkg/` files (`blocks/worker/test/unit/pkg/`,
  `blocks/otel/test/unit/pkg/`), so `test/unit/pkg/` (package `pkg_test`) already exists in that shape.
- **Consequence (recorded in spec Clarifications)**: `ValidateWith` and the unvalidated-read panic have no runtime
  test in the generated repo (no generated route uses them); initializr's BDD asserts their generated source and
  the compiler checks the types. The detailed refusal is exercised by the generated `items_crud.feature`.
- **Alternatives considered**: a named unit-test exception for `test/unit/entrypoint/` (rejected by the user); no
  unit tests (deviates from the issue).

## R12 — `pkg/varkind` shape under the `pkg/` rules

- **Decision**: `type Kind[T any] interface { Parse(value string) (T, error); Rule() string }`, unexported
  `type kind[T any] struct { parse func(string) (T, error); rule string }` with methods `Parse` and `Rule`, and
  exported values `PositiveInt Kind[uint64]`, `Uint Kind[uint64]`, `UUID Kind[uuid.UUID]`, `Text Kind[string]`.
  Imports: `errors`, `strconv`, `github.com/google/uuid` only.
- **Rationale**: `pkg-generic.md` Rule 2 (no `internal/`), Rule 3 (no other `pkg/`, so no `errs` — refusal errors
  are plain `errors.New`), Rule 4 (expose interfaces, unexported implementation), Rule 6 (copy-ready), Rule 7
  (package name = folder). Named `varkind` (not `pathkind`) because the skill-only query/form values reuse the same
  kinds (R10). A new kind is one value in this package. Placed in the api block's overlay
  (`templates/go/blocks/api/pkg/`, which already exists) so it ships only with the api block (constitution V).
- **Alternatives considered**: kinds as exported struct with unexported fields inside `pathvar` (needs an entrypoint
  unit test — rejected with R8); `pkg/pathkind` name (too narrow for query/form).

## R9 — Skills: initializr's own copies

- **Decision**: edit only the template sources and run `make sync-skills`.
- **Rationale**: `.claude/skills/{rest-router,controllers,architecture,dependency-injection}.md` are byte-identical
  copies of `templates/go/claude/skills/{options/server/fiber/rest-router,blocks/api/controllers,core/architecture,
  core/dependency-injection}.md` (`scripts/sync-skills.sh`; verified with `diff -q`). The gin `rest-router.md` is
  generated-only. `@skill_drift` scenarios enforce identity.

## R10 — Skill-only query and form validators (user decision)

- **Decision** (user, 2026-12-07): the rest-router skills' `QueryValidator` / `FormValidator` sections (skill-only,
  never generated), which also use `enums.VarType`, are rewritten to the same typed pattern: query and form values
  are declared once with a `varkind.Kind` and read typed — `queryvar.New(varkind.PositiveInt, "page", 1)` in
  `internal/integration/entrypoint/queryvar/` and `formvar.New(kind, name, fallback)` in
  `internal/integration/entrypoint/formvar/`, each with `Validate(code)` / `ValidateWith(err)` / `Get(ctx)` (a
  missing value yields the fallback). Extra kinds they need (`Bool`, `Float`, `Date`, `CommaList`) are shown as "a
  new kind is one value in `pkg/varkind`" examples. The skills mark these as add-when-needed, not generated. The `vartype` enum block, the `typedValue`
  switch, the `QueryValidator`/`PathValidator`/`FormValidator` adapter interfaces and their getters are removed.
  `FileTypeValidator`'s `enums.FileType` stays (out of scope, not matched by the done-when grep) but its import path
  is unchanged as a skill-only example.
- **Alternatives considered**: drop the sections; generate query/form too — rejected by the user.

## R11 — BDD harness coverage

- **Decision**: lock requirements with initializr's generic steps (`the file … should contain the text`,
  `should not contain`, `the path … should not exist`, `no file under … should match …`) plus the existing `@gate`
  (generated build, `make validate`, generated BDD incl. `items_crud.feature` invalid-UUID 400, and generated unit
  tests) and `golden_output.feature`.
- **Rationale**: no new step definition is needed; the gate already runs each generated repo's own tests.

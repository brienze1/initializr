---

description: "Task list for INIT-030 — inline single-use functions"
---

# Tasks: Inline single-use functions — route handlers, generated helpers, initializr's own code and the skills

**Input**: Design documents from `specs/INIT-030-inline-single-use-functions/`

**Prerequisites**: plan.md, spec.md, research.md (inventory R2/R3, defer rewrite R4), data-model.md,
contracts/single-use-check.md, contracts/route-handlers.md, quickstart.md

**Tests**: MANDATORY (constitution IV, BDD-first). Feature files are written first and proven red. The shipped
single-use check is the one static test (plan Complexity Tracking).

**Organization**: by user story (spec.md). Inside a story, template files are worked block by block by their inner
path (CLAUDE.md "Templates" row), 1–3 files per batch, `make sort-imports` and the block's scenarios after each batch.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: different files, no dependency on an incomplete task
- **[Story]**: US1–US5 from spec.md

---

## Phase 1: Setup

- [x] T001 Confirm the branch `init-030` is based on a freshly fetched `origin/main`, then `make build` and `make bdd-fast` to record the green baseline (repo root)

---

## Phase 2: Foundational — red scenarios and the check (blocks every story)

Load the Tests block skills (`bdd-testing.md`, `bdd-feature-files.md`, `bdd-step-definitions.md`, `testing-setup.md`,
`mock-generic.md`).

- [x] T002 [P] Rewrite `@generate_routes_contract` "…then a mandatory named handler" in `test/integration/features/generate/generate_routes.feature` per contracts/route-handlers.md: assert each `Handle(func(ctx adapter.MiddlewareContext) error {` declaration for create/list/get/update/delete, `return getItem(ctx, i.controller)` in `item.go` and `item_internal.go`, `app.Get("/health").Handle(func(ctx adapter.MiddlewareContext) error {` in `health.go`, and `should not contain` for `Handle(i.`, `Handle(h.`, `func (i *item) create`, `func (i *itemInternal) get`, `func (h *health) check`; add a Scenario Outline over `--server fiber` / `--server gin`
- [x] T003 [P] Create `test/integration/features/generate/generate_single_use.feature` (`@all @agent @single_use`) asserting, for `--entrypoint api`, `--server gin --entrypoint api,worker --with otel,mysql,rabbitmq,email` and `--runtime lambda --with postgres,sqs`: the file `out/test/unit/architecture/single_use_test.go` exists; architecture.md principle 12 contains "A function or method called from exactly one place is written inline at its caller" and the three exceptions; rest-router.md contains "Route handlers are inline closures" and "architecture principle 12" and not "Handlers are named methods"; controllers.md, services.md, webservices.md, properties.md each contain "called from exactly one place is written inline at its caller"; unit-testing.md and bdd-testing.md name `test/unit/architecture/single_use_test.go`; `.claude/commands/refactor-diff.md` Step 5 Inline item names single-use functions and `single_use_test.go`; `CLAUDE.md` `test/unit/` line names the single-use check; and a `--entrypoint api` repository contains no rabbitmq/lambda/email files added by this feature (FR-013)
- [x] T004 [P] Create `test/integration/features/gate/single_use_gate.feature` (`@all @gate @single_use_gate`), modelled on `lock_first_gate.feature`: (1) fresh repo → `go test ./test/unit/architecture/ -count=1 -v` exit 0, stdout contains `--- PASS: TestSingleUse ` and `--- PASS: TestSingleUseDetector `; (2) add `internal/application/service/extra.go` with a private function called once → exit 1, stdout contains `extra.go` and `is called from one place`; (3) same function called from two places → exit 0; (4) called once via `go`, once via `defer`, and a body with `recover()` → exit 0 (one scenario per case, Scenario Outline); (5) a single-use function whose body only uses `defer mu.Unlock()` → exit 1; (6) a route file adding `Handle(i.extra)` with `extra` used once → exit 1
- [x] T005 [P] Create `test/integration/features/workspace/single_use_self.feature` (`@all @maintenance @single_use_self`): (1) `Given I copy "{{repo}}" to "self"`, `When I run "mkdir -p test/unit/architecture && cp templates/go/base/test/unit/architecture/single_use_test.go.tmpl test/unit/architecture/single_use_test.go && go test ./test/unit/architecture/ -count=1" in "self"` → exit 0; (2) same, after `When I run "printf 'func extraSingleUse() {}\nfunc ExtraCaller() { extraSingleUse() }\n' >> pkg/errs/base_error.go" in "self"` (the append step writes text literally, so `printf` in the generic run step adds the newlines) → exit 1 and stdout contains its name and `is called from one place`
- [x] T006 Run `make bdd TAG="@generate_routes_contract,@single_use,@single_use_gate,@single_use_self"` and record that every new/changed scenario is red for the expected reason (missing file, named handlers) — test/integration/
- [x] T007 Write the check per contracts/single-use-check.md in `templates/go/base/test/unit/architecture/single_use_test.go.tmpl` (package `architecture_test`, `TestSingleUse` walking `../../..`, `TestSingleUseDetector` with one case per flagged / not-flagged rule, standard library only, no `[[ ]]` directives, itself free of single-use helpers); load `unit-testing.md`, `comments.md`, `naming-conventions.md` first
- [x] T008 Render it into a scratch repository (`initializr new go … --dir <scratch>`) and run `go test ./test/unit/architecture/ -run TestSingleUseDetector -count=1` there: passes (`TestSingleUse` is expected red until US2; initializr keeps no copy of the file)

**Checkpoint**: scenarios red, detector proven by its own table test.

---

## Phase 3: User Story 1 — Read a route top to bottom (P1) 🎯 MVP

**Goal**: route handlers are closures; `getItem` is the only named handler.

**Independent Test**: `make bdd TAG=@generate_routes_contract` green; generated `route/*.go` match contracts/route-handlers.md.

Load Integration·In skills (`controllers.md`, `error-handler.md`, `dtos.md`, `adapters.md`, baseline) and the router
skill (`rest-router.md`, fiber variant) for the route files.

- [x] T009 [US1] Rewrite `templates/go/blocks/api/internal/integration/entrypoint/route/item.go.tmpl` per contracts/route-handlers.md (closures for create/list/get/update/delete; remove the five methods; keep `getItem`)
- [x] T010 [US1] Rewrite `templates/go/blocks/api/internal/integration/entrypoint/route/item_internal.go.tmpl` (closure calling `getItem`; remove `get`) and `templates/go/blocks/api/internal/integration/entrypoint/route/health.go.tmpl` (closure keeping both `[[if or .Databases (has "worker")]]` branches; remove `check`)
- [x] T011 [US1] Generate `--entrypoint api` and `--server gin --entrypoint api,worker --with postgres` into scratch dirs, run `make validate` there and confirm `git status --porcelain` is empty after it (golines/betteralign stable), then `make bdd TAG=@generate_routes_contract` and `make bdd TAG=@generate_routes` green

**Checkpoint**: US1 done and shippable on its own.

---

## Phase 4: User Story 2 — No single-use helpers in a generated repository (P1)

**Goal**: every entry of research R2 marked Inline / Inline-when-single is done; every generated repository passes
`TestSingleUse`.

**Independent Test**: `make bdd TAG=@single_use_gate` and `make bdd` (6-combination `@gate`) green.

Work each template file under the block its inner path routes to (CLAUDE.md). `defer` bodies follow research R4.
After each batch: generate the affected combinations, run `go test ./test/unit/... -count=1` and `make validate` in
them.

### Domain/Application templates — none (no single-use functions found there)

### Integration·In templates (`controllers.md`, `error-handler.md`, `dtos.md`, `adapters.md`)

- [x] T012 [US2] Inline `handlePanic` into the deferred closure of `templates/go/blocks/api/internal/integration/entrypoint/controller/item.go.tmpl` and delete `templates/go/blocks/api/internal/integration/entrypoint/controller/panic.go.tmpl`
- [x] T013 [P] [US2] Inline `classify` in `templates/go/blocks/worker/internal/integration/entrypoint/consumer/item.go.tmpl` (keep `recoverPanic`, exception a)
- [x] T014 [P] [US2] Inline `stringAttributes` in `templates/go/blocks/lambda/internal/integration/entrypoint/consumer/sqs.go.tmpl` (keep `consume`, exception c)
- [x] T015 [P] [US2] Inline `keySetFor`, `tokenKeyId`, `parseOptions` in `templates/go/options/auth/jwt/internal/integration/entrypoint/middleware/authentication.go.tmpl` and `hasScope` in `templates/go/options/auth/jwt/internal/integration/entrypoint/middleware/scope_validator.go.tmpl`

### Integration·Out templates (`webservices.md`, `dtos.md`, `adapters.md`; `publishers.md` for senders)

- [x] T016 [P] [US2] Inline `fetch` in `templates/go/options/auth/jwt/internal/integration/webservice/jwk.go.tmpl` as an immediately invoked function literal keeping its `defer` (R4)
- [x] T017 [P] [US2] Inline `smtpEmail` in `templates/go/options/email-provider/smtp/internal/integration/sender/smtp_sender.go.tmpl` and `resendEmail` in `templates/go/options/email-provider/resend/internal/integration/sender/resend_sender.go.tmpl`

### Infrastructure templates (`dependency-injection.md`, `properties.md`, `rest-router.md`)

- [x] T018 [US2] In `templates/go/base/internal/infra/properties/properties.go.tmpl` inline `newQueueConsumer`, `newScheduledJob`, `parseFloat`, `splitList`; render `dbConnection` inline when `len .Databases` is 1 and named when 2 or more; render `parseDuration` inline in every combination where it has one caller (named otherwise)
- [x] T019 [US2] In `templates/go/blocks/sql/internal/infra/dependency/database/dsn.go.tmpl` inline `connectionAttributes`; render `postgresDsn` / `mySqlDsn` inline in `templates/go/blocks/sql/internal/infra/dependency/database/__db___db.go.tmpl` when that engine has one instance and named in `dsn.go.tmpl` when it has two or more (delete `dsn.go.tmpl`'s output when it would be empty — an empty render is not written)
- [x] T020 [P] [US2] Inline `firstOrEmpty` in `templates/go/blocks/email/internal/infra/dependency/email/validate.go.tmpl`
- [x] T021 [P] [US2] Inline `countItemsJob` in `templates/go/blocks/worker/internal/infra/dependency/server/worker.go.tmpl`
- [x] T022 [P] [US2] Inline `sampler` in `templates/go/blocks/otel/internal/infra/dependency/telemetry/tracer_provider.go.tmpl`
- [x] T023 [P] [US2] Inline `itemCommandsSqsConsumers` and `flushTraces` in `templates/go/blocks/lambda/internal/infra/dependency/server/lambda.go.tmpl`
- [x] T024 [US2] In `templates/go/blocks/lambda/internal/infra/server/lambda/{function_url,handler,response_writer}.go.tmpl` inline `newRequest`, `queueName`, `newResponseWriter`, `functionUrlResponse`, `isText`; render `serveFunctionUrl` / `isFunctionUrl` inline when the event switch has only the function-URL case (no SQS consumer) and named as switch cases otherwise; keep `consumeSqs`, `isSqs` (b) and the deferred `flushTraces` (a)
- [x] T025 [P] [US2] Inline `spanName` in `templates/go/options/server/fiber/internal/infra/server/middleware/fiber_telemetry.go.tmpl` and `templates/go/options/server/gin/internal/infra/server/middleware/gin_telemetry.go.tmpl`
- [x] T026 [US2] Render `bind` inline in `templates/go/options/server/{fiber,gin}/internal/infra/server/router/router.go.tmpl` when the worker entrypoint is not selected (one caller) and named otherwise; render `shutdown` in `templates/go/options/server/{fiber,gin}/internal/infra/application.go.tmpl` inline where it has one caller and named where it has two or more
- [x] T027 [US2] In `templates/go/blocks/worker/internal/infra/server/worker/scheduler.go.tmpl` and `worker.go.tmpl` inline `newScheduler`, `validateSchedules`, `acquire`; inline `stopConsumers` as the closure passed to `Register("consumers", …)`; render the scheduler's `stop` inline where it has one reference (lambda runtime, no rabbitmq) and named otherwise; keep `safeRun` (a) and `start` (c)

### Packages templates (`pkg-generic.md` + `pkg-<name>.md`)

- [x] T028 [P] [US2] Inline `configuredLevel` in `templates/go/base/pkg/logger/logger.go.tmpl` (load `pkg-logger.md`)
- [x] T029 [US2] In `templates/go/blocks/rabbitmq/pkg/rabbitmq/connection.go.tmpl` inline `use`, `forget`, `wait` into `maintain` with explicit `Unlock` / `timer.Stop()` on every path (R4); keep `maintain` (a)
- [x] T030 [US2] In `templates/go/blocks/rabbitmq/pkg/rabbitmq/{consumer,publisher,topology}.go.tmpl` inline `consume` (immediately invoked literal keeping its `defer`), `handle`, `retry`, `table`, `declareQueue`; render `declareExchange` inline where it has one caller; keep `run` and `safeOutcome` (a)
- [x] T031 [P] [US2] Inline `compose`, `exchange` in `templates/go/options/email-provider/smtp/pkg/smtp/smtp.go.tmpl` and `request` in `templates/go/options/email-provider/resend/pkg/resend/resend.go.tmpl`
- [x] T032 [P] [US2] Confirm `batchEntries` in `templates/go/blocks/sqs/pkg/aws/sqs.go.tmpl` still matches exception (c) after the batch (it stays named); no edit expected

### Tests templates (Tests block skills)

- [x] T033 [US2] In `templates/go/base/test/integration/steps/step_definitions_test.go.tmpl` inline `newTestUtils`, `before` (closure passed to `ctx.Before`), `startApp`, `runModeTags`, `freePort` (explicit `listener.Close()`, R4); keep `resetEnv` (c) and the `register*Steps` list (b)
- [x] T034 [P] [US2] Inline `nativeHttpExample`, `nativeGlobal`, `nativeTenant`, `nativeRoute` in `templates/go/options/server/fiber/test/integration/steps/native_http_example_test.go.tmpl` and the gin twin
- [x] T035 [P] [US2] Inline `handler` in `templates/go/blocks/api/test/integration/mock/api.go.tmpl`; `subscribe`, `unsubscribe` in `templates/go/blocks/rabbitmq/test/integration/mock/broker.go.tmpl` (explicit unlock, R4; keep `deliver`, `handled`); `parseEmail` in both `templates/go/options/email-provider/{smtp,resend}/test/integration/mock/email.go.tmpl`; `newRsaKey` in `templates/go/options/auth/jwt/test/integration/mock/jwks.go.tmpl`
- [x] T036 [P] [US2] Inline `lockCalls`, `isMethodCall` in `templates/go/base/test/unit/application/lock_first_test.go.tmpl` (keep `lateLocks`, c) and `readParts` in `templates/go/options/email-provider/smtp/test/unit/pkg/smtp_test.go.tmpl`

### Build

- [x] T037 [US2] Run `make templates-gomod`; expected result: `templates/go/modules/` unchanged, because inlining moves imports between files of the same package and adds no module (lockfiles are per module, not per file)
- [x] T038 [US2] Run `make bdd TAG=@single_use_gate`, then `make bdd` (incl. 6-combination `@gate`) — every generated repository's `make validate`, `make unit` and `make bdd` pass; fix any newly single-use function the check reports (cascade from R3 note) the same way

**Checkpoint**: US1 + US2 green.

---

## Phase 5: User Story 3 — The skills say it about functions (P1)

**Goal**: FR-005–FR-008, FR-010, FR-012.

**Independent Test**: `make bdd TAG=@single_use` and `make bdd TAG=@skill_drift` green.

- [x] T039 [US3] `templates/go/claude/skills/core/architecture.md` principle 12: add "A function or method called from exactly one place is written inline at its caller" with the exceptions (a) `go`/`defer`/`recover()`, (b) parallel per-case set (switch, table, registration list — step tables), (c) nesting ≥ 3, the sentence "A name alone is not a reason to keep a function", and a pointer to `test/unit/architecture/single_use_test.go`
- [x] T040 [US3] `templates/go/claude/skills/options/server/fiber/rest-router.md` and `templates/go/claude/skills/options/server/gin/rest-router.md`: Rule 4 text ("one named handler method per route" → closures), replace the "Handlers are named methods" bullet with "Route handlers are inline closures (architecture principle 12); a named function only when two or more routes share it (`getItem`)", rewrite every `Handle(i.…)` / `Handle(h.check)` / `func (i *item) …` example (24 fiber, 22 gin hits) per contracts/route-handlers.md
- [x] T041 [P] [US3] `templates/go/claude/skills/blocks/api/controllers.md`: rewrite its 3 route snippets to closures; add the one-line rule
- [x] T042 [P] [US3] Add the one-line rule "A private function or method called from exactly one place is written inline at its caller (architecture principle 12)." to Core Rules of `templates/go/claude/skills/core/services.md`, `templates/go/claude/skills/blocks/api/webservices.md` (and make Example 3 state the helper exists only when called from two or more places) and `templates/go/claude/skills/core/properties.md`
- [x] T043 [P] [US3] Describe the shipped single-use check next to lock-first in `templates/go/claude/skills/core/unit-testing.md` (allowed list, layout tree with `architecture/single_use_test.go`, checklist line), `templates/go/claude/skills/core/bdd-testing.md` (allowed unit tests sentence) and `templates/go/claude/root/CLAUDE.md.tmpl` (`test/unit/` line)
- [x] T044 [P] [US3] `templates/go/claude/commands/refactor-diff.md.tmpl` Step 5 item 5 and this repo's `.claude/commands/refactor-diff.md` equivalent cross-layer Inline item: add "no private function or method called from exactly one place unless an architecture principle 12 exception applies; `test/unit/architecture/single_use_test.go` green"
- [x] T045 [US3] Run `make sync-skills`, then `make bdd TAG=@single_use` and `make bdd TAG=@skill_drift` (`templates/go/claude/skills/core/dependency-injection.md` is not edited: it composes `route.Router(...)` and shows no handler (R6))

---

## Phase 6: User Story 4 — A detector keeps the rule (P2)

**Goal**: FR-009 end to end in generated repositories.

**Independent Test**: `make bdd TAG=@single_use_gate` green (all cases of T004).

- [x] T046 [US4] Run `make bdd TAG=@single_use_gate` and `make bdd TAG=@lock_first_gate`; fix the check in `templates/go/base/test/unit/architecture/single_use_test.go.tmpl` for any failing case without weakening a scenario

---

## Phase 7: User Story 5 — initializr's own code follows the rule (P2)

**Goal**: FR-011, SC-002 — every entry of research R3 inlined; `TestSingleUse` green over initializr.

**Independent Test**: `make bdd TAG=@single_use_self` green; full `make bdd-fast` green.

Block order per CLAUDE.md; after each batch `make sort-imports`, `go test ./test/unit/... -count=1` and the scenarios
that touch the block.

- [x] T047 [US5] Domain: inline `validateRuntime`, `sortEntrypoints`, `validateOptions`, `validateIntegration`, `validateName`, `validateModule` in `internal/domain/entity/generation_request.go` and `isValidOwner`, `isValidRepositoryName` in `internal/domain/entity/repository_name.go` (load `entities.md`, `enums.md`)
- [x] T048 [US5] Application: inline `preflight` in `internal/application/service/generate_project.go` (keep `publish`, c) (load `usecases.md`, `services.md`, `adapters.md`)
- [x] T049 [US5] Integration·In: inline `firstMessage` in `internal/integration/entrypoint/dto/field_error.go`, `nonNilOptions` in `internal/integration/entrypoint/dto/generate_response.go`, `decodeArguments` in `internal/integration/entrypoint/route/arguments.go` (keep `mergeOptions`, c), `messageFor` in `internal/integration/entrypoint/validator/custom.go`
- [x] T050 [US5] Integration·Out: inline `signature` in `internal/integration/persistence/git.go`; `removeEmptyDirectories`, `listFiles` in `internal/integration/persistence/target.go`; `createPath` in `internal/integration/webservice/github.go` (load `persistence.md`, `models.md`, `webservices.md`)
- [x] T051 [US5] Integration·Out (renderer): inline `newDatabaseContexts`, `expand` in `internal/integration/renderer/database_context.go`; `formatSums`, `mergeLockfiles`, `apply`, `sortedRequires` in `internal/integration/renderer/lockfile.go`; `renderTemplate`, `formatGoSource`, `generatedFiles` in `internal/integration/renderer/project_renderer.go`; `lockKey`, `newRenderContext`, `blockIds`, `instanceOptionNames` in `internal/integration/renderer/render_context.go` (keep `has`, b); `sourcesFor` in `internal/integration/renderer/source.go`
- [x] T052 [US5] Infrastructure: inline `exitCodeFor` (`internal/infra/server/cli/exit_code.go`), `newMcpCommand` (`mcp_command.go`), `generateText`, `shortCommit`, `versionText`, `failure`, `fieldSuffix`, `routeText`, `catalogText` (`presenter.go`), `validateOutput`, `asBaseError`, `commandName`, `outputFromArgs` (`root_command.go`), `positionalInputs`, `commandUse`, `commandArgs`, `addFlag`, `commandArguments`, `flagValue` (`route_command.go`), `newVersionCommand` (`version_command.go`), and `success`, `failure`, `asBaseError` (`internal/infra/server/mcp/result.go`), `inputSchema`, `kindSchema` (`internal/infra/server/mcp/route_tool.go`) (load `dependency-injection.md`, `properties.md`, `rest-router.md`); delete any file left empty
- [x] T053 [US5] Packages: inline `configuredLevel` in `pkg/logger/logger.go` (load `pkg-generic.md`, `pkg-logger.md`)
- [x] T054 [US5] Tests: inline `handler` in `test/integration/mock/api.go`; `drain`, `startMcpSession`, `notify` in `test/integration/steps/mcp_client_test.go`; `before`, `buildBinary` in `test/integration/steps/step_definitions_test.go`; `loadTermFixture` in `test/integration/steps/then_terms_steps_test.go`; `stopLeftoverMcpServer` in `test/integration/steps/when_mcp_steps_test.go` (Tests block skills)
- [x] T055 [US5] Build: inline `verifyCombinations` in `scripts/lockfiles/main.go` (load `makefile.md`); run `make templates-gomod` to prove the script still works
- [x] T056 [US5] Run `make bdd TAG=@single_use_self`; inline every initializr function it still reports (cascades), then `make bdd-fast` green

---

## Phase 8: Polish & Cross-Cutting

- [x] T057 Regenerate `test/integration/testdata/golden/default.files` and `default.sha256` from `initializr new go --name orders --module github.com/acme/orders` and confirm the diff touches only files this feature changed; `make bdd TAG=@golden` green
- [x] T058 `make validate` in initializr (incl. `@skill_drift`)
- [x] T059 `make bdd` (full suite incl. 6-combination `@gate`) and `make gate-full` green
- [x] T060 Run quickstart.md sections 1–3 and confirm each expected outcome
- [x] T061 Self-review against CLAUDE.md "Review checklist" and run `/refactor-diff` until clean

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 (red scenarios + the check) → US1 → US2 → US3 → US4 → US5 → Polish.
- US1 needs only Phase 2. US2 needs Phase 2 (the check measures it) and US1 (route files are part of every repository).
  US3 is text-only and can run in parallel with US2 once Phase 2 is done. US4 needs US2 (the `@single_use_gate`
  fresh-repo case needs a clean repository). US5 needs Phase 2 only and can run in parallel with US2/US3 (disjoint
  files), but its golden/full-suite proof comes in Polish.
- Inside US2, tasks without [P] touch files another task also touches or depend on a rendered combination being
  rebuilt; [P] tasks touch disjoint template files.

## Parallel Example

```text
# Phase 2
T002 generate_routes.feature | T003 generate_single_use.feature | T004 single_use_gate.feature | T005 single_use_self.feature

# US2 Integration·In / Out
T013 consumer/item.go.tmpl | T014 consumer/sqs.go.tmpl | T015 auth middleware | T016 jwk.go.tmpl | T017 senders

# US3
T041 controllers.md | T042 services/webservices/properties | T043 unit-testing/bdd-testing/CLAUDE.md | T044 refactor-diff
```

## Implementation Strategy

- **MVP**: Phase 1–3 (US1) — routes read top to bottom; ship-ready on its own.
- **Increment 2**: US2 + US3 — every generated repository clean, skills teach it.
- **Increment 3**: US4 + US5 — enforcement proven, initializr compliant.
- Merge only when Polish is green, including `make gate-full`.

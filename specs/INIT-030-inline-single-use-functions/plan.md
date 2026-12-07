# Implementation Plan: Inline single-use functions — route handlers, generated helpers, initializr's own code and the skills

**Branch**: `init-030` | **Date**: 2026-12-07 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-030-inline-single-use-functions/spec.md` (issue #57)

## Summary

Every private function or method referenced from exactly one place is written inline at its caller, in generated
repositories (production and test code, judged per rendered repository) and in initializr's own code, unless one of
three structural exceptions applies: (a) started with `go`/`defer` or calls `recover()`; (b) one of a set of parallel
per-case functions (switch cases, a table literal, values passed to the same callee such as `ctx.Step`, or a list of
sibling calls such as `register*Steps(ctx, test)`); (c) the call-site nesting plus the body's nesting reaches 3.
Route handlers become closures inside `Handle(...)`; only `getItem` (two routes) stays named. A standard-library
static check, `test/unit/architecture/single_use_test.go`, ships in every generated repository, so `make validate`
(and therefore the `@gate`/`gate-full` combinations) fails on a new single-use function; initializr runs the same
template source over a copy of its own tree from a BDD scenario. The skills (architecture principle 12, rest-router for both servers, controllers, services,
webservices, properties, unit-testing, bdd-testing), the generated `CLAUDE.md` and the refactor command say so.
Behaviour is unchanged. Design: [research.md](research.md). Check rules: [contracts/single-use-check.md](contracts/single-use-check.md).
Route shape: [contracts/route-handlers.md](contracts/route-handlers.md).

## Technical Context

**Language/Version**: Go (initializr and generated repositories; versions as pinned in `go.mod` / lockfiles)

**Primary Dependencies**: standard library `go/ast`, `go/parser`, `go/token` for the check; no new module

**Storage**: N/A

**Testing**: godog BDD in `test/integration/` (initializr) and each generated repository's own suite through `@gate`
/ `gate-full`; the check itself is a shipped static test like `lock_first_test.go`

**Target Platform**: macOS/Linux developer machines and GitHub Actions; no Docker

**Project Type**: CLI code generator with Go templates under `templates/go/`

**Performance Goals**: the check parses one module with the standard parser; it must finish within the existing
`go test ./test/unit/...` run (a generated repository has a few hundred files; parse time is well under a second)

**Constraints**: behaviour identical (FR-004); no new imports anywhere, so lockfiles do not change (`make
templates-gomod` re-run only as a check); template Go stays stable under golines 150 and betteralign; the check file
contains no `[[ ]]` directives so the rendered file equals the template, which the initializr scenario runs as-is; `.claude/skills/` re-synced with `make
sync-skills`

**Scale/Scope**: ~80 generated functions across ~40 template files (research R2), 67 initializr functions across
~30 files (R3), 10 skill/command files, 1 new shipped file, 1 new initializr test file, golden output

## Constitution Check

- [x] **I. Agent-first CLI**: no CLI surface change — commands, flags, JSON and exit codes are unchanged; the
  inlining in `internal/infra/server/cli` and `mcp` is behaviour-preserving and every existing scenario stays green.
- [x] **II. Green on arrival**: the new check runs inside every generated repository's `make validate`, which the
  `@gate` (6 combinations) and `gate-full` (the rest) already execute; template changes are proven by those gates.
- [x] **III. Architecture skills**: no file changes layer; the only new Go file in templates is a test under
  `test/unit/architecture/`; work is ordered block by block (Domain → Application → Integration·In →
  Integration·Out → Infrastructure → Packages → Tests → Build) in initializr and in each template block.
- [x] **IV. BDD-first**: feature files are listed below and written red by `/create-tests`. initializr adds no unit
  test: its own tree is checked by a BDD scenario that runs the shipped check in a copy. Generated repositories get
  the shipped static check (see Complexity Tracking) because their skill asks for it (`unit-testing.md`).
- [x] **V. Only what was selected**: the check file lives in `base/` (it applies to every repository and contains
  nothing block-specific); every inline-when-single branch is rendered from the existing selection data
  (`.Databases`, `has "worker"`, runtime); the skill drift scenarios keep `.claude/skills/` identical, and the check
  has a single source (no copy in initializr).
- [x] **VI. No secrets**: no credential handling touched.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-030-inline-single-use-functions/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── single-use-check.md
│   └── route-handlers.md
├── checklists/
└── tasks.md
```

### Source Code (repository root)

```text
templates/go/
├── base/
│   ├── internal/infra/properties/properties.go.tmpl              ← inline newQueueConsumer/newScheduledJob/parseFloat/splitList; dbConnection, parseDuration inline-when-single
│   ├── pkg/logger/logger.go.tmpl                                 ← inline configuredLevel
│   ├── test/integration/steps/step_definitions_test.go.tmpl      ← inline newTestUtils/before/startApp/runModeTags/freePort
│   ├── test/unit/application/lock_first_test.go.tmpl             ← inline lockCalls/isMethodCall
│   └── test/unit/architecture/single_use_test.go.tmpl            ← NEW shipped check (no template directives)
├── blocks/
│   ├── api/internal/integration/entrypoint/route/{item,item_internal,health}.go.tmpl   ← closures (R1)
│   ├── api/internal/integration/entrypoint/controller/{item.go.tmpl,panic.go.tmpl}    ← inline handlePanic, delete panic.go.tmpl
│   ├── api/test/integration/mock/api.go.tmpl                     ← inline handler
│   ├── sql/internal/infra/dependency/database/{dsn.go.tmpl,__db___db.go.tmpl}         ← connectionAttributes; dsn inline-when-single
│   ├── email/internal/infra/dependency/email/validate.go.tmpl    ← firstOrEmpty
│   ├── worker/internal/infra/dependency/server/worker.go.tmpl    ← countItemsJob
│   ├── worker/internal/infra/server/worker/{scheduler,worker}.go.tmpl                 ← newScheduler/validateSchedules/acquire/stop(when single)/stopConsumers
│   ├── worker/internal/integration/entrypoint/consumer/item.go.tmpl                   ← classify
│   ├── otel/internal/infra/dependency/telemetry/tracer_provider.go.tmpl               ← sampler
│   ├── lambda/internal/infra/dependency/server/lambda.go.tmpl                         ← itemCommandsSqsConsumers/flushTraces
│   ├── lambda/internal/infra/server/lambda/{function_url,handler,response_writer}.go.tmpl
│   ├── lambda/internal/integration/entrypoint/consumer/sqs.go.tmpl                    ← stringAttributes
│   ├── rabbitmq/pkg/rabbitmq/{connection,consumer,publisher,topology}.go.tmpl
│   └── rabbitmq/test/integration/mock/broker.go.tmpl             ← subscribe/unsubscribe
├── options/
│   ├── server/{fiber,gin}/internal/infra/application.go.tmpl     ← shutdown inline-when-single
│   ├── server/{fiber,gin}/internal/infra/server/router/router.go.tmpl                 ← bind inline-when-single
│   ├── server/fiber/.../middleware/fiber_telemetry.go.tmpl, server/gin/.../gin_telemetry.go.tmpl ← spanName
│   ├── server/{fiber,gin}/test/integration/steps/native_http_example_test.go.tmpl     ← native* helpers
│   ├── auth/jwt/internal/integration/{entrypoint/middleware/{authentication,scope_validator},webservice/jwk}.go.tmpl
│   ├── auth/jwt/test/integration/mock/jwks.go.tmpl               ← newRsaKey
│   ├── email-provider/smtp/{internal/integration/sender/smtp_sender,pkg/smtp/smtp,test/integration/mock/email,test/unit/pkg/smtp_test}.go.tmpl
│   └── email-provider/resend/{internal/integration/sender/resend_sender,pkg/resend/resend,test/integration/mock/email}.go.tmpl
└── claude/
    ├── skills/core/{architecture,services,properties,unit-testing,bdd-testing}.md
    ├── skills/blocks/api/{controllers,webservices}.md
    ├── skills/options/server/{fiber,gin}/rest-router.md
    ├── commands/refactor-diff.md.tmpl                            ← Step 5 item 5
    └── root/CLAUDE.md.tmpl                                       ← test/unit line

internal/, pkg/, scripts/lockfiles/, test/integration/{mock,steps}/   ← initializr inlining (research R3)
.claude/skills/                                                       ← make sync-skills
.claude/commands/refactor-diff.md                                     ← same Step 5 line
test/integration/testdata/golden/{default.files,default.sha256}       ← regenerated
```

**Structure Decision**: single Go module; generated-repository changes live in the template block/option that
renders the file; initializr changes follow its own layers. Block order for the implementation (CLAUDE.md):
Tests (red) → templates by inner path (Domain → … → Packages → Tests) → initializr Domain → Application →
Integration·In → Integration·Out → Infrastructure → Packages → Tests → Build/golden.

### BDD feature files (written red by `/create-tests`)

| Feature file | Tags | Locks |
|---|---|---|
| `test/integration/features/generate/generate_routes.feature` (rewrite `@generate_routes_contract`) | `@generate_routes_contract` | FR-001: closures in `Handle(...)`, `getItem` the only named handler, no `func (i *item) create`/`func (h *health) check`, for fiber and gin |
| `test/integration/features/generate/generate_single_use.feature` (new) | `@all @agent @single_use` | FR-005–FR-010, FR-013: skill texts (principle 12 + exceptions, rest-router both servers, controllers, services, webservices, properties, unit-testing, bdd-testing), refactor command line, generated CLAUDE.md line, check file present in every repository (several combinations) and identical to the template |
| `test/integration/features/gate/single_use_gate.feature` (new, modelled on `lock_first_gate.feature`) | `@all @gate @single_use_gate` | FR-002, FR-003, FR-009, SC-001, SC-004: fresh repository passes `TestSingleUse`/`TestSingleUseDetector`; an added single-use function fails naming file/line/name; `go`, `defer`, `recover()` call/body exempt; two callers pass; added function with a `defer` body is still flagged; a function passed once to `Handle` is flagged |
| `test/integration/features/workspace/single_use_self.feature` (new) | `@all @maintenance @single_use_self` | FR-011, SC-002, SC-004: copy `{{repo}}` to `self`, run `mkdir -p test/unit/architecture && cp templates/go/base/test/unit/architecture/single_use_test.go.tmpl test/unit/architecture/single_use_test.go && go test ./test/unit/architecture/ -count=1` in `self` → exit 0; with a single-use function appended to a copied initializr file → exit 1 naming it |
| `test/integration/features/generate/golden_output.feature` (unchanged text) | `@golden` | FR-004: regenerated golden files |
| Existing `@gate` / `gate-full` scenarios (unchanged) | `@gate`, `@gate_full` | FR-002, FR-004, SC-001, SC-005: every combination's `make validate` (now including the check) and BDD suite pass |
| Existing `@skill_drift` (unchanged) | `@skill_drift` | FR-012 |

Steps: reuse the generic catalog — `I run initializr with args`, `I run "<cmd>" in "<dir>"`, `the file … should
contain the text`, `the file … should not contain`, `the file … exists with content`, `I save the content of the
file … as …`, `the file … should have the saved content`, `the stdout should contain/match`, `the exit code should
be`. No new step definition is needed.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| Generated repositories get a second shipped static test (`test/unit/architecture/`) beside lock-first — constitution IV's "unit tests only for domain/`pkg/`" is initializr's rule and initializr itself adds none, but the generated `unit-testing.md` must be widened the same way it was for lock-first | The user chose a shipped detector (spec Clarifications); a whole-module source check must run in each generated repository's own `make validate` | A BDD scenario only in initializr would not protect generated repositories after generation; the lock-first check is the accepted precedent |
| Rule (c) and "inline-when-single" add template branches (`[[if]]` on instance count / runtime / worker) | User decision: single-use is judged per repository because the check runs per repository | Always-inline duplicates connection code per database instance; an allowlist gives the rule a back door — both rejected by the user |

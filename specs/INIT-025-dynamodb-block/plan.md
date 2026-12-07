# Implementation Plan: DynamoDB block — single-table persistence with an in-process fake

**Branch**: `init-025` | **Date**: 2026-12-06 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-025-dynamodb-block/spec.md`

## Summary

Add an available `dynamodb` integration block (named instances, shared namespace with SQL) to `catalog.json`. In
initializr's own code, the domain `BlockInstance` learns its `Family`, and the renderer splits instances into SQL
`Databases` (unchanged meaning), `DynamoDbs`, and the store-neutral `Instances`/`PrimaryDb`/`ItemsStore`, expanding
`__dynamodb__` paths per DynamoDB instance and keeping lock atoms free of duplicates. In the templates, add
`blocks/dynamodb/` (client interface, per-instance getter, single-table item persistence with conditional writes and
a name guard, health pinger, in-memory fake, steps, features, skills), make the health files store-neutral, and
switch every "which store holds items" branch from `.Databases` to `.ItemsStore`. Regenerate lockfile atoms. Lock
it all with initializr BDD scenarios (generation, catalog, vendor neutrality, gate) and the generated repo's own BDD
suite. Golden default output stays byte-identical.

Research: [research.md](research.md) · Data model: [data-model.md](data-model.md) · Contracts:
[contracts/](contracts/) · Validation: [quickstart.md](quickstart.md)

## Technical Context

**Language/Version**: Go (toolchain from `go.mod`; generated repos use the same)

**Primary Dependencies**: initializr itself — none new. Generated DynamoDB repos — `github.com/aws/aws-sdk-go-v2`
(`config`, `service/dynamodb`, `feature/dynamodb/attributevalue`); with `otel`,
`go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws`. Versions are resolved by
`make templates-gomod` against the shared universe (the AWS core modules already pinned for `sqs`).

**Storage**: DynamoDB (generated repos, primary instance holds items); in-memory fake in their BDD suite

**Testing**: initializr — godog BDD in `test/integration/` (`make bdd-fast`, `make bdd` `@gate`, `make gate-full`);
generated repos — their own godog suite (`make bdd`), `make unit`, `make validate`

**Target Platform**: macOS/Linux CLI; generated repos build anywhere Go does

**Project Type**: CLI code generator (templates + embedded skills)

**Performance Goals**: N/A (example persistence; listing uses an index query, never a scan — SC-006)

**Constraints**: default output byte-identical (golden); SQL-only output unchanged except the health service's
variadic signature (R7); generated BDD fully in-process; no vendor names beyond the selection
(`@vendor_neutrality_selection`); template Go stable under the generated `make validate` (goimports, golines 150,
betteralign) and `deadcode -test`; rendered Go must `go/format`.

**Scale/Scope**: 1 catalog block, ~2 domain/renderer files in initializr, ~25 new template files, ~20 edited template
files, 2 new skills, ~170 new lockfile atoms (every subset base gains `+dynamodb`, and `+dynamodb+otel`).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Agent-first CLI** — ✅ no new command or flag; `--with dynamodb[:name]` reuses existing parsing,
  validation errors and JSON output; generation stays offline (templates embedded).
- [x] **II. Green on arrival** — ✅ `--with dynamodb` joins `@gate`; five mixes join `@gate_full` (spec
  Clarifications); `make templates-gomod` verifies `go mod tidy` for every allowed combination.
- [x] **III. Architecture skills** — ✅ every new file has its layer below (Project Structure); the persistence
  pattern mirrors the SQL block (adapter port → persistence → model, getter in `dependency/database`).
- [x] **IV. BDD-first** — ✅ feature files listed per requirement (table below); generated suite fakes only the
  outermost boundary (the DynamoDB client); no new unit tests in initializr.
- [x] **V. Only what was selected** — ✅ every new template is under `blocks/dynamodb/` or gated by `.Instances`,
  `.DynamoDbs` or `ItemsStore`; skills ship only with the block; drift check covers `blocks/*/*.md`; vendor fixture
  updated so non-DynamoDB repos still fail on any DynamoDB term.
- [x] **VI. No secrets** — ✅ properties hold region, endpoint and table only; credentials come from the SDK default
  chain; no credential in `.env.example`, README, fixtures or tests.

Post-design re-check: ✅ all six hold (no design choice in Phase 1 added a gate violation).

## Project Structure

### Documentation (this feature)

```text
specs/INIT-025-dynamodb-block/
├── spec.md
├── plan.md              # this file
├── research.md          # R1–R10 decisions
├── data-model.md        # rows, render context, fake
├── quickstart.md        # validation guide
├── contracts/
│   ├── cli-selection.md       # selection, errors, generated layout
│   ├── generated-api.md       # REST outcomes in DynamoDB repos (status/error codes)
│   └── fake-and-skills.md     # fake surface, step catalog, skill outline
├── checklists/
└── tasks.md             # /speckit-tasks
```

### Source Code — initializr (by block, in work order)

```text
internal/domain/entity/block_instance.go          # Domain: + Family field
internal/domain/entity/generation_request.go      # Domain: instances() copies block.Family
internal/integration/renderer/database_context.go # Integration·Out: Family on context, __dynamodb__ expansion,
                                                  #   DynamoDb env prefix/Title helpers
internal/integration/renderer/render_context.go   # Integration·Out: Instances, Databases (sql), DynamoDbs,
                                                  #   PrimaryDb, ItemsStore; lockSuffixes skips every instance kind
internal/integration/renderer/project_renderer.go # Integration·Out: expand __dynamodb__ paths per DynamoDbs
test/integration/features/generate/generate_dynamodb.feature        # Tests (new)
test/integration/features/catalog/catalog.feature                    # Tests (+ dynamodb instances example)
test/integration/features/gate/generated_repo_gate.feature           # Tests (+ @gate / @gate_full examples)
test/integration/features/generate/generate_vendor_neutrality.feature # Tests (+ --with dynamodb example)
test/integration/testdata/vendor_terms.json                          # Tests (allowedBy dynamodb)
```

### Templates — `templates/go/` (path inside the template decides the block)

New, `blocks/dynamodb/`:

```text
pkg/aws/dynamodb.go.tmpl                                         # Packages: DynamoDbApi interface
pkg/errs/dynamodb_error.go.tmpl                                  # Packages: DynamoDbError (IS-02500), gated ItemsStore
internal/infra/dependency/database/__dynamodb___dynamodb.go.tmpl # Infra: Get/Set<Title>DynamoDb per instance
internal/infra/dependency/integration/dynamodb_health.go.tmpl    # Infra: GetDynamoDbHealth
internal/integration/persistence/item.go.tmpl                    # Integration·Out: items, gated ItemsStore=dynamodb
internal/integration/persistence/model/item.go.tmpl              # Integration·Out: item + name-guard rows, same gate
                                                                 # (same paths as the SQL files; a template that renders
                                                                 #  empty is not written, so only one store's file exists)
internal/integration/persistence/dynamodb_health.go.tmpl         # Integration·Out: DescribeTable pinger
test/integration/mock/dynamodb.go.tmpl                           # Tests: fake
test/integration/steps/given_dynamodb_steps_test.go.tmpl         # Tests: seed, failure, competing writer
test/integration/steps/then_dynamodb_steps_test.go.tmpl          # Tests: row assertions
test/integration/features/items/items_dynamodb.feature.tmpl      # Tests: gated ItemsStore=dynamodb
claude/skills/blocks/dynamodb/dynamodb.md                        # skill (persistence)
claude/skills/blocks/dynamodb/mock-dynamodb.md                   # skill (mock)
```

Moved `blocks/sql/` → `base/`, gated `[[if .Instances]]` (content unchanged except the service):
`internal/domain/entity/health.go`, `internal/application/usecase/ping_databases.go`,
`internal/application/service/check_health.go` (variadic `...usecase.PingDatabases`, merged map),
`internal/infra/dependency/application/check_health.go` (passes `GetDatabaseHealth()` when `.Databases`,
`GetDynamoDbHealth()` when `.DynamoDbs`), `internal/integration/adapter/database_health.go`.

Edited (each change gated so default and SQL output stay as they are):

```text
catalog.json                                    # + dynamodb block
base/internal/domain/entity/item.go             # Version int64 when ItemsStore=dynamodb
base/pkg/errs/factories.go                      # ConflictError when ItemsStore=dynamodb
base/internal/infra/properties/properties.go    # <Title>DynamoDb sections, DynamoDbConnection type
base/internal/infra/dependency/integration/item_persistence.go  # three-way ItemsStore branch
base/internal/integration/persistence/memory/*, base/pkg/memorystore/store.go,
base/internal/infra/dependency/database/memory_store.go          # gate: ItemsStore=memory
blocks/sql/internal/integration/persistence/item.go, model/item.go,
blocks/sql/test/integration/{steps/given_db_steps, steps/then_db_steps, features/items/items_persistence.feature}
                                                # gate: ItemsStore=sql (SQL items only when SQL is primary);
                                                # mock/db.go, test.dbs and Set<Title>Db stay on .Databases
renderer databaseContext.Primary                # now "first of Instances": a SQL instance behind a DynamoDB
                                                # primary is secondary (migrations/<name>, migrate-up-<name>)
base/test/integration/steps/step_definitions_test.go # dynamodbs map, reset, setters, ItemsStore branches
base/.env.example, base/README.md, base/docker-compose.yml, base/Makefile, base/go.mod, base/import-allowlist.txt
blocks/api/.../health (route, controller, dto, dependency, feature)  # .Databases → .Instances
claude/root/CLAUDE.md, claude/skills/core/replacing-a-client.md      # route/list DynamoDB skills and getters
modules/** + modules/corrections.json           # regenerated by make templates-gomod
.claude/skills/dynamodb.md, .claude/skills/mock-dynamodb.md          # make sync-skills
```

**Structure Decision**: single Go project (initializr) plus embedded templates. Work order follows CLAUDE.md:
Tests (red) → Domain → Integration·Out (renderer) → Templates (by inner block: Domain → Application → Integration·Out
→ Infrastructure → Packages → Tests) → Build (lockfiles) → Tests (green).

## Requirement → BDD lock

| Requirement | initializr feature (scenario tag) | Generated-repo feature |
|---|---|---|
| FR-001 | `catalog/catalog.feature` `@catalog_instances_dynamodb` | — |
| FR-002, FR-003 | `generate/generate_dynamodb.feature` `@dynamodb_named`, `@dynamodb_mixed_sql`, `@dynamodb_errors` | — |
| FR-004, FR-005, FR-006 | `generate_dynamodb.feature` `@dynamodb_getter`, `@dynamodb_config` | — |
| FR-007–FR-011, FR-013 | `generate_dynamodb.feature` `@dynamodb_layout`; gate | `features/items/items_dynamodb.feature` |
| FR-012 | `generate_dynamodb.feature` `@dynamodb_contract_unchanged` | existing `items_crud.feature` passes unchanged |
| FR-014 | `generate_dynamodb.feature` `@dynamodb_health` | `features/health/health.feature` |
| FR-015–FR-017 | `generate_dynamodb.feature` `@dynamodb_fake`; gate (`deadcode`, BDD) | `items_dynamodb.feature`, `health.feature` |
| FR-018–FR-020 | `generate_dynamodb.feature` `@dynamodb_skills`; `workspace/skill_drift.feature` (existing) | — |
| FR-021 | `golden_output.feature` (existing, unchanged); `generate_vendor_neutrality.feature` (+ example); `@dynamodb_scope_guard` | — |
| FR-022 | `gate/generated_repo_gate.feature` (+ examples) | whole suite |

## Complexity Tracking

No constitution violation to justify.

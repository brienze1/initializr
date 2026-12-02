# Tasks: Catalog, CLI, docs — replaceable clients, import boundaries, vendor neutrality

**Input**: Design documents from `specs/INIT-015-catalog-docs/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: BDD-first is mandatory in this repo (CLAUDE.md): every story's scenarios are written and proven red before
its implementation.

## Format: `[ID] [P?] [Story] Description`

## Phase 1: Setup

- [x] T001 Fetch `origin/main`, confirm INIT-014's PR (#10) is merged, rebase `init-015` onto it, and run `make build` and `make bdd-fast` to record the green baseline
- [x] T002 Generate the reference repos with the merged binary into the scratchpad (default; `--auth none`; `--server gin`; each integration alone incl. otel; `--entrypoint api,worker --with rabbitmq`; everything) for use by later tasks

---

## Phase 2: Foundational (blocking)

- [x] T003 Create the vendor fixture `test/integration/testdata/vendor_terms.json` per `contracts/vendor-terms.md` (terms + the five exemptions)
- [x] T004 Add the generic step `^no file under "([^"]*)" should contain a term of the fixture "([^"]*)" not allowed by "([^"]*)"$` in new `test/integration/steps/then_terms_steps_test.go`, registered from `test/integration/steps/step_definitions_test.go`

**Checkpoint**: the scan step exists; the vendor scenarios can be run (red).

---

## Phase 3: User Story 1 — replace a client by editing only the infrastructure (P1) 🎯 MVP

**Goal**: `replacing-a-client.md` per selection + the seam proof.
**Independent test**: `@replacing_a_client` (fast) and `@seam` (`@gate_full`).

### Tests (red first)

- [x] T005 [P] [US1] Write `test/integration/features/generate/generate_replacing_a_client.feature` (`@replacing_a_client`): default (jwt + middleware + HTTP client sections, no database/cache/broker/tracer section), `--auth none` (no token-validation section), `--with mysql:orders,mysql:catalog` (two database sections naming `GetOrdersDb`/`GetCatalogDb` and `*gorm.DB`), `--with redis` (`GetRedis`, `SetRedis`), `--with sqs` (`GetSqs`), `--with rabbitmq` (`GetRabbitmq`, messaging setters), `--with otel` (`GetTracerProvider`, `SetTracerProvider`); every case asserts the import rule sentence and `import-allowlist.txt` are present
- [x] T006 [P] [US1] Write `test/integration/features/gate/seam.feature` (`@all @seam @gate_full`, outline over fiber/gin) per plan "Seam test"
- [x] T007 [US1] Run `make bdd-fast TAG=@replacing_a_client` and prove red

### Implementation

- [x] T008 [US1] Create `templates/go/claude/skills/core/replacing-a-client.md.tmpl` per `contracts/generated-seams.md` (sections gated by `has`, `option "auth"`, `range .Databases`)
- [x] T009 [US1] Add `.claude/skills/replacing-a-client.md` to the Infrastructure row and the skills list of `templates/go/claude/root/CLAUDE.md.tmpl`
- [x] T010 [US1] Create the seam replacement files under `test/integration/testdata/seam/fiber/` and `test/integration/testdata/seam/gin/`: `internal/infra/dependency/database/main_db.go`, `internal/infra/dependency/database/rabbitmq.go`, `internal/infra/dependency/messaging/rabbitmq_item_events.go`, `internal/infra/dependency/telemetry/tracer_provider.go`, `internal/infra/dependency/server/router.go`, `internal/infra/server/middleware/header_check.go` — each starting from the T002 `--with postgres,rabbitmq,otel` output of that server and altered per plan
- [x] T011 [US1] Run `make bdd-fast TAG=@replacing_a_client` and `make bdd TAG=@seam` green; report any deviation from the plan's seam files to the supervisor

---

## Phase 4: User Story 2 — the gate rejects layer-boundary violations (P1)

**Goal**: per-selection allowlist + `make check-imports` in `make validate`.
**Independent test**: `@import_boundary` (allowlist content, fast) and `@import_boundary_violation` (`@gate_full`).

### Tests (red first)

- [x] T012 [US2] Write `test/integration/features/generate/generate_import_boundary.feature`: (a) `@import_boundary` allowlist content per selection (default has uuid, validator, jwx and no gorm; `--auth none` has no jwx; `--with postgres` adds `integration gorm.io/gorm`; `--with otel,sqs` adds `integration go.opentelemetry.io/otel`; `--with otel` alone does not), the Makefile's `validate` calls `check-imports`, `scripts/check-imports.awk` exists; (b) `@import_boundary_violation @gate_full` outline over the five violation kinds — generate, `make check-imports` exits 0, write the violating file with "the file … exists with content", `make check-imports` exits non-zero and stdout names the package and import; plus the allowlist-extension case (third-party import in integration fails, add the line, passes)
- [x] T013 [US2] Run `make bdd-fast TAG=@import_boundary` and prove red

### Implementation

- [x] T014 [US2] Create `templates/go/base/import-allowlist.txt.tmpl` (header + rows per `contracts/generated-seams.md`)
- [x] T015 [US2] Create `templates/go/base/scripts/check-imports.awk.tmpl` implementing data-model "Boundary rule" and the output format of `contracts/generated-seams.md`
- [x] T016 [US2] Add `check-imports` to `.PHONY` and `validate` (after `vet`) in `templates/go/base/Makefile.tmpl`
- [x] T017 [US2] Document the allowlist and `make check-imports` in `templates/go/base/README.md.tmpl` and the build table of `templates/go/claude/root/CLAUDE.md.tmpl`
- [x] T018 [US2] Add the rule "the inner layers' third-party imports are listed in `import-allowlist.txt` and enforced by `make check-imports`" to the Dependency Rule section of `templates/go/claude/skills/core/architecture.md`
- [x] T019 [US2] Run every T002 reference repo's `make check-imports` (green) and `make bdd TAG=@import_boundary_violation` green

---

## Phase 5: User Story 3 — no vendor names leak (P1)

**Goal**: neutral core skills; the fixture scan passes on every scanned selection.
**Independent test**: `@vendor_neutrality`.

### Tests (red first)

- [x] T020 [US3] Write `test/integration/features/generate/generate_vendor_neutrality.feature` (`@all @vendor_neutrality`): outline over the selections in spec Clarifications (default, `--auth none`, `--server gin`, postgres, mysql, redis, sqs, http-client, rabbitmq, otel, `--entrypoint api,worker --with rabbitmq`, everything) with the matching token list; a scope-guard row proving a selected term IS found (`--with redis` repo contains "Redis" in `.claude/skills/pkg-redis.md`)
- [x] T021 [US3] Run `make bdd-fast TAG=@vendor_neutrality` and prove red (default row lists the R4 mentions)

### Implementation (one skill block at a time; rules unchanged, examples neutral)

- [x] T022 [US3] Neutralise `templates/go/claude/skills/core/{architecture,dependency-injection,properties}.md`; move removed vendor examples into `templates/go/claude/skills/blocks/{redis/pkg-redis,sqs/pkg-aws,sql/models,rabbitmq/pkg-rabbitmq}.md` where they are not already covered
- [x] T023 [US3] Neutralise `templates/go/claude/skills/core/{persistence,adapters,entities,pkg-errs,pkg-lifecycle,pkg-logger,pkg-generic,naming-conventions}.md`
- [x] T024 [US3] Neutralise `templates/go/claude/skills/core/{bdd-testing,bdd-step-definitions,bdd-feature-files,mock-generic,testing-setup,unit-testing}.md`; move vendor mock detail into `templates/go/claude/skills/blocks/{redis/mock-redis,sqs/mock-sqs,sql/mock-database,rabbitmq/mock-broker}.md`
- [x] T025 [US3] Neutralise `templates/go/claude/skills/blocks/api/{controllers,dtos,error-handler,webservices,mock-api,pkg-http}.md` and drop the other framework from `templates/go/claude/skills/options/server/{fiber,gin}/rest-router.md`
- [x] T026 [US3] Remove the Redis example from `templates/shared/claude/skills/speckit-specify/SKILL.md.tmpl` and the PostgreSQL example from the shared `.specify/templates/plan-template.md`, and neutralise any remaining hit the scan reports in `templates/go/claude/commands/*.md.tmpl`, `templates/go/claude/root/CLAUDE.md.tmpl`, `templates/go/base/**` (CLAUDE.md "Only the outermost boundary is faked" list stays per selection)
- [x] T027 [US3] Run `make sync-skills`, then `make bdd-fast TAG=@vendor_neutrality` and `TAG=@skill_drift` green

---

## Phase 6: User Story 4 — catalog and dry run (P2)

- [x] T028 [P] [US4] Extend `test/integration/features/catalog/catalog.feature` (`@catalog_text`): header matches `ID\s+KIND\s+STATUS\s+REQUIRES\s+DESCRIPTION`, the worker row matches `worker\s+entrypoint\s+available\s+api\s`, the api row shows `-`
- [x] T029 [P] [US4] Extend `test/integration/features/generate/generate_dry_run.feature` (`@dry_run_every_block`): dry run with `--entrypoint api,worker --with postgres,mysql:b,redis,sqs,http-client,rabbitmq,otel` equals the real run's `result.created`
- [x] T030 [US4] Prove red (`make bdd-fast TAG=@catalog_text`), then add the REQUIRES column in `internal/infra/server/cli/presenter.go` `catalogText` (Infrastructure block skills); `make sort-imports`; green

---

## Phase 7: User Story 5 — accurate docs and example (P2)

- [x] T031 [US5] Write `test/integration/features/generate/generate_docs.feature` (`@generated_docs`): CLAUDE.md auth wording (jwt vs none), compose row with `--with rabbitmq`, `make check-imports` row; items_crud.feature exact Background block for jwt, jwt+http-client, none+http-client, and none (no Background, `Feature: Item CRUD` + one blank line + `  @items_create`)
- [x] T032 [US5] Prove red, then fix `templates/go/blocks/api/test/integration/features/items/items_crud.feature.tmpl` trim markers and the auth/compose wording in `templates/go/claude/root/CLAUDE.md.tmpl`; green
- [x] T033 [US5] Update initializr `README.md`: every available block (postgres, mysql, redis, sqs, http-client, rabbitmq, otel; worker entrypoint), named instances `<block>:<name>`, `--db-schema`, `--auth`, `--server`, `--entrypoint api,worker`, the generated `make check-imports`/`replacing-a-client.md`, and the gate counts read from `generated_repo_gate.feature` (`@gate` rows / `@gate_full` rows + seam + violation scenarios)

---

## Phase 8: Polish & cross-cutting

- [x] T034 Regenerate the golden on purpose: `new go --name orders --module github.com/acme/orders` into a temp dir, rewrite `test/integration/testdata/golden/default.files` and `default.sha256` (go.mod/go.sum excluded), and record the changed paths for the PR body; `make bdd-fast TAG=@golden` green
- [x] T035 Run `make templates-gomod`; expected outcome: no lockfile diff (this feature adds no import to any template)
- [ ] T036 Run `make validate`, `make bdd`, `make gate-full` green
- [x] T037 Run `/refactor-diff` until clean
- [ ] T038 Open the PR (body lists the golden's changed files and says the golden was regenerated on purpose), merge only on green CI (validate + gate-full)

---

## Dependencies & Execution Order

- T001 gates everything that touches templates (INIT-014 must be merged). Red feature files (T005, T006, T012, T020, T028, T029, T031) can be written before INIT-014 merges, against the contracts.
- Phase 2 → Phase 5 (scan step needed). US1 depends on US2's allowlist existing for its "points at the allowlist" assertion only in content (independent files).
- T034 (golden) after US1–US3 and US5 (all change default output).
- T036–T038 last.

## Parallel Opportunities

- T005, T006, T012, T020, T028, T029, T031 — different feature files.
- T022–T026 touch disjoint skill files but must be followed by one `make sync-skills` (T027).

## Implementation Strategy

MVP = US1 + US2 (the seam and its guard). Then US3 (largest diff, mechanical), US4/US5, golden, gates.

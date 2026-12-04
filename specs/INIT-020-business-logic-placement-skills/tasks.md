---

description: "Task list for INIT-020: skills that keep business logic out of persistence"
---

# Tasks: Skills that keep business logic out of persistence

**Input**: Design documents from `specs/INIT-020-business-logic-placement-skills/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md),
[contracts/skill-text.md](contracts/skill-text.md), [quickstart.md](quickstart.md)

**Tests**: MANDATORY (constitution IV, BDD-first). Each story starts with Godog scenarios that are proven red before the
skill text or code changes. The phrases asserted are exactly those in
[contracts/skill-text.md](contracts/skill-text.md).

**Wording source**: the user-level skills `~/.claude-bl/skills/{persistence,entities,pkg-logger,architecture,refactor-loop}.md`
(2026-12-04 version), rewritten so they name no vendor and use the template's numbering
([research.md](research.md) R2, R3). Any skill text written by these tasks MUST NOT contain a term from
`test/integration/testdata/vendor_terms.json` unless the file belongs to the `sql` block.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependencies)
- **[Story]**: US1–US5 from spec.md

---

## Phase 1: Setup

- [ ] T001 Work on branch `init-020`, which this spec created from a freshly fetched `origin/main`. Run `make bdd-fast` as the baseline: it must be green before any change.

---

## Phase 2: Foundational

No foundational work. Every story uses existing generic steps (`the file "…" should (not) contain "…"`, `no file
under "…" should match "…"`, `{{repo}}` expansion). Two new feature files are created by the stories that own them.

---

## Phase 3: User Story 1 — The persistence skill names every shape (Priority: P1) 🎯 MVP

**Goal**: the shipped `persistence.md` and the SQL `models.md` carry the five shapes, the entity-changes-itself GOOD
pattern, no operation vocabulary, lock-then-save, Rule 13 (inline), no scopes, a locking-clause allowance and the
extended checklist (FR-001…FR-008, FR-013).

**Independent Test**: `make bdd TAG=@business_logic_persistence_skill` and `make bdd TAG=@business_logic_models_skill`
are green, and `make bdd TAG=@vendor_neutrality` stays green.

### Tests (red first)

- [ ] T002 [US1] Create `test/integration/features/workspace/workspace_business_logic_rules.feature` (feature tags `@all @workspace @business_logic_rules`). Add scenario `@business_logic_persistence_skill`: generate the default repository into `out` and assert every MUST / MUST NOT phrase listed for `out/.claude/skills/persistence.md` in contracts/skill-text.md.
- [ ] T003 [US1] In the same feature file, add scenario `@business_logic_models_skill`: generate `--with postgres --dir sql` and assert the `sql/.claude/skills/models.md` phrases from contracts/skill-text.md. Add scenario `@business_logic_scope_guard`: in a default repository the file `out/.claude/skills/models.md` does not exist and `out/.claude/skills/persistence.md` does not contain `clause.Locking`.
- [ ] T004 [US1] Run `make bdd TAG=@business_logic_persistence_skill` and `make bdd TAG=@business_logic_models_skill`, and record that both are red. `@business_logic_scope_guard` is green already, because it guards against a regression.

### Implementation

- [ ] T005 [US1] Edit `templates/go/claude/skills/core/persistence.md` Anti-Pattern 3. Replace the single example with:
  - "Business logic hides in persistence in five shapes": BAD 1–4 from the user-level text, rewritten with `p.db.WithContext(ctx)` / `conn(ctx, p.db)` and without `.Error` or `*gorm.DB`, and BAD 5 (the `ActionTransition` / `NewActionChanges` / `Transition` method example);
  - the GOOD example: the entity `FailAsStuck(at) bool` mutates itself; the service `InTransaction` → `FindByIdForUpdate` → `Update`; persistence `Update` written as `conn(ctx, p.db).Select("*").Omit("created_at").Updates(model.NewOrder(order))` with inline log maps;
  - the bullet list ("The entity changes itself.", "No operation vocabulary below the domain.", "Atomic changes lock, then save.", "Bulk changes too.", "Queries take plain filter values", "never after the business event … and never `Transition`");
  - one sentence saying that `conn(ctx, p.db)` returns the transaction carried in the context, or the client, and that the database block's `models.md` shows how it is built.
- [ ] T006 [US1] In the same file:
  - In Rule 10, delete the bullet "Reusable conditions are builder scopes (functions that take and return the builder), not shared SQL fragments."
  - In Rule 11, replace `FOR UPDATE SKIP LOCKED` with `SKIP LOCKED`/`NOWAIT` lock hints in the forbidden list, and add: "A row lock goes through the query builder's locking clause (see the database block's `models.md`); the in-memory substitute ignores it."
  - Make the skill's own examples obey Rule 13: in Rule 8's example and in Example 4 (persistence with caching), delete the `cacheKey :=` variables and write `fmt.Sprintf("user:%d", userId)` / `fmt.Sprintf("config:%s", key)` at each `Get`/`Put` use.
  - Add `### Rule 13: Queries and Log Fields Are Written Inline (FORBIDDEN: named fragments)` after Rule 12. Base it on user-level Rule 11, extend the list to "SQL conditions, column names, expressions, lock strengths, table aliases, cache key prefixes, stored marker values and log field maps", keep "not even when the same condition appears in several methods", and keep the BAD/GOOD examples without naming a vendor (`p.db.WithContext(ctx)…`, no `.Error`).
- [ ] T007 [US1] In the same file's Quick Reference Checklist:
  - Change "No business logic — …" to "(all five shapes of Anti-Pattern 3)".
  - Add "Every write receives entities and stores them — no transition/changes structs, no operation enums, no `New<Entity>Changes` builders; the entity changed itself before the call".
  - Add "Finds take plain filter values chosen above persistence".
  - Add "Methods are named after the data operation, not the business event".
  - Add "Queries, cache keys and log field maps are written inline (Rule 13)".
- [ ] T008 [US1] Edit `templates/go/claude/skills/blocks/sql/models.md`:
  - Delete the `Scopes()` bullet and the "GOOD — GORM scopes for reusable conditions" `ActiveScope` example.
  - Add a "Models convert only" subsection: `NewX(entity)` / `ToEntity()`, no `New<Entity>Changes`, and timestamp columns tagged `autoCreateTime:false` / `autoUpdateTime:false` so the entity's `timeutils.Now()` wins, because GORM stamps `UpdatedAt` by convention otherwise.
  - Add a "Transactions and locking reads" subsection (research R6): a `Transaction` adapter with `InTransaction(ctx, fn)` implemented with `db.Transaction`, the `*gorm.DB` transaction stored in the context, a `conn(ctx, db)` helper used by every persistence method, the locking read `conn(ctx, p.db).Clauses(clause.Locking{Strength: "UPDATE"})` written inline, a note that in-memory SQLite ignores it, and the rule that the adapter and helper are added only when a use case needs an atomic change.
  - Add `Clauses()` (locking only) to the allowed-methods list.
- [ ] T009 [US1] Run `make bdd TAG=@business_logic_persistence_skill`, `make bdd TAG=@business_logic_models_skill`, `make bdd TAG=@business_logic_scope_guard` and `make bdd TAG=@vendor_neutrality`, and verify all are green.

**Checkpoint**: US1 is deliverable on its own (after `make sync-skills`, T030).

---

## Phase 4: User Story 2 — Entities change themselves (Priority: P1)

**Goal**: entities Rule 5 and Anti-Pattern 2 (FR-009).

**Independent Test**: `make bdd TAG=@business_logic_entities_skill` is green.

- [ ] T010 [US2] In `test/integration/features/workspace/workspace_business_logic_rules.feature`, add scenario `@business_logic_entities_skill` asserting the `out/.claude/skills/entities.md` phrases from contracts/skill-text.md. Run it and verify it is red.
- [ ] T011 [US2] Edit `templates/go/claude/skills/core/entities.md` Rule 5:
  - Add the three bullets **State changes**, **Business criteria** and **Atomic decisions** (user-level wording, "the **service** calls on rows it loaded `ForUpdate` inside `InTransaction`").
  - Add the paragraph "An entity is anemic when **any layer** — service, use case **or persistence** — decides its states, criteria or transitions … grep the entity's status enums and fields in `internal/integration/persistence/` and `internal/application/`."
  - Rewrite the "Pure value objects are allowed" paragraph: it covers only a value that no layer ever transitions, classifies or filters by a business rule, and keeps the `make check-dead-code` sentence.
  - In Anti-Pattern 2, change the comment to "All logic leaks into OrderService — or into orderPersistence as an Updates map or a WHERE — instead of living on the entity".
- [ ] T012 [US2] Run `make bdd TAG=@business_logic_entities_skill` and `make bdd TAG=@vendor_neutrality`, and verify both are green.

---

## Phase 5: User Story 3 — Logging and architecture principles (Priority: P2)

**Goal**: the logger key rule (FR-010) and architecture principles 12 and 13 (FR-011).

**Independent Test**: `make bdd TAG=@business_logic_logger_skill` and `make bdd TAG=@business_logic_architecture_skill`
are green.

- [ ] T013 [US3] In `test/integration/features/workspace/workspace_business_logic_rules.feature`, add scenarios `@business_logic_logger_skill` and `@business_logic_architecture_skill` (phrases from contracts/skill-text.md). Run them and verify they are red.
- [ ] T014 [P] [US3] Edit `templates/go/claude/skills/core/pkg-logger.md` Key Rules. Add: "**Field maps are written inline in the call** — `logger.Info(ctx, "Started", map[string]any{"id": id})`. Never build a variable only to log it (`input := map[string]any{...}; logger.Info(ctx, "Started", input)`): it adds a line and a name and says nothing. Passing a value the code already has (`request`, `metadata`) is fine."
- [ ] T015 [P] [US3] Edit `templates/go/claude/skills/core/architecture.md` Key Architecture Principles:
  - Change principle 1 to "Never put business logic in services, use cases or persistence."
  - Add `### 12. Every Line Earns Its Place — Inline Single-Use Names`, scoped per research R4. It forbids a constant, variable or helper whose only job is to name a query/store fragment, column, lock, alias or log field map, or a single-use intermediate result. It allows names fixed by an external protocol or configuration (API version, header, content type, timeout, TTL), and refers to persistence Rule 13 and the pkg-logger Key Rules.
  - Add `### 13. Port Behaviour, Never Copy Legacy Code` (user-level principle 14 wording, without the "CMA" example name).
- [ ] T016 [US3] Run `make bdd TAG=@business_logic_logger_skill` and `make bdd TAG=@business_logic_architecture_skill`, and verify both are green.

---

## Phase 6: User Story 4 — `/refactor-diff` cross-layer pass (Priority: P2)

**Goal**: the mandatory cross-layer pass in the shipped command and in initializr's own command (FR-012, FR-016).

**Independent Test**: `make bdd TAG=@business_logic_refactor_diff` and `make bdd TAG=@business_logic_refactor_diff_repo`
are green.

- [ ] T017 [US4] In `test/integration/features/workspace/workspace_business_logic_rules.feature`, add scenario `@business_logic_refactor_diff`, which checks `out/.claude/commands/refactor-diff.md`, and scenario `@business_logic_refactor_diff_repo`, which checks `{{repo}}/.claude/commands/refactor-diff.md` without generating anything. Assert the phrases from contracts/skill-text.md in both. Run them and verify they are red.
- [ ] T018 [US4] Edit `templates/go/claude/commands/refactor-diff.md.tmpl` (design decision R7):
  - Insert `## Step 5 — Cross-layer pass (mandatory, once per run)` after Step 4. It opens with "The per-file scan cannot see logic that sits in the wrong layer. Run these checks over the whole scope and record every result in the report, even when it finds nothing:".
  - The six numbered checks are **Writes**, **Criteria**, **Transactions**, **Thin entities**, **Inline** and **Legacy shapes**, worded from the user-level `refactor-loop.md` §3a. Their references point to persistence Anti-Pattern 3 BAD 5, entities Rule 5, persistence Rule 13 and architecture principles 12 and 13.
  - Fixes found by the pass follow Step 4's fix/test cycle and the diff-scope boundary.
  - Renumber "Verify and loop" to Step 6 (re-run Step 4 **and** Step 5) and "Final gate and report" to Step 7.
  - Add the report bullet "cross-layer pass results — each of the six checks with its findings or "none"".
- [ ] T019 [US4] Apply the identical Step 5, renumbering and report bullet to `.claude/commands/refactor-diff.md`, keeping its existing Step 2 exclusion of template payloads unchanged.
- [ ] T020 [US4] Run `make bdd TAG=@business_logic_refactor_diff` and `make bdd TAG=@business_logic_refactor_diff_repo`, and verify both are green.

---

## Phase 7: User Story 5 — Shipped code complies (Priority: P2)

**Goal**: shipped Go payloads follow Rule 13, the logger rule and the generic-write rule (FR-014).

**Independent Test**: `make bdd TAG=@persistence_compliance` is green, and the SQL gate combinations pass, including the
new generated `@persistence_update` scenario.

### Tests (red first)

- [ ] T021 [US5] Create `test/integration/features/generate/generate_persistence_compliance.feature` (feature tags `@all @persistence_compliance`) with one scenario per row of the "Shipped code" table in contracts/skill-text.md:
  - `@persistence_compliance_http_client` (default repository, `out`);
  - `@persistence_compliance_memory_cache` (`--with redis --dir cache`);
  - `@persistence_compliance_sql_cache` (`--with postgres,redis --dir sqlcache`);
  - `@persistence_compliance_sql_update` (`--with postgres --dir sql`: item.go and model/item.go);
  - `@persistence_compliance_job_lock` (`--entrypoint api,worker --with redis --dir worker`).

  Use `should not contain "…"` for the quote-free MUST NOT phrases, and the docstring step `the file "…" should contain the text` for the MUST phrases that contain double quotes (contracts/skill-text.md).
- [ ] T022 [US5] Add scenario `@persistence_update` (verbatim from contracts/skill-text.md "Generated repository behaviour") to `templates/go/blocks/sql/test/integration/features/items/items_persistence.feature.tmpl`, after `@persistence_read`.
- [ ] T023 [US5] Run `make bdd TAG=@persistence_compliance` and verify it is red. Run the generated suite of a `--with postgres` repository (`initializr new go … --with postgres` into a scratch directory, then `make setup && make bdd` inside it) and verify `@persistence_update` is red. The `GET` returns the wall-clock `updated_at`, not the advanced mock clock.

### Implementation (Integration·Out block, then Packages block)

- [ ] T024 [P] [US5] Edit `templates/go/blocks/sql/internal/integration/persistence/model/item.go.tmpl`: set the `CreatedAt` tag to `gorm:"column:created_at;autoCreateTime:false"` and the `UpdatedAt` tag to `gorm:"column:updated_at;autoUpdateTime:false"`.
- [ ] T025 [US5] Edit `templates/go/blocks/sql/internal/integration/persistence/item.go.tmpl`:
  - Delete the redis-only `const itemCachePrefix = "item:"` block and write `"item:"+id` / `"item:"+item.Id` at its three uses (cache `Get`, `Put`, `evict`).
  - Replace `Update`'s `Updates(map[string]any{…})` with `Model(&model.Item{}).Where("id = ?", item.Id).Select("*").Omit("created_at").Updates(model.NewItem(item))`, and drop the now-unused `itemModel` variable.
- [ ] T026 [P] [US5] Edit `templates/go/base/internal/integration/persistence/memory/item.go.tmpl`: delete the redis-only `const itemCachePrefix` block and write `"item:"+id` at its three uses.
- [ ] T027 [P] [US5] Edit `templates/go/blocks/worker/internal/integration/persistence/job_lock.go.tmpl`: delete the `const (jobLockPrefix, jobLockValue)` block and call `j.redis.PutIfAbsent(ctx, "jobs:lock:"+job, "locked", ttl)`.
- [ ] T028 [P] [US5] Edit `templates/go/blocks/api/pkg/http/client.go.tmpl`: delete `request := map[string]any{…}` and pass `map[string]any{"method": req.Method, "url": req.URL.String(), "headers": maskHeaders(req.Header)}` inline in each of the three log calls (`Error` ×2, `Debug` ×1).
- [ ] T029 [US5] Run `make bdd TAG=@persistence_compliance` and verify it is green. Then run `make bdd` (the `@gate`: postgres, mysql, redis, and postgres+redis+sqs+http-client, which run the generated `@persistence_update` and the cache variants) and verify it is green.

---

## Phase 8: Polish & cross-cutting

- [ ] T030 Run `make sync-skills` to copy the five changed skills into `.claude/skills/` (`persistence.md`, `entities.md`, `pkg-logger.md`, `architecture.md`, `models.md`), then run `make bdd TAG=@skill_drift` and verify it is green.
- [ ] T031 Regenerate `test/integration/testdata/golden/default.sha256` from a default generation (`new go --name orders --module github.com/acme/orders --dir out`, checksums of every file except `go.mod`/`go.sum`, sorted as the existing file is).
  - Verify that exactly six lines changed: `.claude/commands/refactor-diff.md`, `.claude/skills/{architecture,entities,persistence,pkg-logger}.md` and `pkg/http/client.go`.
  - Verify that `default.files` is unchanged.
  - Run `make bdd TAG=@golden` and verify it is green.
- [ ] T032 Run `make sort-imports` (no Go import changes are expected, because the templates only lose constants), then `make bdd-fast`, and verify the full suite is green.
- [ ] T033 Run `make gate-full` and verify it is green. It covers worker+redis (`job_lock.go`), gin, and multi-database SQL combinations.
- [ ] T034 Run `make validate` and verify it is green.
- [ ] T035 Self-review against the CLAUDE.md review checklist and contracts/skill-text.md. Check three things:
  - No core skill names a vendor.
  - Every rule number referenced across files matches: Rule 13, principles 12/13, AP3 BAD 5.
  - The persistence skill's examples obey the skill's own Rule 13: no named fragments and no log-only variables in any GOOD example.

---

## Dependencies & Execution Order

- T001 comes before everything else.
- Every story's test task comes before its implementation, which comes before its green run.
- US1 (T002–T009) and US2 (T010–T012) are independent. Both edit only Markdown.
- US3 (T013–T016) and US4 (T017–T020) are independent of each other and of US1/US2. US4's check wording references
  rule numbers fixed in research R3, so it does not wait for US1.
- US5 (T021–T029) is independent of the skill text.
- All test tasks append to the same `workspace_business_logic_rules.feature`, so they run sequentially.
- T030 (sync) needs US1–US3 done. T031 (golden) needs US1, US2, US3, US4 (the template command) and US5 (T028) done.
- T032–T035 come last, in order.

## Parallel Opportunities

- T014 ∥ T015 (different skill files).
- T024 ∥ T026 ∥ T027 ∥ T028 (different template files). T025 follows T024 only for review convenience; they touch
  different files.
- Story phases US1–US5 can be implemented by different sessions, except that the shared feature file serializes their
  test-writing tasks.

## Implementation Strategy

1. MVP = US1 (the persistence skill and the SQL models skill), synced (T030 for those two files) and with its golden
   lines updated. This alone closes the main hole the issue reports.
2. Then US2 (entities), US3 (logger and architecture), US4 (refactor-diff) and US5 (shipped code). Each one is green
   on its own.
3. Finish with sync, golden, gate-full and validate (T030–T035).

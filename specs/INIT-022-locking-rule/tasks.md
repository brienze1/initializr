---

description: "Task list for INIT-022: shipped skills gain a row-locking rule"
---

# Tasks: Shipped skills gain a row-locking rule

**Input**: Design documents from `specs/INIT-022-locking-rule/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md),
[contracts/skill-text.md](contracts/skill-text.md), [contracts/lock-first-check.md](contracts/lock-first-check.md),
[quickstart.md](quickstart.md)

**Tests**: MANDATORY (constitution IV, BDD-first). Each story starts with Godog scenarios proven red before the text
or template changes. The phrases asserted are exactly those in [contracts/skill-text.md](contracts/skill-text.md);
the shipped check's behaviour is [contracts/lock-first-check.md](contracts/lock-first-check.md).

**Vendor rule**: any text written in a core skill, command, `CLAUDE.md.tmpl`, `README.md.tmpl` or the shipped test
MUST NOT contain a term from `test/integration/testdata/vendor_terms.json`; only `blocks/sql/models.md` may name
GORM, MySQL and PostgreSQL.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependencies)
- **[Story]**: US1–US5 from spec.md

---

## Phase 1: Setup

- [ ] T001 Work on branch `init-022` (created by this spec from a freshly fetched `origin/main`). Run `make bdd-fast` as the baseline; it must be green before any change.

---

## Phase 2: Foundational

- [ ] T002 Create `test/integration/features/workspace/workspace_locking_rules.feature` with the header `#language: en`, `#utf-8`, feature tags `@all @workspace @locking_rules`, title `Shipped skills carry the row-locking rule`. No new step definitions: every scenario uses the existing generic steps (`I run initializr with args`, `the exit code should be`, `the file "…" should (not) contain "…"`, `the file "…" should contain the text`, `the file "…" should exist`, `the path "…" should not exist`, `{{repo}}` expansion).

---

## Phase 3: User Story 1 — The persistence skill carries a complete locking rule (Priority: P1) 🎯 MVP

**Goal**: `persistence.md` has Rule 14 with its seven parts, the `JobLock` line, BAD/GOOD blocks, the rewritten
Rule 11 bullet, Anti-Pattern 3 and checklist (FR-001…FR-011).

**Independent Test**: `make bdd TAG=@locking_persistence_skill`, `@locking_scope_guard` and
`@business_logic_persistence_skill` are green.

### Tests (red first)

- [ ] T003 [US1] In `test/integration/features/workspace/workspace_locking_rules.feature` add scenario `@locking_persistence_skill`: generate the default repository into `out` and assert every MUST / MUST NOT phrase of contracts/skill-text.md section 1.1 against `out/.claude/skills/persistence.md`.
- [ ] T004 [US1] In the same file add scenario `@locking_scope_guard`: in the default repository `out/.claude/skills/models.md` does not exist and `out/.claude/skills/persistence.md` does not contain `clause.Locking`.
- [ ] T005 [US1] Run `make bdd TAG=@locking_persistence_skill` and record it red. `@locking_scope_guard` is green already — it guards against a regression.

### Implementation

- [ ] T006 [US1] In `templates/go/claude/skills/core/persistence.md` insert `### Rule 14: Locking — One Port, Lock First, Rows by Primary Key or Exact Index` after Rule 13 and before `## Code Examples`, with the seven bold-led parts, the example `Lock` interface with doc comments, the BAD block (a `FindByIdForUpdate` find, a find before the lock, a lock by `LIKE` with a subquery, a lock on another service's table) and the GOOD lock-first transaction, and the closing `JobLock` line — wording per contracts/skill-text.md 1.1, vendor-neutral ("the query builder's locking clause").
- [ ] T007 [US1] In the same file replace the Rule 11 lock bullet per contracts/skill-text.md 1.2.
- [ ] T008 [US1] In the same file rewrite Anti-Pattern 3 per contracts/skill-text.md 1.3: GOOD service example with `s.lock.Orders(ctx, id)` then `s.findOrder.FindById(ctx, id)`; the `conn` paragraph ending "how `lock.go` takes the row lock"; bullets `**Atomic changes lock, then save.**` and `**Bulk changes too.**` through the `Lock` port; naming bullet without `FindByIdForUpdate`.
- [ ] T009 [US1] In the same file add the checklist locks line after "Methods are named after the data operation…" per contracts/skill-text.md 1.4.
- [ ] T010 [US1] Run `make sync-skills`, then `make bdd TAG=@locking_persistence_skill`, `make bdd TAG=@business_logic_rules` and `make bdd TAG=@vendor_neutrality`; all green.

---

## Phase 4: User Story 2 — The SQL models skill shows the lock port per dialect (Priority: P1)

**Goal**: FR-012, FR-013.

**Independent Test**: `make bdd TAG=@locking_models_skill` and `@business_logic_models_skill` green.

### Tests (red first)

- [ ] T011 [US2] In `test/integration/features/workspace/workspace_locking_rules.feature` add `Scenario Outline` `@locking_models_skill` with Examples `| db | dir |` = `postgres | pg` and `mysql | my`: generate `--with <db> --dir <dir>` and assert contracts/skill-text.md section 2 MUST / MUST NOT phrases against `<dir>/.claude/skills/models.md`; assert `Strength: "UPDATE"` with the docstring step `the file "<dir>/.claude/skills/models.md" should contain the text`.
- [ ] T012 [US2] Run `make bdd TAG=@locking_models_skill` and record it red.

### Implementation

- [ ] T013 [US2] In `templates/go/claude/skills/blocks/sql/models.md` change the `Clauses()` bullet, rename the section to `### Transactions and row locks (only when a use case needs an atomic change)`, rewrite its intro, replace "The locking read" with the `**The row lock**` bullet and the `lockPersistence` example (by primary key and by exact index key), and add the `**Your database's locking skill**` bullet — per contracts/skill-text.md section 2. Create `templates/go/claude/skills/blocks/mysql/locking-mysql.md` and `templates/go/claude/skills/blocks/postgres/locking-postgres.md` per section 2b, list them in `templates/go/catalog.json` and in the Integration·Out row of `templates/go/claude/root/CLAUDE.md.tmpl`; add `@locking_dialect_skill`, `@locking_dialect_scope_guard` and the `@template_block_skills` rows (red first). Keep the `InTransaction` / `conn` code block byte-identical.
- [ ] T014 [US2] Run `make sync-skills`, then `make bdd TAG=@locking_models_skill`, `make bdd TAG=@business_logic_models_skill` and `make bdd TAG=@vendor_neutrality`; all green.

---

## Phase 5: User Story 5 — Every generated repository enforces lock-first (Priority: P1)

**Goal**: FR-020 — the shipped static check.

**Independent Test**: `make bdd TAG=@locking_check_shipped` and `make bdd TAG=@lock_first_gate` green; the
`@gate` combinations stay green.

### Tests (red first)

- [ ] T015 [US5] In `test/integration/features/workspace/workspace_locking_rules.feature` add `Scenario Outline` `@locking_check_shipped` with Examples `--entrypoint api`, `--with postgres`, `--entrypoint api,worker --with rabbitmq`: generate into `out` and assert `the file "out/test/unit/application/lock_first_test.go" should exist` and that it contains `package application_test` and `func TestLockFirstDetector(` and does not contain `gorm` or `clause.Locking`.
- [ ] T016 [US5] Create `test/integration/features/gate/lock_first_gate.feature` (tags `@all @gate @lock_first_gate`) with the five scenarios of contracts/lock-first-check.md "End-to-end behaviour": each generates the default repository into `repo`, writes the scenario's service file (none in the fresh-repository scenario) with `the file "repo/internal/application/service/<name>.go" exists with content`, runs `I run "go test ./test/unit/application/ -count=1" in "repo"` and asserts the exit code (0 or non-zero via `the exit code should be 1`) and the stdout phrases (`cancel_order.go`, `lock after another statement in InTransaction`, `lock outside InTransaction`).
- [ ] T017 [US5] Run `make bdd TAG=@locking_check_shipped` and `make bdd TAG=@lock_first_gate`; record both red.

### Implementation

- [ ] T018 [US5] Create `templates/go/base/test/unit/application/lock_first_test.go.tmpl` per contracts/lock-first-check.md: `package application_test`, stdlib imports only, `TestLockFirst` walking `../../../internal/application`, `TestLockFirstDetector` with the seven cases (contracts/lock-first-check.md), helper `lockViolations(fset *token.FileSet, file *ast.File) []string` and predicates, messages `lock after another statement in InTransaction` / `lock outside InTransaction` prefixed `<file>:<line>: `. No `[[` anywhere; no comments inside functions (`comments.md`).
- [ ] T019 [US5] Generate a default repository, run `make setup && make validate && git status --porcelain` in it: `make validate` changes nothing and passes (goimports, golines 150, betteralign, vet, deadcode, coverage); fix the template until it does.
- [ ] T020 [US5] Run `make bdd TAG=@locking_check_shipped`, `make bdd TAG=@lock_first_gate`, `make bdd TAG=@vendor_neutrality`; all green.

---

## Phase 6: User Story 3 — Entities, comments and unit-testing skills agree (Priority: P2)

**Goal**: FR-014, FR-015, FR-016 and the R11 cascades.

**Independent Test**: `make bdd TAG=@locking_entities_skill`, `@locking_comments_skill`, `@locking_unit_testing_skill`,
`@business_logic_entities_skill` green.

### Tests (red first)

- [ ] T021 [P] [US3] In `test/integration/features/workspace/workspace_locking_rules.feature` add scenarios `@locking_entities_skill` (contracts/skill-text.md 3), `@locking_comments_skill` (section 4) and `@locking_unit_testing_skill` (sections 5 and 6: `out/.claude/skills/unit-testing.md`, `out/.claude/skills/bdd-testing.md`, `out/CLAUDE.md`, `out/README.md`) against the default repository `out`.
- [ ] T022 [US3] Run `make bdd TAG=@locking_entities_skill`, `@locking_comments_skill`, `@locking_unit_testing_skill`; record red.

### Implementation

- [ ] T023 [P] [US3] Edit the "Atomic decisions" bullet of Rule 5 in `templates/go/claude/skills/core/entities.md` per contracts/skill-text.md 3.
- [ ] T024 [P] [US3] Add the `Lock` port method case to Rule 2 "When to add a Go doc comment" in `templates/go/claude/skills/core/comments.md` per contracts/skill-text.md 4.
- [ ] T025 [P] [US3] Edit `templates/go/claude/skills/core/unit-testing.md` (Rule 1 title and list, Rule 2 tree, Rule 4, checklist) per contracts/skill-text.md 5.
- [ ] T026 [P] [US3] Edit line 9 of `templates/go/claude/skills/core/bdd-testing.md`, line 25 of `templates/go/claude/root/CLAUDE.md.tmpl` and line 135 of `templates/go/base/README.md.tmpl` per contracts/skill-text.md 6.
- [ ] T027 [US3] Run `make sync-skills`, then the three `@locking_*_skill` tags from T022 plus `make bdd TAG=@business_logic_entities_skill` and `make bdd TAG=@vendor_neutrality`; all green.

---

## Phase 7: User Story 4 — `/refactor-diff` checks locks across layers (Priority: P2)

**Goal**: FR-017.

**Independent Test**: `make bdd TAG=@locking_refactor_diff`, `@locking_refactor_diff_repo`,
`@business_logic_refactor_diff`, `@business_logic_refactor_diff_repo` green.

### Tests (red first)

- [ ] T028 [US4] In `test/integration/features/workspace/workspace_locking_rules.feature` add scenario `@locking_refactor_diff` (default repository, `out/.claude/commands/refactor-diff.md`) and scenario `@locking_refactor_diff_repo` (`{{repo}}/.claude/commands/refactor-diff.md`), each asserting the MUST / MUST NOT phrases of contracts/skill-text.md 7.
- [ ] T029 [US4] Run `make bdd TAG=@locking_refactor_diff` and `make bdd TAG=@locking_refactor_diff_repo`; record red.

### Implementation

- [ ] T030 [P] [US4] In `templates/go/claude/commands/refactor-diff.md.tmpl` rewrite check 3, add check 7 **Locks**, and change Step 7 to "each of the seven Step 5 checks" per contracts/skill-text.md 7.
- [ ] T031 [P] [US4] Make the same three edits in `.claude/commands/refactor-diff.md` (initializr's copy; keep its existing extra exclusion sentence in Step 2).
- [ ] T032 [US4] Run the four refactor-diff tags listed under Independent Test; all green.

---

## Phase 8: Polish & Cross-Cutting

- [ ] T033 Regenerate `test/integration/testdata/golden/default.sha256` and `test/integration/testdata/golden/default.files` from a default `new go --name orders --module github.com/acme/orders` (the commands in `test/integration/features/generate/golden_output.feature`); the diff must touch only the edited skills/commands, `CLAUDE.md`, `README.md` and the new `test/unit/application/lock_first_test.go`.
- [ ] T034 Run `make sync-skills` once more and `git diff --exit-code .claude/skills` after it (no drift); run `make bdd TAG=@skill_drift` and `make bdd TAG=@golden`.
- [ ] T035 Run `grep -rnE 'ForUpdate' templates/ .claude/` and confirm every hit is inside a BAD example, a prohibition, or a refactor-diff check that forbids it.
- [ ] T036 Run `make sort-imports`, `make bdd-fast`, `make bdd` (includes `@gate` and `@lock_first_gate`), `make gate-full` and `make validate`; all green.
- [ ] T037 Self-review every changed file against the review checklist in `CLAUDE.md` and contracts/skill-text.md; tick the completed tasks in this file.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → stories. US1 (Phase 3) first: its Rule 14 text is what US3/US4 reference.
- US2 (Phase 4) and US5 (Phase 5) depend only on Phase 2.
- US3 (Phase 6) and US4 (Phase 7) after US1.
- Phase 8 after all stories (golden data must reflect every change).

## Parallel Opportunities

- T021 scenarios can be written while T023–T026 are split across files ([P]).
- T030 and T031 touch different files ([P]).
- US2 and US5 can run in parallel with each other after US1.

## Implementation Strategy

MVP = US1 (Rule 14 in the persistence skill). Then US2 + US5 (the database how-to and the enforcing test), then US3 +
US4 (consistency and review), then golden data and the full gates. Each story ends green, so the branch is shippable
after any story.

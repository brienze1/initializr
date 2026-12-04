# Implementation Plan: Shipped skills gain a row-locking rule

**Branch**: `init-022` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-022-locking-rule/spec.md`

## Summary

Add "Rule 14: Locking" to the shipped core persistence skill (one `usecase.Lock` port implemented only in
`persistence/lock.go`, lock first, rows known by criteria, lock only against a named competing writer, rows by PK or
exact index, `FOR UPDATE` only, no cross-service locks, BDD cannot prove locks) and cascade it through every shipped
text that today prescribes `…ForUpdate` finds: persistence Anti-Pattern 3 and checklist, the SQL block's `models.md`
(the locking clause moves into `lock.go`), new per-database skills `locking-mysql.md` / `locking-postgres.md` (dialect note), `entities.md` Rule 5, `comments.md`
Rule 2, `unit-testing.md`, `bdd-testing.md`, the generated `CLAUDE.md` and `README.md`, and both `refactor-diff`
commands (check 3 rewritten, new check 7 **Locks**). Ship one new Go file in every generated repository:
`test/unit/application/lock_first_test.go`, a static `go/ast` check that fails when a transaction that locks does
not lock first, or when a lock is called outside a transaction. Then sync `.claude/skills/`, regenerate the golden
checksums, and lock everything with BDD scenarios.

## Technical Context

**Language/Version**: Go (version from `go.mod`; generated repos use the same toolchain)

**Primary Dependencies**: none new. The shipped test uses only the standard library (`go/ast`, `go/parser`,
`go/token`, `io/fs`, `path/filepath`, `strings`, `testing`). initializr's BDD harness: godog.

**Storage**: N/A (skill text; the rule is about SQL databases in generated repos)

**Testing**: godog BDD in `test/integration/` (`make bdd`, `make bdd-fast`, `@gate`); the shipped test runs under the
generated repo's `make unit` / `make tests`

**Target Platform**: macOS/Linux CLI; generated repos build anywhere Go does

**Project Type**: CLI code generator (templates + embedded skills)

**Performance Goals**: N/A — the shipped test parses only `internal/application/` (milliseconds)

**Constraints**: core skills stay vendor-neutral (no `clause.Locking` outside the SQL block — existing
`@business_logic_scope_guard`); the shipped test names no database vendor or client (`@vendor_neutrality_selection`);
the template is a `.go.tmpl` rendered with `[[ ]]` delimiters, so its Go source must contain no `[[`; it must be stable
under the generated `make validate` (goimports, golines 150, betteralign, vet, deadcode `-test`) and format with
`go/format`; golden `default.sha256` and `default.files` change on purpose.

**Scale/Scope**: 10 template/skill files edited, 1 template file added, 1 repo command edited, synced skills, 2 golden
files, 2 feature files.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Agent-first CLI** — no CLI behaviour changes; generation stays offline and prompt-free.
- [x] **II. Green on arrival** — the new test file ships in every combination; the `@gate` / `@gate_full` scenarios
  already run `make validate` and `make unit` in each, so they cover it. A new `@gate` scenario proves the test turns
  red on a violating service.
- [x] **III. Architecture skills** — the new file lives in the generated repo's Tests block (`test/unit/application/`);
  the rule itself places the lock port in application (`usecase.Lock`) and its implementation in integration
  (`persistence/lock.go`), per `architecture.md` and `adapters.md` Rule 3. Work is ordered by block (Templates map to
  the block of the path inside the template; skills/commands are documentation).
- [x] **IV. BDD-first** — feature files listed below; red before green. initializr itself adds no unit test. The
  generated repo's unit-test exception is a static source check, not a test of a service with mocks; it is recorded
  in the generated `unit-testing.md` (owner decision, spec Clarifications). Scope of principle IV: unlike principle
  III ("initializr itself and every Go template"), IV names no templates, and "Technology & Distribution
  Constraints" fixes generated repos to "the stack fixed by the Go skill set" — so generated repos' test rules come
  from their shipped skills, which this feature amends consistently (`unit-testing.md`, `bdd-testing.md`,
  `CLAUDE.md.tmpl`, `README.md.tmpl`). initializr itself adds no unit test.
- [x] **V. Only what was selected** — core text stays vendor-neutral; `clause.Locking` lives only in the SQL block's
  `models.md` and each dialect note only in its own database's `locking-<db>.md`; the shipped test is vendor-neutral and applies to every repo (any repo can add a
  database later). Skill drift check intact via `make sync-skills`.
- [x] **VI. No secrets** — text only; no credentials.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-022-locking-rule/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── skill-text.md        # the exact text each shipped skill/command must carry
│   └── lock-first-check.md  # behaviour of the shipped lock_first_test.go
├── checklists/
└── tasks.md
```

### Source Code (repository root)

```text
templates/go/
├── claude/skills/core/
│   ├── persistence.md          ← Rule 14: Locking; Anti-Pattern 3 GOOD + bullets; Rule 11 lock bullet; checklist
│   ├── entities.md             ← Rule 5 "Atomic decisions" → locked through the Lock port
│   ├── comments.md             ← Rule 2 → Lock method doc comment is allowed
│   ├── unit-testing.md         ← Rule 1/2/4 + checklist → the lock-first static check exception
│   └── bdd-testing.md          ← line 9 → "domain logic, pkg/ helpers and the lock-first check"
├── claude/skills/blocks/sql/
│   └── models.md               ← "Transactions and row locks": lock.go examples, FOR UPDATE only, → locking-<db>.md
├── claude/skills/blocks/mysql/locking-mysql.md        ← NEW: InnoDB isolation, EXPLAIN, gap-lock remedy
├── claude/skills/blocks/postgres/locking-postgres.md  ← NEW: READ COMMITTED, EXPLAIN, parent-row remedy
├── catalog.json                ← mysql/postgres `skills` list their locking skill
├── claude/commands/
│   └── refactor-diff.md.tmpl   ← check 3 via Lock port; new check 7 Locks; report lists seven checks
├── claude/root/CLAUDE.md.tmpl  ← test/unit/ line mentions the lock-first check
├── base/README.md.tmpl         ← `make unit` line mentions the lock-first check
└── base/test/unit/application/
    └── lock_first_test.go.tmpl ← NEW: static lock-first check (stdlib only)

.claude/commands/refactor-diff.md   ← same check 3 / check 7 edits (initializr's own copy)
.claude/skills/*.md                 ← `make sync-skills`
test/integration/testdata/golden/default.sha256, default.files  ← regenerated
test/integration/features/workspace/workspace_locking_rules.feature   ← NEW (skill/command text, file presence)
test/integration/features/gate/lock_first_gate.feature               ← NEW, @gate (the shipped test goes red/green)
```

**Structure Decision**: all changes are template payloads, synced skill copies, initializr's own refactor-diff command,
golden data and BDD features. No `internal/`, `cmd/` or `pkg/` code of initializr changes.

### Block order (CLAUDE.md "Skills — work in blocks")

1. **Tests** (BDD-first): write both feature files, prove red.
2. **Templates → Tests block** (`templates/go/base/test/unit/application/lock_first_test.go.tmpl`): load
   `unit-testing.md` (generated repo's view) + `comments.md` + `naming-conventions.md`.
3. **Templates → documentation** (skills, commands, `CLAUDE.md.tmpl`, `README.md.tmpl`): text edits per
   `contracts/skill-text.md`.
4. **initializr's `.claude/commands/refactor-diff.md`**, then `make sync-skills`.
5. **Golden data**: regenerate from `new go --name orders --module github.com/acme/orders`.
6. **Tests**: `make bdd-fast`, `make bdd` (incl. `@gate`), `make gate-full`, `make validate`.

### Feature files (what `/create-tests` writes)

`test/integration/features/workspace/workspace_locking_rules.feature` — `@all @workspace @locking_rules`:

| Tag | Locks |
|---|---|
| `@locking_persistence_skill` | FR-001…FR-008, FR-010, FR-011 — Rule 14 heading and its seven parts, `FOR SHARE` forbidden, `JobLock` line, AP3 GOOD `s.lock.Orders(ctx, id)`, checklist locks line, no `FindByIdForUpdate(ctx` recommended |
| `@locking_scope_guard` | FR-009 — default repo: no `models.md`, persistence.md has no `clause.Locking` (existing guard kept) |
| `@locking_models_skill` (Outline: postgres, mysql) | FR-012 — `lock.go`, `clause.Locking{Strength: "UPDATE"}`, pointer to `locking-<database>.md`, no `ForUpdate`, `InTransaction` how-to kept |
| `@locking_dialect_skill` (Outline: mysql, postgres) + `@locking_dialect_scope_guard` | FR-013 — own locking skill with isolation + remedy, no other database's file, `CLAUDE.md` row; none without a database. Plus `@template_block_skills` rows in `generate/template_integrity.feature` |
| `@locking_entities_skill` | FR-014 |
| `@locking_comments_skill` | FR-015 |
| `@locking_unit_testing_skill` | FR-016 + cascades (bdd-testing.md, CLAUDE.md, README.md) |
| `@locking_refactor_diff` (Outline over 7 checks) | FR-017 — shipped command has check 7 **Locks**, check 3 says `Lock` port, "seven" in report |
| `@locking_refactor_diff_repo` | FR-017 — initializr's own command, same |
| `@locking_check_shipped` (Outline: `--entrypoint api`, `--with postgres`, `--entrypoint api,worker --with rabbitmq`) | FR-020 — `test/unit/application/lock_first_test.go` exists, has `package application_test` and `func TestLockFirstDetector(`, names no client (`gorm`, `clause.Locking`) |

`test/integration/features/gate/lock_first_gate.feature` — `@all @gate @lock_first_gate` (runs Go in the generated
repo, so it is gate-tagged like the other generated-repo builds):

| Scenario | Locks |
|---|---|
| fresh repo: `go test ./test/unit/application/` exits 0 | FR-020 (vacuous + detector cases) |
| add a service whose transaction finds before it locks → exits non-zero, output names the file and "lock after another statement" | FR-020 |
| add a lock call outside `InTransaction` → non-zero, "lock outside InTransaction" | FR-020 |
| add a transaction body passed as a method value whose method locks → non-zero, "lock outside InTransaction" | FR-020 |
| add a service that locks first (two leading locks) → exits 0 | FR-020 |

Existing scenarios kept green: `@business_logic_*` (their asserted strings stay — "Atomic changes lock, then save.",
`clause.Locking`, `InTransaction` in models.md), `@skill_drift`, `@golden_default`, `@vendor_neutrality_selection`,
`@gate`, `@gate_full`.

## Complexity Tracking

No constitution violation. The generated-repo unit-test exception is an owner decision recorded in the spec and
confined to the generated repo's `unit-testing.md`.

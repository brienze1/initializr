# Requirements Quality Checklist: shipped locking rule and lock-first check

**Purpose**: Unit tests for the requirements of INIT-022 — are the locking rule, its cascades and the shipped check
specified completely, clearly, consistently and testably?
**Created**: 2026-12-04
**Feature**: [spec.md](../spec.md) · [plan.md](../plan.md) · [contracts/skill-text.md](../contracts/skill-text.md) ·
[contracts/lock-first-check.md](../contracts/lock-first-check.md)
**Depth**: standard · **Audience**: PR reviewer

## Requirement Completeness

- [x] CHK001 Are all seven parts the issue lists (one port, lock first, criteria rows, real race only, rows not tables, no cross-service, BDD cannot prove) each required by a dedicated FR? [Completeness, Spec §FR-001–FR-007] — one FR each, plus contract §1.1 parts 1–7.
- [x] CHK002 Is every shipped place that currently prescribes `…ForUpdate` enumerated for change? [Completeness, research R1] — the grep over `templates/` returns exactly persistence.md (Rule 11, AP3, naming bullet), models.md, entities.md and refactor-diff; FR-010, FR-012, FR-014, FR-017 cover each, T035 re-greps.
- [x] CHK003 Are the port's location, adapter, implementation, constructor and service field name all specified? [Completeness, Spec §FR-001, research R3, data-model] — `usecase.Lock`, `adapter.LockPersistence`, `lockPersistence` in `persistence/lock.go`, `NewLockPersistence`, field `lock`.
- [x] CHK004 Is a `Lock` method's signature and its behaviour when no row matches specified? [Completeness, research R4, contract §1.1 part 1] — returns only `error`; no rows is not an error, the following plain find reports it.
- [x] CHK005 Are the BAD shapes from the reported service required as examples (hidden `…ForUpdate`, find before lock, non-exact scan, cross-service lock)? [Completeness, Spec §US1 AS1, contract §1.1] — required in the Rule 14 BAD block (T006).
- [x] CHK006 Are all neighbouring texts that would contradict the rule (entities Rule 5, comments Rule 2, unit-testing, bdd-testing, generated CLAUDE.md and README) required to change? [Completeness, Spec §FR-014–FR-016] — FR-016 extended after analyze finding I1.
- [x] CHK007 Is initializr's own `refactor-diff` copy in scope alongside the shipped one? [Completeness, Spec §FR-017, Clarifications] — yes, by INIT-020 precedent and its `_repo` scenario.
- [x] CHK008 Are skill sync and golden regeneration required, so drift and golden scenarios stay meaningful? [Completeness, Spec §FR-018] — T010/T014/T027/T034 sync, T033 golden.

## Requirement Clarity

- [x] CHK009 Is "exact index" defined precisely enough to judge a `WHERE`? [Clarity, contract §1.1 part 5] — every column of a unique or composite index, equality only; ranges, `LIKE`, joins, subqueries and one-column filters forbidden.
- [x] CHK010 Is "lock first" defined unambiguously for transactions taking several locks? [Clarity, Spec §FR-002, Edge Cases, contract lock-first-check] — all lock calls form the leading run of top-level statements.
- [x] CHK011 Is it specified what counts as a "lock call" and a "transaction body" for the shipped check? [Clarity, contract lock-first-check §Definitions] — `x.lock.Method(...)` and a `FuncLit` argument of a call to a method named `InTransaction`.
- [x] CHK012 Is "names its competing writer" given a concrete, reviewable form? [Clarity, Spec §FR-004, Clarifications] — a one-line Go doc comment on each `Lock` method; `EXPLAIN` output goes in the PR description.
- [x] CHK013 Is the allowed lock strength stated without ambiguity? [Clarity, Spec §FR-005, Clarifications] — `FOR UPDATE` only; `FOR SHARE` forbidden (owner decision).
- [x] CHK014 Is the "single-writer path" exemption precise about what it removes? [Clarity, Spec §FR-004] — no lock and no transaction.
- [x] CHK015 Is the `JobLock` boundary stated so an agent cannot fold it into `Lock`? [Clarity, Spec §FR-008, research R9] — one closing line in Rule 14.

## Requirement Consistency

- [x] CHK016 Do the persistence checklist line (FR-011), refactor-diff check 7 (FR-017) and Rule 14 list the same conditions? [Consistency, contract §1.4, §7] — all five: in `lock.go`, first statement, writer named, PK or exact index (`FOR UPDATE`), no `…ForUpdate` find.
- [x] CHK017 Is the Anti-Pattern 3 GOOD example consistent with Rule 14 (lock, then plain find, then entity change, then save)? [Consistency, contract §1.3] — `s.lock.Orders(ctx, id)` → `FindById` → `FailAsStuck` → `Update`.
- [x] CHK018 Do the existing INIT-020 scenario phrases survive the rewrite? [Consistency, plan "Existing scenarios kept green"] — "Atomic changes lock, then save.", `UpdateAll`, `clause.Locking` and `InTransaction` in models.md are kept; the contract changes the bullet body only.
- [x] CHK019 Does the unit-test exception agree across unit-testing.md, bdd-testing.md, CLAUDE.md.tmpl, README.md.tmpl and the constitution? [Consistency, Spec §FR-016, plan Constitution IV] — one named exception everywhere; constitution IV scope reasoning recorded in the plan.
- [x] CHK020 Is the "transaction adapter stays as it is" statement consistent with what exists? [Consistency, Clarifications, research R10] — no template ships `transaction.go`; the models.md `InTransaction`/`conn` block stays byte-identical (T013).
- [x] CHK021 Are terms used consistently (Lock port, `lock.go`, lock-first check, exact index) across spec, plan, data-model, contracts and tasks? [Consistency] — checked during the analyze run; no drift remained after fixes I2/I3.

## Vendor Neutrality & Dialect Correctness

- [x] CHK022 Is the core skill text required to stay free of the client's locking clause name? [Spec §FR-009, research R2] — enforced by the existing `@business_logic_scope_guard` and the new `@locking_scope_guard`.
- [x] CHK023 Is the shipped test required to name no database vendor or client? [Spec §FR-020, plan Constraints] — `@locking_check_shipped` asserts no `gorm`/`clause.Locking`; `@vendor_neutrality_selection` scans every shipped file.
- [x] CHK024 Is the MySQL snapshot statement accurate (first consistent, non-locking read fixes the REPEATABLE READ snapshot, so a locking read first then a plain find sees current data)? [Correctness, contract §2] — the note says "the first plain read fixes the snapshot", which matches InnoDB.
- [x] CHK025 Is the PostgreSQL behaviour stated correctly (READ COMMITTED, no gap locks, exact-index lock does not block inserts) with a working remedy? [Correctness, Spec §FR-013] — parent row locked by PK by both the inserting and the deciding path, in `locking-postgres.md`.
- [x] CHK026 Does the core rule point to the database block for the missed-insert remedy instead of stating InnoDB behaviour as universal? [Consistency, Spec §FR-003, contract §1.1 part 3] — yes ("use the remedy in your database's locking skill (`locking-<database>.md`)").
- [x] CHK047 Does each dialect note ship only with its own database, so no shipped file names an unselected vendor? [Vendor neutrality, Spec §FR-013, Clarifications] — added during implementation: per-database `locking-<db>.md`, locked by `@locking_dialect_skill`, `@locking_dialect_scope_guard` and `@vendor_neutrality_selection`.

## Concurrency & Data-Integrity Coverage

- [x] CHK027 Is the stale-read hazard that motivates "lock first" explained in the rule itself? [Coverage, Spec §FR-002] — reason required in FR-002 and contract part 2.
- [x] CHK028 Is the "row deleted between reading ids and locking" case covered? [Edge Case, Spec §Edge Cases] — the lock skips it, the find omits it, the entity acts on what it found.
- [x] CHK029 Is the "row inserted between reading ids and locking" case covered with a per-dialect remedy? [Edge Case, Spec §FR-003, FR-013].
- [x] CHK030 Is lock ordering within one lock call specified to avoid self-inflicted deadlocks on overlapping id sets? [Coverage, research R4, contract §2] — `Order("id")` by primary key; a cross-table global lock order stays out of scope (issue decision).
- [x] CHK031 Are outbound calls while holding a lock forbidden broadly (HTTP and publish), not just HTTP? [Coverage, Spec §FR-006] — widened after analyze finding I2.
- [x] CHK032 Is the cross-service lock ban explicit about shared locks too? [Coverage, contract §1.1 part 6] — "not even a shared one"; shared locks are forbidden altogether (FR-005).
- [x] CHK033 Are the explicit out-of-scope items (global lock order, generic deadlock retry) recorded so nobody re-adds them? [Scope, Spec §FR-019, Assumptions].

## Shipped Check: Behaviour & Green on Arrival

- [x] CHK034 Are both violation kinds and their exact messages specified? [Clarity, contract lock-first-check §Violations] — `lock after another statement in InTransaction`, `lock outside InTransaction`, prefixed `<file>:<line>: `.
- [x] CHK035 Is the case of a transaction body passed as a method value or named function decided? [Edge Case, Spec §FR-002, FR-020] — forbidden by Rule 14 part 2; the check reports it as a lock outside a transaction; a detector case covers it (added during this checklist run).
- [x] CHK036 Is it specified how the check avoids being only vacuous in a fresh repository? [Coverage, Spec §FR-020] — `TestLockFirstDetector` runs seven inline cases.
- [x] CHK037 Are the template-rendering hazards for a `.go.tmpl` that contains Go source specified? [Completeness, plan Constraints, research R7] — no `[[` in the source; stable under goimports, golines 150, betteralign, vet, deadcode `-test`; formatted by `go/format`.
- [x] CHK038 Is it specified that the check compiles in every combination (no project imports, walk root always present)? [Completeness, research R7] — stdlib only; base templates always render `internal/application/`.
- [x] CHK039 Are the end-to-end red/green cases measurable with existing steps? [Measurability, contract lock-first-check §End-to-end, research R12] — `the file … exists with content`, `I run "go test ./test/unit/application/ -count=1" in "repo"`, exit code and stdout phrases; no new steps.
- [x] CHK040 Is coverage of every generated combination guaranteed? [Coverage, plan Constitution II] — the existing `@gate`/`@gate_full` outlines run `make validate` and `make unit` in each; T019 and T036.

## Acceptance Criteria Quality

- [x] CHK041 Is every MUST / MUST NOT phrase a literal substring without a double quote, or routed to the docstring step? [Measurability, contract skill-text preamble, §2] — the only quoted phrase (`Strength: "UPDATE"`) uses the docstring step.
- [x] CHK042 Does every FR map to at least one red-first scenario tag? [Traceability, plan feature table, tasks] — FR-001–FR-020 → `@locking_*` / `@lock_first_gate`, existing `@skill_drift` and `@golden` for FR-018.
- [x] CHK043 Are the success criteria countable without reading implementation? [Measurability, Spec §SC-001–SC-004] — counts of parts, checks, files, and named suites passing; SC-005 is the qualitative outcome restated from the issue.

## Dependencies & Assumptions

- [x] CHK044 Is the dependency on INIT-020's text (AP3, Rule 13, the cross-layer pass) identified? [Dependency, Spec Input/Context] — INIT-020 is merged on `origin/main` (`6f3437f`); this spec edits its text in place.
- [x] CHK045 Is the assumption that SQLite in BDD ignores the locking clause backed by existing shipped text? [Assumption, models.md "SQLite has no row locks"] — already stated and exercised since INIT-020; Rule 14 part 7 builds on it.
- [x] CHK046 Is it explicit that the private reference service only informs wording? [Assumption, Spec §Assumptions].

# Skill-Rules Requirements Quality Checklist: Skills that keep business logic out of persistence

**Purpose**: Unit tests for the requirements of rule text shipped to AI agents. The checklist covers six things:

- the forbidden shapes and their GOOD alternatives are complete;
- rule numbers and cross-references are consistent;
- core skills stay vendor-neutral;
- each rule can be tested as an asserted phrase;
- shipped code complies with the new rules;
- generated-repository behaviour is preserved.

**Created**: 2026-12-04

**Feature**: [spec.md](../spec.md) · [plan.md](../plan.md) · [tasks.md](../tasks.md) ·
[contracts/skill-text.md](../contracts/skill-text.md)

**Depth / audience**: standard depth. For the PR reviewer and for `/create-tests`.

## Requirement Completeness

- [x] CHK001 - Does every forbidden shape have both a named BAD example and a stated correct alternative? [Completeness, Spec §FR-001, §FR-002] — Each shape maps to a fix:
  - BAD 1 → an entity predicate;
  - BAD 2 → the entity changes itself;
  - BAD 3 → plain filter values chosen above persistence;
  - BAD 4 → a pure domain function on rows read with a lock;
  - BAD 5 → the entity mutates itself and persistence receives the entity. FR-002 and FR-003 state these; data-model.md has the rule table.
- [x] CHK002 - Is what persistence is still allowed to do stated, and not only what it must not do? [Completeness, Spec §FR-003] — Generic `Create`/`Update`/`UpdateAll` taking entities and writing whole rows, NULLs included; finds with plain filter values; models that only convert. Transparent caching stays (existing Rule 8).
- [x] CHK003 - Are the atomic single-row and bulk multi-row paths both specified? [Completeness, Spec §FR-002, Edge Cases] — Single row: `InTransaction` → `…ForUpdate` → entity change → `Update`. Bulk: lock all matching rows → domain decision → `UpdateAll` of exactly those rows.
- [x] CHK004 - Is the vocabulary banned below the domain enumerated? [Completeness, Spec §FR-004] — `*Transition`/`*Changes` structs, operation enums, `New<Entity>Changes` builders, `Transition` methods, and method names taken from business events.
- [x] CHK005 - Does the spec say where the vendor-specific how-to (transaction carrier, locking clause, automatic timestamps off) lives, given that no transaction code ships? [Completeness, Spec §FR-008, Clarifications] — In the `sql` block's `models.md`, by the user's decision (skill-only). research R6 explains why no code ships: the dead-code check.
- [x] CHK006 - Are requirements stated for initializr's own repository, both its own command and its own Go code? [Completeness, Spec §FR-016, research R4] — The repository's `refactor-diff.md` gets the same pass. Its own Go code needs no change: its constants are protocol or configuration constants, and the grep found no log-only variable (research R4).
- [x] CHK007 - Are the skill's own examples required to obey the rules they introduce? [Completeness, Gap → resolved] — Yes. Analyze found that the persistence Rule 8 example and Example 4 use `cacheKey :=`. Task T006 inlines them, the contract adds MUST NOT `cacheKey :=`, and T035 self-reviews every GOOD example.

## Requirement Clarity

- [x] CHK008 - Is "plain filter values" defined concretely? [Clarity, Spec §FR-003] — "ids, statuses, time bounds chosen above persistence" (data-model.md "Plain filters"; persistence AP3 bullet in T005).
- [x] CHK009 - Is the scope of Rule 13 enumerated, including the "it repeats" case? [Clarity, Spec §FR-005] — SQL conditions, columns, expressions, lock strengths, aliases, cache/store key prefixes, stored marker values and log maps, "even when the same text repeats". Cache keys were included by the user's decision.
- [x] CHK010 - Is the line between a forbidden name and an allowed protocol or configuration constant drawn explicitly? [Clarity, Spec Clarifications, research R4] — Allowed: API version, header, content type, timeout, TTL, date format, git's `.git`/`origin`. Forbidden: labels for query/store fragments, log maps, and single-use intermediates. User decision: "fragments + intermediates", no retrofit.
- [x] CHK011 - Is the narrowed pure-value-object allowance worded so that it can be applied (not "no rule attached")? [Clarity, Spec §FR-009, research R8] — "only a value that no layer ever transitions, classifies or filters by a business rule", with a mandatory grep of its enums in persistence and application code first.
- [x] CHK012 - Is the "legacy port" principle concrete about what parity means? [Clarity, Spec §FR-011] — Parity is rows, contracts and messages, never function shapes, names, signatures or SQL helpers.

## Requirement Consistency

- [x] CHK013 - Are the rule numbers used identically in every artifact and cross-reference? [Consistency, Spec §FR-005, §FR-011, research R3] — Persistence Rule 13, architecture principles 12 and 13, and AP3 BAD 5 are the same in spec FR-005/FR-011, Edge Cases, research R3/R7, tasks T006/T015/T018 and contracts/skill-text.md. The template's 11 existing principles were confirmed with `grep '^### '`.
- [x] CHK014 - Does the new locking allowance conflict with the existing portable-SQL rule? [Consistency, Spec §FR-008, Edge Cases] — It is resolved by amending Rule 11. The builder's locking clause is allowed and `SKIP LOCKED`/`NOWAIT` stay forbidden. The in-memory substitute drops `clause.Locking`, which was verified in `glebarez/sqlite@v1.11.0/sqlite.go:115`.
- [x] CHK015 - Do the core persistence skill and the SQL models skill describe the transaction carrier the same way? [Consistency, tasks T005, T008] — Both use `conn(ctx, p.db)`, which returns the transaction carried in the context or the client. Core refers to `models.md` for how it is built.
- [x] CHK016 - Does any other shipped skill contradict "the service opens the transaction and saves the entity"? [Consistency] — No. `grep -i transaction` over core `services.md`, `usecases.md`, `adapters.md` and `dependency-injection.md` returns nothing. The pattern is owned by persistence AP3 and `models.md`, and nothing conflicts with it.
- [x] CHK017 - Is the superseded GOOD pattern (Transition/Criteria with a race-guard `WHERE`) absent as GOOD everywhere? [Consistency, Spec Clarifications, SC-002] — The spec, plan, research R1 and tasks present it only as BAD 5. FR-002 states the corrected pattern from the issue's comments.

## Acceptance Criteria Quality (testability)

- [x] CHK018 - Is every FR mapped to at least one asserted phrase, scenario or existing check? [Measurability, contracts/skill-text.md, plan "BDD feature files"] — FR-001…FR-012 and FR-016 are asserted as phrases. FR-013 is covered by `@vendor_neutrality`. FR-014 is covered by file assertions plus the generated `@persistence_update`. FR-015 is covered by `@skill_drift` and `@golden`.
- [x] CHK019 - Can every asserted phrase be expressed with the existing generic steps? [Measurability, Gap → resolved] — The defect was that code phrases contain double quotes, which the `should contain "…"` pattern cannot match. It is fixed: those phrases use the existing docstring step `the file "…" should contain the text` (a substring match). The contract and T021 are updated. No new step definition is needed.
- [x] CHK020 - Is the behavioural claim "timestamps come from the entity's clock" observable, and does it fail when broken? [Measurability, Spec US5 #3, research R5] — `@persistence_update` advances the mock clock by 30m (inside the token lifetime) and compares the `updated_at` from `PUT` with the one from `GET`. It is green today (a behaviour guard) and was proven to go red when the whole-row write lands without `autoUpdateTime:false`, because GORM stamps the wall clock (`callbacks/update.go:279`). `@persistence_compliance_sql_update` is the red test for the change itself.
- [x] CHK021 - Are the success criteria countable? [Measurability, Spec §SC-001…SC-005] — Eight shapes, each forbidden: 100%. Zero scope recommendations, zero log-only variables, zero vendor terms. Drift, golden and gate are pass/fail.

## Scenario & Edge Case Coverage

- [x] CHK022 - Are scope-guard requirements present (nothing leaks into unselected blocks)? [Coverage, plan `@business_logic_scope_guard`, Constitution V] — A default repository has no `models.md`, and the core persistence skill has no `clause.Locking`.
- [x] CHK023 - Are the edge cases about allowed patterns covered so agents do not over-apply the rules? [Edge Case, Spec Edge Cases] — Passing existing values to a log call, repeated conditions still written inline, value objects with no rules, protocol constants, and the locking clause are each stated.
- [x] CHK024 - Does every changed Go payload have a gate combination that builds and tests it? [Coverage, Constitution II, plan Constitution Check] — `client.go`: every `@gate` row (api). sql `item.go`/model: `--with postgres`, `--with mysql`. memory `item.go` with redis: `--with redis`. sql+redis: `--with postgres,redis,sqs,http-client`. `job_lock.go`: `@gate_full` `--entrypoint api,worker --with rabbitmq,http-client,redis` and others (T033).

## Non-Functional / Behaviour Preservation

- [x] CHK025 - Is the semantic change of the SQL `Update` (column map → whole row) bounded so that observable behaviour is preserved? [Non-Functional, research R5] — `Omit("created_at")` keeps the creation time. `Select("*")` writes the same columns the map wrote, plus `id`, which is unchanged. A missing id is still unreachable, because the service calls `FindById` first and returns 404. `Save` was rejected because it upserts.
- [x] CHK026 - Is the golden-output change bounded and deliberate? [Non-Functional, Spec §FR-015, tasks T031] — Exactly six checksum lines (four core skills, `refactor-diff.md`, `pkg/http/client.go`), with `default.files` unchanged. The default memory `item.go` is unchanged because its constants render only with redis.
- [x] CHK027 - Is the dependency/lockfile impact stated? [Non-Functional, plan Technical Context] — No import is added or removed (constants deleted, `model` still used), so no lockfile change. The gate's `go mod tidy` check proves it.
- [x] CHK028 - Is vendor neutrality of the core skills stated as a measurable requirement with an existing check? [Non-Functional, Spec §FR-013, §SC-004] — The `vendor_terms.json` fixture bans GORM/SQLite outside postgres/mysql, and `@vendor_neutrality_selection` enforces it for 12 selections. T009/T012 re-run it.

## Dependencies & Assumptions

- [x] CHK029 - Is the wording source pinned, and is drift from it harmless? [Assumption, Spec Assumptions] — The user-level skills (2026-12-04 version) are the wording source. The definitive acceptance is the phrase contract, so later edits to the user-level files cannot change what this task must ship.
- [x] CHK030 - Are the external facts the design relies on verified, not assumed? [Dependency, research R5, R6] — Both are verified in the module cache: GORM's `UpdatedAt` stamping, and the in-memory SQLite dialector dropping `clause.Locking`. The step-catalog capabilities (docstring step, `{{repo}}` expansion, clock advance, db column assertion) were read in the step files.

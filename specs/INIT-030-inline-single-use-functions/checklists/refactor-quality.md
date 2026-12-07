# Refactor Quality Checklist: Inline single-use functions

**Purpose**: Unit tests for the requirements of INIT-030 — behaviour preservation, detector rule precision, template
combination coverage, skill/text consistency
**Created**: 2026-12-07
**Feature**: [spec.md](../spec.md) · [plan.md](../plan.md) · [contracts/single-use-check.md](../contracts/single-use-check.md)
**Depth**: Standard · **Audience**: PR reviewer · **Focus**: user-supplied (four areas)

## Behaviour Preservation

- [x] CHK001 Is "behaviour must not change" stated as a requirement with an objective proof? [Measurability, Spec §FR-004, §SC-005] — FR-004 names the proofs: every generated repository's `make validate` + BDD suite, every initializr gate, deliberate golden regeneration.
- [x] CHK002 Are requirements defined for inlining a body whose deferred call would otherwise move to the caller's end? [Completeness, Spec §Edge Cases, Clarifications] — user decided no `defer` exception; research R4 fixes the two rewrite forms (explicit release vs. immediately invoked literal) and which function gets which.
- [x] CHK003 Is the panic path covered for bodies inlined from functions with `recover()`? [Coverage, Spec §FR-003(a)] — not applicable: every `recover()` body is exception (a) and stays named (`safeRun`, `safeOutcome`, `recoverPanic`, mock `handled`).
- [x] CHK004 Are HTTP-visible results of the route rewrite pinned (status codes, bodies, middleware order)? [Completeness, Spec §US1 AS4, contracts/route-handlers.md] — contract states they are unchanged; each closure body is the removed method's body.
- [x] CHK005 Is the golden output change bounded to files this feature touches? [Clarity, Spec §FR-004, tasks T057] — FR-004 + T057 require the diff to touch only changed files.
- [x] CHK006 Are CLI outputs, exit codes and JSON of initializr itself required to stay identical after its own inlining? [Completeness, Spec §US5 AS3, plan Constitution I]

## Detector Rule Precision

- [x] CHK007 Is "referenced from exactly one place" defined unambiguously (calls, selectors, value uses; scope; tests included)? [Clarity, contracts/single-use-check.md §References, Spec Clarifications]
- [x] CHK008 Is each exception defined structurally so two implementers produce the same verdicts? [Clarity, contracts §Exceptions (a)–(c)] — (a) operand/`recover`, (b) four concrete shapes, (c) counted statement kinds and threshold.
- [x] CHK009 Are false positives from dynamic dispatch addressed (an unexported method satisfying a package interface)? [Edge Case, contracts §Candidates] — fixed during this checklist: methods named in a package interface are not candidates (spec Edge Cases updated).
- [x] CHK010 Are false negatives from name collisions acknowledged and their direction stated? [Clarity, contracts §References] — collisions only add references, so they can hide but never invent a violation; accepted (standard library only, FR-009).
- [x] CHK011 Is the zero-reference case scoped out explicitly? [Edge Case, contracts §Candidates] — fixed during this checklist: dead code belongs to the existing `check-dead-code` target.
- [x] CHK012 Is the route-handler carve-out from exception (b) explicit, so `Handle(i.x)` can never be exempted as a registration list? [Consistency, Spec §FR-001, contracts §(b)2]
- [x] CHK013 Is the check's relation to the decisions defined (floor, not ceiling)? [Clarity, Spec Clarifications] — it allows a matching function to stay named but never forces it (`stopConsumers`).
- [x] CHK014 Is the violation message format specified and consistent with the scenarios that assert it? [Consistency, contracts §Report, tasks T004/T005] — both use `is called from one place`.
- [x] CHK015 Are the detector's own dependencies constrained? [Non-Functional, Spec §FR-009, §FR-013] — standard library only; no module added.
- [x] CHK016 Is the self-compliance of the check (and of lock-first) required? [Coverage, Spec §Edge Cases, contracts §Self-compliance]
- [x] CHK017 Is the detector's run cost bounded? [Non-Functional, plan Technical Context §Performance] — must finish inside the existing `go test ./test/unit/...` run.

## Template Combination Coverage

- [x] CHK018 Is single-use judged per rendered repository, and is the template behaviour defined for functions whose count varies by combination? [Clarity, Spec §FR-002, Clarifications] — inline-when-single, user decision.
- [x] CHK019 Is every combination-dependent function listed with the selection data that decides inline vs. named? [Completeness, research R2, tasks T018/T019/T024/T026/T027/T030] — `dbConnection`, `postgresDsn`/`mySqlDsn`, `parseDuration`, `serveFunctionUrl`/`isFunctionUrl`, `bind`, `shutdown`, scheduler `stop`, `declareExchange`.
- [x] CHK020 Are the combinations that prove the requirement named, beyond the seven sampled? [Coverage, research intro, plan BDD table] — the 6 `@gate` and the `gate-full` combinations run the check in each repository via `make validate`/`make unit`.
- [x] CHK021 Are both servers and both auth options covered for the route requirement? [Coverage, tasks T002, contracts/route-handlers.md] — route templates are server-neutral; T002 is an outline over fiber and gin; auth affects only middlewares, not handlers.
- [x] CHK022 Is FR-013 (nothing for unselected blocks) traceable to a scenario? [Traceability, tasks T003] — T003 asserts the api-only repository gets no block files from this feature; the check lives in `base/`.
- [x] CHK023 Is the golines/betteralign stability of rewritten templates required? [Non-Functional, plan Constraints, tasks T011] — `git status --porcelain` empty after `make validate`, as the gate already asserts.

## Skill / Text Consistency

- [x] CHK024 Is the exact rule sentence defined once and reused across skills and scenarios? [Consistency, tasks T039/T041/T042, T003] — "…called from exactly one place is written inline at its caller" in architecture, controllers, services, webservices, properties; T003 asserts that substring.
- [x] CHK025 Do the rest-router requirements cover both server variants and every example, with counts? [Completeness, Spec §FR-006, research R6] — fiber 24 and gin 22 hits; Rule 4 text and the "Handlers are named methods" bullet.
- [x] CHK026 Is the dependency-injection skill's status decided rather than left to the implementer? [Clarity, research R6, tasks T045] — verified: it shows no handler; no change.
- [x] CHK027 Is the issue's "refactor-loop §3a" mapped to an existing location? [Ambiguity → resolved, research R6] — the generated refactor command has no §3a; it is Step 5 item 5 "Inline" in `refactor-diff.md.tmpl` and this repo's `.claude/commands/refactor-diff.md`.
- [x] CHK028 Are the docs that list allowed unit tests updated together (unit-testing, bdd-testing, generated CLAUDE.md)? [Consistency, tasks T043]
- [x] CHK029 Is skill drift between templates and `.claude/skills/` guarded? [Consistency, Spec §FR-012, tasks T045] — `make sync-skills` + `@skill_drift`.
- [x] CHK030 Does the spec reconcile this feature with INIT-023's "handlers are named methods" decision? [Conflict → resolved, Spec §Context] — stated as a deliberate reversal of that one choice.

## Dependencies & Assumptions

- [x] CHK031 Is the constitution IV tension resolved for initializr and justified for generated repositories? [Consistency, plan Constitution Check, Complexity Tracking] — initializr adds no unit test (BDD runs the check in a copy); generated repos follow the lock-first precedent.
- [x] CHK032 Is the single source of the check guaranteed (no copy to drift)? [Consistency, Spec §FR-011, research R5]
- [x] CHK033 Are all issue-listed functions accounted for with a decision? [Traceability, research R2 "Issue" marks, Spec Clarifications] — all inlined except exception (a) cases the issue itself names (`recoverPanic`, `safeRun`) plus `maintain`, `run`, `safeOutcome` (goroutine/recover).

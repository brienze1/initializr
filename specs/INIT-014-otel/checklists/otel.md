# otel Requirements Quality Checklist: otel block

**Purpose**: Unit-test the requirements of INIT-014 (generated-code contract, replaceability seam, in-memory BDD,
lockfile cross terms, default-output stability, neutrality) before implementation. Audience: PR reviewer. Depth: standard.
**Created**: 2026-12-02
**Feature**: [spec.md](../spec.md)

## Requirement Completeness

- [x] CHK001 Are all elements of the tracer-provider construction (exporter, resource attributes, propagators, sampler, processor, global registration, shutdown registration) specified? [Completeness, Spec §FR-002] — FR-002 lists each one; R1 names the calls.
- [x] CHK002 Is the test hook's behaviour specified, including what it must not do? [Completeness, Spec §FR-003] — it assigns, publishes the global provider and propagator, and never builds or registers.
- [x] CHK003 Is every instrumentable client in the catalog given an instrumentation requirement? [Coverage, Spec §FR-006–FR-012] — server, each SQL instance, Redis, outbound HTTP, publishers, consumer; SC-001 counts them.
- [x] CHK004 Are the configuration properties fully specified (env name, default, type, fallback)? [Completeness, Spec §FR-005, data-model] — the data-model table gives all five fields.
- [x] CHK005 Is the version-injection mechanism specified end to end (variable, ldflag path, Makefile targets)? [Completeness, Spec §FR-005, research R3]
- [x] CHK006 Are the generated documentation surfaces (`.env.example`, README, skills) listed? [Completeness, Spec §FR-005, FR-019]
- [x] CHK007 Are the BDD additions (recorder, steps, feature, reset point, injection point) all specified? [Completeness, Spec §FR-014–FR-017, research R10]

## Requirement Clarity

- [x] CHK008 Are span names defined precisely enough to assert, including the route-template form and the trailing-slash rule? [Clarity, Spec §FR-006, Clarifications] — `<METHOD> <route template>`, trailing `/` trimmed except root.
- [x] CHK009 Is "untraced health check" defined by exact path? [Clarity, Spec §FR-006] — `/health`.
- [x] CHK010 Are the producer/consumer span names and kinds unambiguous? [Clarity, Spec §FR-011, FR-012, data-model] — `publish <destination>` (producer) and `process <queue>` (consumer).
- [x] CHK011 Are the log field names and formats specified? [Clarity, Spec §FR-013, data-model] — `trace_id` is 32 hex and `span_id` is 16 hex; both are omitted without a valid span.
- [x] CHK012 Is the set of accepted sampler names, and the fallback, explicit? [Clarity, Spec §FR-005] — six names; anything else uses the default.
- [x] CHK013 Is the semantic-convention key for the deployment environment pinned? [Clarity, Spec §FR-002, Assumptions] — `deployment.environment.name`.

## Requirement Consistency

- [x] CHK014 Are the getter's return type and the "standard type" rule of epic #4 consistent? [Consistency, Spec §FR-002, User Story 2] — the getter returns `trace.TracerProvider` from the API.
- [x] CHK015 Do the publish/consume span placements agree with where BDD replaces adapters? [Consistency, Spec Clarifications, Assumptions, research R8] — the spans sit in the item-publisher getter and the worker wiring, outside the `Set…`-replaced adapters.
- [x] CHK016 Are the default-output exceptions consistent across the spec, plan and tasks (exactly 3 files)? [Consistency, Spec §FR-020, SC-004, tasks T035]
- [x] CHK017 Is the `SetHttpClient` scope consistent between the clarification, FR-018 and the US5 acceptance? [Consistency] — every output where the getter renders; absent with `--auth none` and no `http-client`.
- [x] CHK018 Are the step texts identical in the spec, contract and tasks? [Consistency, Spec §FR-015/016, contracts/generated-otel.md]

## Acceptance Criteria Quality

- [x] CHK019 Can the replaceability seam be measured objectively? [Measurability, SC-003, User Story 2 AS1] — import search plus a one-file diff (T024).
- [x] CHK020 Can the cross-term lockfile guarantee be measured? [Measurability, SC-005, contracts/pair-atoms.md] — zero otel cross-term modules in `corrections.json`, and `go mod tidy` is a no-op in the gate rows.
- [x] CHK021 Is "green on arrival" for otel tied to concrete gate rows on both servers? [Measurability, SC-002, tasks T004]
- [x] CHK022 Is span status for server errors specified rather than implied? [Clarity, Spec §FR-006] — added: 5xx marks error, 4xx does not.

## Scenario & Edge Case Coverage

- [x] CHK023 Are combinations without each optional client (no DB, no broker, `--auth none`) addressed? [Coverage, Spec Edge Cases]
- [x] CHK024 Are missing/invalid incoming trace contexts addressed for HTTP and messages? [Edge Case, Spec Edge Cases] — both start a new root.
- [x] CHK025 Is exporter unavailability addressed without failing requests? [Exception Flow, Spec Edge Cases]
- [x] CHK026 Are retries of consumed messages addressed? [Edge Case, Spec Edge Cases] — one span per delivery.
- [x] CHK027 Is the scope guard (no otel ⇒ nothing otel) stated and testable? [Coverage, Spec §FR-020, tasks T003 `@otel_scope_guard`]
- [x] CHK028 Are multiple named DB instances covered? [Coverage, Spec Edge Cases, FR-007]

## Non-Functional Requirements

- [x] CHK029 Is the "in-memory only, no containers or network" constraint explicit for every BDD addition? [NFR, Spec §FR-014, Assumptions]
- [x] CHK030 Is the request-path cost of export bounded (asynchronous batching)? [NFR, Spec §FR-002, plan Performance Goals]
- [x] CHK031 Is shutdown ordering (provider flushed last) specified? [NFR, Spec §FR-004]
- [x] CHK032 Is neutrality measurable for code, skills and docs? [NFR, Spec §FR-022, SC-006, tasks T003 `@otel_skills_neutral`]
- [x] CHK033 Is the lockfile-script runtime growth acknowledged? [NFR, plan Performance Goals] — 2^10 combinations per base plus 36 pair atoms.

## Dependencies & Assumptions

- [x] CHK034 Is the dependency on #8's hooks, and the rebase sequencing, documented? [Dependency, Spec Assumptions, tasks T001 + Dependencies]
- [x] CHK035 Is the dependency on #9's registry signature documented? [Dependency, Spec §FR-002]
- [x] CHK036 Are the excluded signals (metrics, logs export, gRPC, collector service) stated as out of scope? [Assumption, Spec Assumptions]
- [x] CHK037 Is the decision that DB/Redis/outbound spans are not asserted in BDD justified, with an alternative proof named? [Assumption, Spec Assumptions, research R11] — generation scenarios plus gate compilation and runs.

## Ambiguities & Conflicts

- [x] CHK038 Does any requirement conflict with the "default output byte-identical" rule? [Conflict] — resolved by the task owner's Q1 decision; the exceptions are enumerated in FR-020.
- [x] CHK039 Is the pair-atom key format unambiguous for instance options and add-on entrypoints? [Clarity, data-model, contracts/pair-atoms.md] — sorted suffixes, with examples for `postgres.db-schema-owned`, `http-client` and `worker`.
- [x] CHK040 Is it defined whether the catalog JSON output exposes `pairs`? [Clarity, plan Constitution Check I] — it is internal and not in the DTO.

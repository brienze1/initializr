# Extensibility Seam Checklist: Framework-native HTTP middleware and engine hooks

**Purpose**: Requirements-quality review (PR-review depth) of the native HTTP seam — contract, architecture
boundaries, behaviour preservation, error semantics, auth-replacement guidance, test coverage, vendor neutrality.
**Created**: 2026-12-03
**Feature**: [spec.md](../spec.md) · [plan.md](../plan.md) · [contract](../contracts/native-http.md)

Every item was run against the artifacts; the clause after each item says what makes it pass. Items that failed on the
first run were fixed in the artifacts and are marked *(fixed)*.

## Requirement Completeness

- [x] CHK001 - Is the application point (when/where) of each of the five parts specified? [Completeness, Spec §FR-001, §FR-003] — FR-003 steps 2, 3, 5, 6; contract §Order.
- [x] CHK002 - Are absent/nil semantics for the engine hook, the per-route rule and empty lists defined? [Completeness, Spec §Edge Cases] — "Empty seam" edge case; contract "nil `Engine` or `Route` means nothing to apply".
- [x] CHK003 - Is the getter's singleton and setter-assigns-only contract specified? [Completeness, Spec §FR-001] — FR-001; contract §Getter (`sync.Once`, "assigns only, never builds").
- [x] CHK004 - Is the default value of every field specified for both `otel` and non-`otel` generations? [Completeness, Spec §FR-002] — FR-002 (telemetry hook vs no-op function; empty lists; `Route` returns nil).
- [x] CHK005 - Is the position of the internal API-key check relative to native internal handlers specified? [Completeness, Spec §FR-003] — step 5: "the internal API-key check stays after both".
- [x] CHK006 - Are requirements defined for routes that declare no requirement (health, internal)? [Completeness, Spec §Edge Cases] — "Routes with no declared requirement … the per-route rule is not consulted".
- [x] CHK007 - Is the locals → request-context API specified (names, key type, missing-local behaviour)? [Completeness, Spec §FR-007] — FR-007; contract §Locals → request context; data-model (unexported `localsKey`); edge case "Value missing from locals".
- [x] CHK008 - Is the placement rule for the locals middleware relative to the native handler that sets the value documented? [Completeness, Contract §Locals] — "Place it after the native handler that sets the local, wrapped for the framework"; research R5 explains why (native group list runs after the neutral list).

## Requirement Clarity

- [x] CHK009 - Is "a response already written" defined objectively for each server? [Clarity, Spec §FR-004] — contract §Neutral context addition: gin `Writer.Written()`, fiber non-empty body; research R4.
- [x] CHK010 - Is "behaves exactly as before" made measurable? [Measurability, Spec §SC-002, §SC-004] — 100 % of pre-existing generated scenarios unchanged; golden diff limited to the enumerated files.
- [x] CHK011 - Are the "seam-related" golden changes enumerated rather than left to judgement? [Clarity, Spec §US2 AS3] — US2 scenario 3 lists them; T031 lists the five new files.
- [x] CHK012 - Is the order of several handlers inside one list specified? [Clarity, Contract §Order] *(fixed)* — added "Within each list, handlers run in slice order" to the contract and FR-012.
- [x] CHK013 - Is the struct's location stated unambiguously given the issue placed it in the getter file? [Clarity, Spec §FR-001] — FR-001 now states the type lives in `internal/infra/server/router/native_http.go` and why (import cycle, research R1).

## Requirement Consistency

- [x] CHK014 - Is the six-step order identical across FR-003, the contract, the plan and the skill task? [Consistency] — FR-003 = contract §Order = plan Summary = T028 ("the six steps of contracts/native-http.md").
- [x] CHK015 - Do FR-002 and the `otel` generate scenario agree on where telemetry is installed? [Consistency, Spec §FR-002] — both say the getter (`http_native.go`), not `router.go` (T004).
- [x] CHK016 - Are the seam test's allowed paths consistent across FR-011, T007 and quickstart? [Consistency] — all use `:!internal/infra/dependency` only.
- [x] CHK017 - Is the default `Engine` described consistently (no-op function vs absent)? [Consistency, Spec §FR-002] — fixed during analyze: spec, contract, research R2 and T018 all say no-op function; the router still tolerates nil.

## Architecture Boundaries

- [x] CHK018 - Is the framework-type boundary stated as a rule with its enforcement scope? [Completeness, Spec §FR-008] — FR-008: only `internal/infra/server/**` and `internal/infra/dependency/server/**`; `make check-imports` enforces the inner layers.
- [x] CHK019 - Is the new `Written()` method on an integration adapter interface justified as framework-free? [Clarity, Data model] — data-model row and research R4: a `bool`, implemented in infra contexts.
- [x] CHK020 - Is "no plugin system, registry or reflection" stated measurably? [Measurability, Spec §FR-009] — FR-009 + T003 asserts no `reflect` in the new files.

## Error Handling & No-Overwrite Semantics

- [x] CHK021 - Are requirements defined for errors raised *without* a written response, inside and outside groups? [Coverage, Spec §Edge Cases] — edge case + contract: inside groups mapped by the error handler (unknown → 500 `UNK-00500`), outside groups the existing fallback.
- [x] CHK022 - Is logging of an error whose response was already written specified? [Completeness, Contract §Native handler rules] — "the error is still logged by the neutral error handler"; research R4 step 2.
- [x] CHK023 - Are both the in-group and the out-of-group no-overwrite paths covered by a scenario on both servers? [Coverage, Spec §FR-004] — `@native_http_authenticated` (in group) and the `X-Native-Global-Reject` step of `@native_http_global` (out of group, fiber app error handler), added during analyze.
- [x] CHK024 - Is the common idiom of returning a framework error *instead of* writing addressed? [Edge Case, Contract §Native handler rules] — contract: "To reject, write the response"; an unwritten error is mapped like any other (documented in the skill, T028).

## Authentication Replacement (Security)

- [x] CHK025 - Are both auth-replacement options specified with concrete steps? [Completeness, Spec §US4, §FR-012] — `--auth none` + native `Authenticated`/`Internal`/`Route`, or a pass-through from `GetAuthorizationValidator`.
- [x] CHK026 - Is the open-API risk of `--auth none` without an attached handler addressed in the guidance? [Gap → fixed, Spec §FR-012] *(fixed)* — FR-012 and contract now require the warning; T027 writes it.
- [x] CHK027 - Is it stated that per-route native handlers run before the authorization validator and so cannot trust identity on their own? [Gap → fixed, Spec §FR-012] *(fixed)* — FR-012 + contract §Native handler rules; T027.
- [x] CHK028 - Is the internal group's API-key protection preserved by the requirements? [Consistency, Spec §FR-003] — step 5 keeps it last in the internal group; `@native_http_authenticated` asserts the internal route still answers 200 with the key.
- [x] CHK029 - Are credentials kept out of fixtures and examples? [Non-Functional, Constitution VI] — examples use header names only (`X-Native-*`, `X-Example-*`) and the existing test internal key; plan Constitution Check VI.

## Test Coverage

- [x] CHK030 - Does every functional requirement map to a named feature file? [Traceability, Plan §BDD table] — plan table maps FR-001…FR-014 and SC-004.
- [x] CHK031 - Is a scope-guard ("nothing changes when not enabled") scenario specified? [Coverage, Plan] — `@native_http_disabled`.
- [x] CHK032 - Are BDD isolation requirements (one app per process, arming, reset) specified? [Completeness, Spec §Assumptions] — Assumptions + research R6 (`atomic.Bool`, disarmed in `before()`).
- [x] CHK033 - Are the seam test's triggers required to be inert for the generated repo's own scenarios? [Completeness, Spec §FR-011] — FR-011 "inert for requests that do not carry their trigger header"; T008 lists each trigger.
- [x] CHK034 - Are the combinations the new generated scenarios must pass in enumerated? [Measurability, Spec §SC-003] — SC-003 (every gated combination); T025 lists default, `--auth none`, worker, `otel`+`http-client`.
- [x] CHK035 - Is worker run-mode behaviour covered or explicitly scoped? [Coverage, Spec §Edge Cases] — edge case states it holds by construction and is not a separate scenario.

## Behaviour Preservation & Dependencies

- [x] CHK036 - Is telemetry's position after the move specified so tracing behaviour is unchanged? [Clarity, Spec §FR-002] — "same position: right after recovery"; research R2.
- [x] CHK037 - Is the "no new module / no lockfile change" assumption stated and verifiable? [Assumption, Research R7] — R7 + T020 (`make templates-gomod` produces no diff).
- [x] CHK038 - Is the reliance on `RouteRequirement` staying a plain value stated and checked? [Dependency, Spec §FR-005] — FR-005 + T003 asserts the two plain fields.

## Vendor Neutrality

- [x] CHK039 - Are the example names (headers, error codes, functions) fixed to generic terms? [Clarity, Spec §FR-013] — research R6/R7: `X-Native-*`, `NATIVE-0x403`, `X-Example-*`, `nativeHttpExample`.
- [x] CHK040 - Is neutrality measurable? [Measurability, Spec §SC-005] — vendor-neutrality feature must stay green; T034 greps every gated combination.

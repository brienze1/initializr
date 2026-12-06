# Routes Requirements Quality Checklist: Readable framework-free routes

**Purpose**: Unit tests for the requirements of INIT-023, covering generated-code API shape, behaviour preservation
and extension points (native hook, worker mode, auth options).
**Created**: 2026-12-05
**Audience**: PR reviewer
**Feature**: [spec.md](../spec.md)

## Requirement Completeness

- [x] CHK001 - Is the declaration shape (group → verb → path → middlewares in run order → handler) specified precisely enough to write a route from it? [Completeness, Spec §FR-001] Yes: FR-001 plus contracts/http-routes.md give the full item declaration.
- [x] CHK002 - Are all five verbs and the sub-group operation of the neutral router enumerated? [Completeness, Spec §FR-002] Yes: Get, Post, Put, Patch, Delete and Group(prefix, middlewares...), detailed in data-model.md.
- [x] CHK003 - Is the authorization invocation signature specified, including optional tags? [Completeness, Spec §FR-003] Yes: `Validate(scope, tags...)`.
- [x] CHK004 - Is it stated which existing types are removed and which must stay unchanged? [Completeness, Spec §FR-006] Yes: Route and RouteGroup are removed; RouteRequirement and NativeHttp are kept.
- [x] CHK005 - Are the generated skills that must change listed by name? [Completeness, Spec §FR-009] Yes: rest-router (×2), controllers, dependency-injection, replacing-a-client.

## Requirement Clarity

- [x] CHK006 - Is "unchanged behaviour" defined with concrete observable items (URLs, statuses, scopes, tags, error codes, group middleware)? [Clarity, Spec §FR-008] Yes: listed in FR-008, with a per-route chain table in contracts/http-routes.md.
- [x] CHK007 - Is the position of the native per-route handlers stated exactly ("immediately before" the authorization)? [Clarity, Spec §FR-005] Yes.
- [x] CHK008 - Is the root-path convention for sub-groups unambiguous? [Clarity, Spec §Edge Cases] Yes: `""`, not `"/"`, with the gin 301 reason.

## Requirement Consistency

- [x] CHK009 - Do FR-004 (group middleware order) and the contract chain table agree on order for authenticated and internal groups? [Consistency, Spec §FR-004] Yes: trace, error handler, native group, then the API key on internal.
- [x] CHK010 - Do spec, plan, data-model and tasks use the same names for new types (Router, Groups, Routes, AuthorizationMiddleware, *_routes binding)? [Consistency] Yes, after the analyze fix I1.
- [x] CHK011 - Is the "identical for fiber and gin" requirement consistent with placing every server-specific piece in infra? [Consistency, Spec §FR-007] Yes: declarations import only adapter/dto/vartype.

## Acceptance Criteria Quality

- [x] CHK012 - Can SC-004 (0-byte difference) be objectively measured? [Measurability, Spec §SC-004] Yes: `@generate_routes_identical` compares the trees both ways.
- [x] CHK013 - Is SC-001 ("understood from the declaration alone") tied to a verifiable proxy? [Measurability, Spec §SC-001] Yes: the declaration contains every middleware of the chain except group-level and native ones, which the spec scopes to infra (Assumptions). This is asserted by contract-value scenarios.
- [x] CHK014 - Is SC-003 bounded to a defined set of combinations? [Measurability, Spec §SC-003] Yes: the `@gate` and `@gate_full` combinations.

## Scenario & Edge Case Coverage

- [x] CHK015 - Is worker-only mode behaviour specified for both public and non-public routes? [Coverage, Spec §US2-AS2] Yes: `/health` is served, and the others answer `RTE-01404`.
- [x] CHK016 - Is the `--auth none` path specified (authorization still written, passes through, hook still receives requirement)? [Coverage, Spec §Edge Cases] Yes.
- [x] CHK017 - Is the case of routes without authorization (public, internal) specified for the native hook? [Coverage, Spec §US3-AS2] Yes: no per-route native handlers, as today.
- [x] CHK018 - Is the shared handler for two routes (authenticated and internal GET) addressed? [Edge Case, Spec §Edge Cases] Yes: a helper declared once and registered twice.
- [x] CHK019 - Is a middleware passed at sub-group level covered by the native-hook rule? [Coverage, Spec §FR-005] Yes: added in the analyze fix C1.

## Dependencies & Assumptions

- [x] CHK020 - Is the boundary with the CLI's own route contracts (INIT-018 CLI half) explicitly excluded? [Assumption, Spec §Assumptions] Yes.
- [x] CHK021 - Is the assumption that no new module imports are needed documented and checked? [Dependency, Plan §Constraints] Yes: research R6, with task T024 re-running `templates-gomod` as a check.
- [x] CHK022 - Is the constraint "no reflect in the router binding" (from an existing scenario) carried into the requirements? [Dependency, Plan §Constraints] Yes: the requirement is found with an interface type assertion.

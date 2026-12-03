# Contract Compatibility & Behaviour Preservation Checklist: INIT-018 route contracts

**Purpose**: Requirement-quality "unit tests" for (1) initializr CLI/MCP contract compatibility, (2) behaviour
preservation of generated APIs after routes move to `entrypoint/route`, (3) layer placement and skills coverage.
**Created**: 2026-12-03
**Feature**: [spec.md](../spec.md) · audience: PR reviewer · depth: standard

## CLI / MCP contract — completeness

- [x] CHK001 Are all existing terminal flag names enumerated as preserved? [Completeness, Spec §US3 #1, §FR-013] — 13 flags listed in US3 #1; `-o/--output` in contracts/cli-contract.md "Unchanged"
- [x] CHK002 Are all existing agent input names and types enumerated as preserved? [Completeness, Spec §US3 #2, §FR-013] — 12 inputs in US3 #2; types in research R11 match `mcp_server.feature`
- [x] CHK003 Is the exact unified wording specified for every input and both command descriptions? [Clarity, contracts/cli-contract.md] — full table of 15 inputs + resulting texts
- [x] CHK004 Is the rule for joining agent-only notes specified unambiguously? [Clarity, Spec §FR-011] — `Help` + `. ` + `AgentNote`
- [x] CHK005 Is the terminal suffix for list inputs specified? [Clarity, Spec §FR-011] — `, comma-separated or repeated`
- [x] CHK006 Are the intentional wording changes versus today acknowledged rather than silently introduced? [Consistency, Spec §Clarifications] — "terminal wording wins, `--git` → `git`, `--github` → `GitHub`"; exact strings in the contract
- [x] CHK007 Are text-mode (non-JSON) outputs covered by the compatibility requirement? [Completeness, Spec §FR-013] — fixed during this run: FR-013 now names text-mode output; research R14 keeps the renderers
- [x] CHK008 Are the `version` and `mcp` commands explicitly excluded from contract declarations? [Scope, Spec §FR-014]
- [x] CHK009 Is the positional-argument rule specified (count, usage line)? [Completeness, contracts/cli-contract.md] — `Args` = number of positional inputs; `Use` = name + `<language>`
- [x] CHK010 Is the order of agent tools specified, given scenarios address tools by index? [Completeness, contracts/cli-contract.md] — declaration order `catalog`, `new`

## CLI / MCP contract — exception & edge cases

- [x] CHK011 Is the flat-input vs `options` conflict rule specified with error code, class and field? [Clarity, Spec §FR-012, research R10] — `INIT-05400`, `invalid_input`, field = flat input name
- [x] CHK012 Is the equal-value case specified? [Edge Case, Spec §US3 #4] — accepted
- [x] CHK013 Is the empty-string flat input specified? [Edge Case, Spec §Edge Cases] — same as a set CLI flag
- [x] CHK014 Is unknown-input rejection preserved and is the agent schema's `required` / `additionalProperties` behaviour stated? [Completeness, Spec §FR-013, research R11]
- [x] CHK015 Is the argument handling of an input-less command (catalog) specified so today's lenient behaviour is kept? [Edge Case, research R11] — schema `{"type":"object"}`, arguments ignored
- [x] CHK016 Is the handling of unset terminal flags specified so defaults and "option only when set" semantics are preserved? [Consistency, research R9] — only `Changed` flags are passed
- [x] CHK017 Are side effects of building the contracts at startup addressed? [Assumption, research R13] — getter chain verified I/O-free; token read at call time

## Generated API behaviour preservation

- [x] CHK018 Are all routes enumerated with method, group, path, requirement, validations and success status? [Completeness, contracts/http-routes.md] — 7 routes
- [x] CHK019 Is the per-route handler order specified? [Clarity, Spec §FR-004, contracts/http-routes.md] — native `Route` → authorization → validations → handle
- [x] CHK020 Is the group-level (INIT-017) order specified, including where CORS and the worker guard sit? [Completeness, contracts/http-routes.md "Binding"]
- [x] CHK021 Is worker-mode behaviour specified in terms of which routes are bound? [Edge Case, Spec §Edge Cases, §US2 #2]
- [x] CHK022 Is the treatment of routes without a requirement specified? [Edge Case, Spec §Edge Cases, research R2]
- [x] CHK023 Are all health-route template variants specified? [Coverage, research R8, Spec §Edge Cases]
- [x] CHK024 Is URL equivalence across frameworks (collection path, trailing slash) addressed? [Consistency, research R4]
- [x] CHK025 Are telemetry span names covered by the preservation requirement? [Gap → fixed, Spec §FR-006, research R4] — added during this run; verified from `spanName` in `fiber_telemetry.go.tmpl` and gin `FullPath()`
- [x] CHK026 Is the gin bare-204 response difference (`AbortWithStatus` vs `Status`) addressed? [Gap → fixed, research R2] — added during this run; identical response
- [x] CHK027 Is error propagation from handlers to the error-handler middleware specified as unchanged? [Completeness, contracts/http-routes.md] — handlers return controller errors unchanged
- [x] CHK028 Is behaviour preservation measurable? [Measurability, Spec §SC-003] — all gate combinations + seam, zero changes to generated feature files
- [x] CHK029 Is cross-server identity of declarations measurable? [Measurability, Spec §SC-002, tasks T004]
- [x] CHK030 Are the golden-output and lockfile consequences stated? [Dependencies, Spec §Assumptions, plan Constraints, tasks T019/T020]

## Architecture placement & skills

- [x] CHK031 Is every new or changed file assigned to a layer/block? [Completeness, plan "Source Code — changes by block"]
- [x] CHK032 Do the new enums follow the 2-file enum rule? [Consistency, research R3/R9, data-model.md]
- [x] CHK033 Is "no framework import in the integration layer" stated measurably? [Measurability, Spec §FR-005, §SC-001, tasks T003]
- [x] CHK034 Is the DI wiring choice (no new getter) justified against the DI skill? [Consistency, research R7]
- [x] CHK035 Is it explicit that controllers and the neutral request context stay unchanged? [Scope, Spec §FR-006, §FR-007]
- [x] CHK036 Is every skill that must change enumerated, and are the ones left unchanged justified? [Completeness, plan Skills rows] — grep-based justification for adapters/dtos/replacing-a-client/telemetry
- [x] CHK037 Are skill sync, `CLAUDE.md` and README updates required? [Completeness, Spec §FR-015, §FR-016]
- [x] CHK038 Is every functional requirement traced to a BDD feature file? [Traceability, plan "BDD feature files"]
- [x] CHK039 Is it stated whether new step definitions are needed? [Completeness, plan] — none; existing generic steps listed

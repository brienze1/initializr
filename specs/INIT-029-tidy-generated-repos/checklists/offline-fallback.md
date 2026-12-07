# Offline Fallback & Output Contract Checklist: Tidy generated repositories

**Purpose**: Unit-test the requirements for the tidy step's failure handling, the warnings contract (JSON, MCP, text),
commit ordering, dry runs, lockfile-refresh scope and BDD-verifiability — before implementation.
**Created**: 2026-12-07
**Feature**: [spec.md](../spec.md) · audience: PR reviewer · depth: standard

## Requirement Completeness

- [x] CHK001 - Are all tidy failure classes (toolchain missing, proxy unreachable, timeout, any other non-zero exit) covered by one stated handling rule? [Completeness, Spec §FR-003] — FR-003 enumerates them and applies a single rule.
- [x] CHK002 - Does the spec define the state of `go.mod`/`go.sum` after a failed or interrupted tidy? [Completeness, Spec §FR-003] — fixed in this run: FR-003 now requires the atom-union bytes restored; the Assumptions record the measured fact that a failed tidy leaves them byte-identical.
- [x] CHK003 - Is the warning's JSON shape (fields, code, presence when empty) fully specified? [Completeness, Spec §FR-006, contracts/generate-warnings.md] — `{code, message}`, `INIT-48502`, always an array.
- [x] CHK004 - Is the MCP behaviour for a warned generation specified (success vs error)? [Completeness, Spec §US2 AS5] — success, `isError` absent, same `warnings`.
- [x] CHK005 - Are lockfile-refresh requirements explicit about what is removed and what stays? [Completeness, Spec §FR-011, contracts/lockfile-refresh.md] — combination pass and corrections file removed; atom resolution, settle rounds and lockfile copy stay.
- [x] CHK006 - Are documentation updates named with their exact locations? [Completeness, Spec §FR-014] — `CLAUDE.md` "Working on templates" and `README.md`, wording in plan.md.

## Requirement Clarity

- [x] CHK007 - Is the warning's "reason" defined precisely rather than as a "short reason"? [Clarity, Spec §FR-005] — fixed in this run: last non-empty stderr line → toolchain error → `timed out after 5m0s`; exact text in the contract.
- [x] CHK008 - Is the tidy time limit quantified? [Clarity, Spec §FR-004] — 5 minutes.
- [x] CHK009 - Is the text-mode warning format exact (stream, prefix, one line per warning)? [Clarity, Spec §FR-007] — stderr, `Warning: <message>`.
- [x] CHK010 - Is JSON-mode stderr behaviour for warnings stated? [Clarity, Spec §FR-007] — fixed in this run: nothing extra on stderr in JSON mode.
- [x] CHK011 - Is the warning code chosen consistently with the existing code scheme? [Clarity, research.md R6] — `INIT-<seq><status>`, next sequence 48, 502 like the other outer-tool failures.

## Requirement Consistency

- [x] CHK012 - Is the commit-ordering rule consistent between FR-001, FR-008 and the publication edge case? [Consistency, Spec §FR-001/FR-008/Edge Cases] — all say tidy runs after write and before commit/push.
- [x] CHK013 - Are the warning terms ("tidy warning", `INIT-48502`, `warnings`) used identically across spec, data model and contract? [Consistency] — same names in spec Key Entities, data-model.md and the contract.
- [x] CHK014 - Is the generation-without-network promise of constitution I consistent with tidying by default? [Consistency, Constitution I, Spec §US2] — tidy is best-effort; offline generation still succeeds.
- [x] CHK015 - Does the go.work edge case match the actual toolchain behaviour? [Consistency, Spec §Edge Cases, research.md R5] — corrected after measuring: tidy ignores an unrelated parent `go.work`, so no special handling.

## Acceptance Criteria Quality

- [x] CHK016 - Is the refresh-time criterion measurable? [Measurability, Spec §SC-001] — under 10 minutes, warm cache; tasks enforce it.
- [x] CHK017 - Is "Green on Arrival" for this change measurable without implementation knowledge? [Measurability, Spec §SC-002] — every gated repo passes its targets and re-tidy changes nothing.
- [x] CHK018 - Is the offline success rate stated as an objective criterion? [Measurability, Spec §SC-003] — 100% exit 0 with exactly one warning.

## Scenario & Edge Case Coverage

- [x] CHK019 - Are primary (online), alternate (`--git`, `--github`, MCP) and exception (offline, no Go, timeout) flows all specified? [Coverage, Spec §US1/US2/Edge Cases]
- [x] CHK020 - Is dry-run behaviour specified for both tidy and warnings? [Coverage, Spec §FR-009, Edge Cases] — no tidy, `warnings: []`.
- [x] CHK021 - Is `--force` into a non-empty directory addressed? [Edge Case, Spec §Edge Cases] — tidy runs on the target module including pre-existing files; outcome reported the same way.
- [x] CHK022 - Is the failure-before-write path (validation/render errors) stated to be unchanged? [Edge Case, Spec §Edge Cases]
- [x] CHK023 - Is rollback interaction defined (does a tidy warning trigger target restore or remote deletion)? [Recovery, Spec §Edge Cases, FR-003] — never; repository kept, publication proceeds.

## Non-Functional Requirements

- [x] CHK024 - Are credential-leak requirements defined for the warning text and logs? [Security, Spec §FR-016, Constitution VI] — added in this run; Go's own redaction measured (`user:***@`) and locked by a BDD scenario.
- [x] CHK025 - Is the per-generation cost of tidy documented? [Performance, Spec §Assumptions, research.md R3/R4] — ~0.8 s warm cache, measured.
- [x] CHK026 - Are observability requirements stated for the tidy step? [Observability, Spec §FR-015] — debug Started/Finished with target and outcome.

## BDD-Verifiability & Dependencies

- [x] CHK027 - Can every user-facing requirement be exercised by faking only the outer boundary? [Verifiability, Constitution IV, research.md R4] — the toolchain environment (`GOPROXY=off` + empty `GOMODCACHE`, empty `PATH`) is the only fake; the failure mode was measured.
- [x] CHK028 - Are requirements not covered by BDD explicitly listed with how they are verified instead? [Verifiability, plan.md BDD section] — FR-004 timeout (constant, review), FR-011 (T020 run), FR-014/FR-015 (review).
- [x] CHK029 - Is the dependency on the user's Go toolchain/environment documented as an assumption? [Assumption, Spec §Assumptions] — inherited `GOPROXY`, `GOFLAGS`, `GOMODCACHE`, `GOTOOLCHAIN`, `GOWORK`.
- [x] CHK030 - Is the JSON schema-version impact of the new field decided? [Dependency, Spec §Assumptions] — additive; stays `1`.

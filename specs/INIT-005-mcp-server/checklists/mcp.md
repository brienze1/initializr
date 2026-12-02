# MCP Contract Requirements Checklist: MCP server over the same controllers

**Purpose**: Unit-test the requirements for the agent-facing MCP contract: discovery, CLI parity, stdio lifecycle,
layering, BDD coverage and forward compatibility.
**Created**: 2026-12-02
**Feature**: [spec.md](../spec.md) · Audience: PR reviewer · Depth: standard

## Requirement Completeness

- [x] CHK001 - Are the exact tool names and tool count specified? [Completeness, Spec §FR-003] — `catalog` and `new`, exactly two.
- [x] CHK002 - Is every `new` input listed with its type and CLI equivalent? [Completeness, contracts/mcp-tools.md] — the contract table has 9 properties.
- [x] CHK003 - Is the server's identity (name, version source) specified? [Completeness, Spec §FR-002]
- [x] CHK004 - Are both result shapes (success and error envelope) specified, including what `command` holds? [Completeness, Spec §FR-004/FR-005]
- [x] CHK005 - Is the behaviour for a call with no or `null` arguments specified? [Completeness, Spec §Edge Cases] — added in this pass: same all-missing-fields error.
- [x] CHK006 - Are the README's required contents enumerated? [Completeness, Spec §FR-011]

## Requirement Clarity

- [x] CHK007 - Is it unambiguous which layer rejects missing inputs versus unknown inputs? [Clarity, Spec §FR-007/FR-008, Clarifications]
- [x] CHK008 - Is the error code for unknown or mistyped arguments named? [Clarity, Spec §FR-007] — `INIT-05400`.
- [x] CHK009 - Is "only protocol messages on stdout" defined objectively? [Clarity, Spec §SC-004] — every stdout line is a JSON-RPC message, also with `LOG_LEVEL` set.
- [x] CHK010 - Is the resolution of a relative `dir` defined? [Clarity, Spec §Edge Cases, FR-011]
- [x] CHK011 - Is the input naming convention (`dryRun` vs `dry-run`) decided? [Clarity, Spec §Assumptions]

## Requirement Consistency

- [x] CHK012 - Is the CLI-parity criterion consistent with `targetDir` necessarily differing between two runs? [Consistency, Spec §SC-002] — fixed in this pass: `targetDir` excepted.
- [x] CHK013 - Do the layering rule (FR-012) and the plan's file placement agree? [Consistency, plan.md Structure Decision] — the SDK is only in `internal/infra/server/mcp/`; `cmd/` unchanged.
- [x] CHK014 - Are the error classes the same set the CLI uses? [Consistency, data-model.md] — `errorclass` reused.
- [x] CHK015 - Is the no-`language`-default rule consistent with the CLI? [Consistency, Spec §Clarifications] — checked against the built binary (`INIT-02400` on `language`).

## Acceptance Criteria Quality

- [x] CHK016 - Is each FR traceable to at least one acceptance scenario or task? [Traceability, tasks.md] — analyze: 100% coverage.
- [x] CHK017 - Can parity with the CLI be verified objectively? [Measurability, Spec §SC-002, US2-AS3, US3-AS2] — equal result objects plus a byte-level directory comparison.
- [x] CHK018 - Is clean shutdown measurable? [Measurability, Spec §FR-001, US1-AS4] — exit code 0 after stdin closes.

## Scenario Coverage

- [x] CHK019 - Are primary flows (discover, catalog, generate) covered? [Coverage, US1–US3]
- [x] CHK020 - Are alternate flows (with, options, dryRun, force) covered? [Coverage, US3-AS3..AS6]
- [x] CHK021 - Are exception flows (validation, conflict, unknown or mistyped args, unknown tool) covered? [Coverage, US4, Edge Cases]
- [x] CHK022 - Are recovery requirements (the session survives failures and panics) defined? [Coverage, Spec §FR-010, US4-AS6]

## Edge Case Coverage

- [x] CHK023 - Are stdin closing early, logging enabled, `-o` passed and extra positional args addressed? [Edge Case, Spec §Edge Cases]
- [x] CHK024 - Are option names no selected block declares addressed? [Edge Case, Spec §Edge Cases] — the shared validation decides; no server filtering.
- [x] CHK025 - Is concurrent generation into one directory addressed? [Edge Case, Spec §Clarifications] — existing target inspection and rollback; no new locking.

## Non-Functional Requirements

- [x] CHK026 - Is the trust and security model stated? [Security, Spec §Assumptions] — added in this pass: local child process, same permissions as the CLI, no auth (out of scope).
- [x] CHK027 - Are performance expectations stated? [Performance, plan.md Technical Context] — a call costs the same as the CLI; the handshake takes under 1 s. No stricter target applies to a local, single-client stdio tool.
- [x] CHK028 - Is the no-prompt guarantee stated? [Agent-first, Spec §FR-009, Constitution I]

## Dependencies & Assumptions

- [x] CHK029 - Is the MCP library dependency pinned and justified? [Dependency, research.md R1] — go-sdk v1.9.0.
- [x] CHK030 - Is the INIT-004 interaction specified for both outcomes (lands first / lands later)? [Dependency, Spec §FR-013, tasks T019]
- [x] CHK031 - Is forward compatibility with INIT-011's per-instance options specified? [Dependency, Spec §FR-003, Edge Cases] — the generic map is passed through unchanged.
- [x] CHK032 - Is the BDD driver's boundary stated (real binary, no mocked layers)? [Constitution IV, research.md R6]

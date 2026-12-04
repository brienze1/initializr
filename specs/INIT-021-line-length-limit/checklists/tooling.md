# Tooling & Generator-Output Requirements Quality Checklist: 150-character line limit

**Purpose**: Unit tests for the requirements of INIT-021 — generated Makefile and tool pinning, formatter interplay,
render-time formatting, golden/determinism, gate coverage, documentation consistency, scope boundaries.
**Created**: 2026-12-04
**Feature**: [spec.md](../spec.md) · [plan.md](../plan.md) · [tasks.md](../tasks.md)
**Depth / audience**: standard, PR reviewer.

## Requirement Completeness

- [x] CHK001 - Is a pinned version specified for every tool the feature newly requires? [Completeness, Spec §FR-001]
  — golines v0.13.0 (Spec Assumptions, research R1, contracts/generated-makefile.md); no other new tool.
- [x] CHK002 - Is the exact `wrap-lines` invocation (flags, limit, base formatter, directories) specified?
  [Completeness, Spec §FR-002] — contracts/generated-makefile.md, research R2.
- [x] CHK003 - Are the placement of `wrap-lines` in `.PHONY`, in `setup` (install line) and in `validate` all
  specified? [Completeness, Spec §FR-001–FR-003] — contract gives all three positions.
- [x] CHK004 - Does the spec define what "changes nothing" covers — generated files vs git-ignored build outputs?
  [Completeness, Spec §FR-005] — fixed: FR-005 now scopes to generated files and excludes ignored outputs
  (`coverage.out`).
- [x] CHK005 - Is the error contract for a render-time formatting failure (code, class, message, rollback) fully
  specified? [Completeness, Spec §FR-013] — `INIT-16500`, class `internal`, message names the file, existing
  rollback (contracts/render-format.md, data-model.md).
- [x] CHK006 - Is it specified which generated files are formatted at render time and which are written verbatim?
  [Completeness, Spec §FR-013] — `.go` only; non-Go files listed as verbatim in contracts/render-format.md.
- [x] CHK007 - Are the exact texts for each of the three documents (CLAUDE.md, README.md, makefile skill)
  specified? [Completeness, Spec §FR-006–FR-008] — contracts/generated-makefile.md "Documentation".
- [x] CHK008 - Is the exact `.editorconfig` content specified? [Completeness, Spec §FR-011] — FR-011 + contract.
- [x] CHK009 - Is the golden regeneration requirement accompanied by the expected set of changed files?
  [Completeness, Spec §FR-010] — T040 lists the expected files; research R10.
- [x] CHK010 - Do maintainer-facing requirements exist so future templates stay clean? [Gap, Spec §FR-014] — fixed:
  FR-014 (CLAUDE.md "Working on templates" bullet, task T041); the gate clean-tree check enforces it.

## Requirement Clarity

- [x] CHK011 - Is "150 characters" defined with how tabs are counted? [Clarity, Spec §Key Entities] — a tab counts as
  4 columns (golines default `--tab-len 4`; `.editorconfig` `indent_size = 4` matches).
- [x] CHK012 - Is "gated combinations" defined so the set is enumerable? [Clarity, Spec §Clarifications] — every
  example row (`@gate` + `@gate_full`) of `generated_repo_gate.feature`; 37 rows today.
- [x] CHK013 - Is "a line the tool cannot split" defined, and is its relation to SC-002 unambiguous for comments?
  [Clarity, Spec §Edge Cases, §SC-002] — fixed: single long string literal; developer comments are not wrapped, while
  SC-002 counts every generated line (measured 0 over 150 after wrapping).
- [x] CHK014 - Is "clean on arrival" used with one meaning across spec, plan, tasks and contract? [Clarity] — all
  refer to `git status --porcelain` being empty after `make validate` on a repo generated with `--git` (FR-005, R6, T008, contract).

## Requirement Consistency

- [x] CHK015 - Do tool versions agree across contract, research, plan and tasks? [Consistency] — golines v0.13.0,
  goimports v0.52.0, betteralign v0.16.1 everywhere (matches `templates/go/base/Makefile.tmpl`).
- [x] CHK016 - Is the `validate` order (`sort-imports` → `wrap-lines` → `fix-struct-alignment`) stated identically in
  FR-003, US1 acceptance 2, the contract, the skill text and T002? [Consistency, Spec §FR-003]
- [x] CHK017 - Do the three documents describe the limit with the same number and tool? [Consistency, Spec
  §FR-006–FR-008] — 150 and golines in all three contract texts.
- [x] CHK018 - Is the string-literal rule consistent with the not-yet-merged queries-inline rule (INIT-020)?
  [Consistency, Dependency] — the skill states the rule standalone (Clarifications), so it holds whether or not
  INIT-020 has merged.
- [x] CHK019 - Is struct-tag alignment (FR-012) consistent with "generated code changes nothing" (FR-005)?
  [Consistency] — templates ship tags pre-aligned (research R5: DTO and model templates in T018/T021).

## Acceptance Criteria Quality

- [x] CHK020 - Can SC-001 be measured automatically for every gated row? [Measurability, Spec §SC-001] — gate step
  `git status --porcelain` empty on a `--git` repo (T008).
- [x] CHK021 - Can SC-002 be measured objectively? [Measurability, Spec §SC-002] — follows from SC-001 (golines
  changes nothing ⇒ no splittable line over 150) plus the R3 measurement of zero remaining lines.
- [x] CHK022 - Is US1 acceptance 3 (long literal untouched) backed by a concrete fixture? [Measurability, Spec §US1]
  — T003 defines a 200-character literal fixture.
- [x] CHK023 - Are documentation criteria (SC-003) testable by exact substrings? [Measurability, Spec §SC-003] —
  T032 lists the substrings.

## Scenario Coverage

- [x] CHK024 - Are requirements defined for all three generation paths (`new`, `--dry-run`, MCP)? [Coverage, Spec
  §FR-013] — one renderer (`internal/application/service/generate_project.go:85`).
- [x] CHK025 - Do gate requirements cover option variants (fiber/gin, auth none, worker, multi-DB, owned schema)?
  [Coverage, Spec §FR-005] — all present among the 37 rows.
- [x] CHK026 - Is there a scope guard that non-Go output stays byte-identical to the rendered template? [Coverage,
  Scope guard] — contracts/render-format.md; `@golden_default` locks Makefile, Markdown and other files.
- [x] CHK027 - Are requirements defined for the missing-tool path (`make setup` skipped)? [Coverage, Exception,
  Spec §Edge Cases] — fails with the shell's "not found", same as every other pinned tool; no new handling.

## Edge Case Coverage

- [x] CHK028 - Is fixer interplay defined when betteralign's field reorder could disturb golines' tag alignment?
  [Edge Case, Spec §FR-005] — FR-005 requires a fixed point of the whole pipeline in its order; T030 sweeps all rows.
- [x] CHK029 - Are Go files outside the wrapped directories addressed? [Edge Case, Gap] — fixed: Edge Cases now
  covers the embedded migrations package (outside `cmd/internal/pkg/test`, formatted at render, lines ≤ 40).
- [x] CHK030 - Are conditional template sections (lines whose length depends on selected blocks) addressed?
  [Edge Case, Spec §Edge Cases] — per-row sweep (T030) and render-time gofmt (FR-013).

## Non-Functional Requirements

- [x] CHK031 - Is generation still network-free and single-binary (constitution I)? [NFR, Plan §Constitution Check]
  — stdlib `go/format` only; third-party formatters rejected at generation time (research R5).
- [x] CHK032 - Is a generation-time performance requirement needed? [NFR] — not applicable: stdlib formatting of
  ~100–200 small files is negligible against the existing render; no target is set, deliberately.
- [x] CHK033 - Can any credential reach output through the new gate step? [NFR, Security] — the commit is initializr's own
  `--git` commit in a temp dir; nothing is pushed (Plan §Constitution Check VI).

## Dependencies & Assumptions

- [x] CHK034 - Is the assumption that golines v0.13.0 installs under the generated toolchain validated?
  [Assumption, research R1] — installed and run under `go1.27.4`, the generated `go.mod` toolchain.
- [x] CHK035 - Is the gate's dependency on `git` documented? [Dependency] — fixed: research R6 now records it
  (already required by `remote/` and `mcp_generate` scenarios; present on Actions runners).
- [x] CHK036 - Is the scope boundary (initializr's own Makefile/sources excluded) explicit? [Scope, Spec
  §Assumptions] — stated in Assumptions and the Clarifications session.

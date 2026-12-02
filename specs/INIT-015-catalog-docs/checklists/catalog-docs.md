# Requirements Quality Checklist: Catalog, CLI, docs (generated-repo contract)

**Purpose**: Unit tests for the requirements of INIT-015 — seams, import boundary, vendor neutrality, docs, golden
**Created**: 2026-12-02
**Feature**: [spec.md](../spec.md)

## Seams / replaceability

- [x] CHK001 Is every client kind that needs a replacement section enumerated with its presence condition? [Completeness, Spec §FR-003] — plan "replacing-a-client.md sections" table: 9 kinds with present-when.
- [x] CHK002 Is, for each kind, the file, function, returned type and test hook specified? [Clarity, Spec §FR-003] — same table + contracts/generated-seams.md.
- [x] CHK003 Is the kind without a setter (authenticated-group middleware) given an explicit test-hook substitute? [Edge Case, Spec §US1 AS1] — "the HTTP scenarios that exercise it".
- [x] CHK004 Are the import rule's allowed paths stated identically in spec, plan and contract? [Consistency, Spec §FR-004] — `internal/infra/dependency`, `internal/infra/server`, `cmd/` in all three.
- [x] CHK005 Is the seam selection and the exact set of replaced files specified per server? [Completeness, Spec §FR-012] — Clarifications + plan "Seam test" (6 files under testdata/seam/<server>/).
- [x] CHK006 Is "changed files" defined so that newly added files count? [Clarity, Spec §FR-012] — `git status --porcelain` over a `--git` baseline (research R7).
- [x] CHK007 Is a scope guard defined so an empty diff cannot pass the seam test? [Coverage, Spec §FR-012] — unfiltered status must match `\S`.
- [x] CHK008 Is the go.mod constraint (outside allowed paths) addressed? [Edge Case, research R7] — alternatives use only already-required modules.
- [x] CHK009 Is the dependency on INIT-014's tracer shape documented with the symbols relied upon? [Dependency, Spec §Assumptions] — `GetTracerProvider`/`SetTracerProvider` in `telemetry/tracer_provider.go`; T001 gates on the merge.
- [x] CHK010 Is closer registration (INIT-013) part of the replacement contract? [Consistency, Spec §FR-004] — "keep registering the client's closer".

## Import boundary

- [x] CHK011 Is the allowlist line format, comment handling and prefix-matching rule defined? [Clarity, Spec §FR-005] — data-model "Import allowlist".
- [x] CHK012 Is behaviour for an invalid allowlist line defined? [Edge Case] — data-model: reported as an invalid line (a violation).
- [x] CHK013 Are all five direction rules specified per importing layer, incl. the properties exception? [Completeness, Spec §FR-006] — data-model "Boundary rule" table.
- [x] CHK014 Is the treatment of `cmd/`, `internal/infra/**`, other `internal/*` and `test/` specified? [Coverage] — data-model (unrestricted) + Spec §Assumptions (test/ ignored, non-test imports only).
- [x] CHK015 Is the per-selection content of the allowlist specified with conditions per row? [Completeness, Spec §FR-005] — contracts/generated-seams.md, research R3.
- [x] CHK016 Is "only what is imported" measurable (no over-broad rows)? [Measurability, Spec §US2 AS5] — T012 asserts absent rows (no jwx with auth none, no gorm without sql, no otel row without sqs/rabbitmq).
- [x] CHK017 Is the failure output format specified so it names package and import? [Clarity, Spec §US2 AS2] — contracts/generated-seams.md "make check-imports".
- [x] CHK018 Is the position of check-imports inside validate specified? [Clarity] — after `vet` (plan, contract).
- [x] CHK019 Is the tooling constraint (no new tool) explicit? [Non-Functional, Spec §FR-006] — Go toolchain + POSIX shell/awk; research R5.

## Vendor neutrality

- [x] CHK020 Is "vendor term" defined by a concrete, closed list with allowing tokens? [Clarity, Spec §FR-008] — contracts/vendor-terms.md terms.
- [x] CHK021 Is the matching rule (whole-word, case-sensitive) and binary/lockfile handling defined? [Clarity, Spec §Edge Cases] — contract step section.
- [x] CHK022 Is the exemption list closed and justified per row? [Completeness, Spec §US3 AS4] — five rows with reasons.
- [x] CHK023 Is the set of scanned selections enumerated? [Coverage, Spec §Clarifications] — 12 selections.
- [x] CHK024 Is a positive control defined (a selected term is found)? [Coverage] — T020 scope-guard row.
- [x] CHK025 Is it stated that skill rules keep their meaning while examples change? [Consistency, Spec §FR-007] — FR-007 + plan "Rewording principle".
- [x] CHK026 Is where removed vendor detail goes specified? [Completeness, Spec §FR-007] — plan names the receiving block skills; tasks T022–T025.
- [x] CHK027 Are both server option skills covered (no cross-framework names)? [Coverage, Spec §US3 AS3] — T025.
- [x] CHK028 Is initializr's own `.claude/skills/` explicitly out of the scan with drift kept green? [Boundary, Spec §Edge Cases] — sync-skills + @skill_drift (T027).

## Docs accuracy

- [x] CHK029 Is the CLAUDE.md wording specified for both auth values? [Clarity, Spec §FR-010] — contract "Generated CLAUDE.md".
- [x] CHK030 Is the compose-row condition defined without a hand-maintained list drifting from the Makefile? [Consistency] — "exactly the Makefile's compose-up condition".
- [x] CHK031 Is the exact expected items_crud layout specified for all four auth × http-client combinations? [Completeness, Spec §FR-009] — plan + contract; T031 cases.
- [x] CHK032 Are README contents enumerated (blocks, options, flags, gate counts and their source)? [Completeness, Spec §FR-011] — T033.
- [x] CHK033 Is the text catalog column order and empty value specified? [Clarity, Spec §FR-001] — contracts/cli-catalog-text.md.

## Golden change control

- [x] CHK034 Are all intended default-output changes enumerated so any other golden diff is a defect? [Completeness, Spec §FR-013]
- [x] CHK035 Is the regeneration command (name, module, exclusions) specified? [Clarity] — T034 / CLAUDE.md "Working on templates".
- [x] CHK036 Is it required that the PR lists the changed golden files and states the regeneration is intentional? [Traceability, Spec §FR-013] — T034, T038.
- [x] CHK037 Is the lockfile impact stated? [Dependency] — no new imports; T035 expected no diff.

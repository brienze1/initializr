# Requirements Quality Checklist: CLI contract, generated output, security

**Purpose**: Unit tests for the requirements of INIT-001 — agent-facing CLI contract, generated-repository
correctness / "only what was selected", and security of generated output. Run before `/create-tests`.
**Created**: 2026-11-16
**Feature**: [spec.md](../spec.md) · [cli contract](../contracts/cli.md) · [generated repo](../contracts/generated-repo.md)
**Depth**: standard · **Audience**: implementer / PR reviewer

## Requirement Completeness — CLI contract

- [x] CHK001 Is a JSON success schema defined for every command (`catalog`, `new`, `version`)? [Completeness, Spec §FR-001/003/010] — contracts/cli.md defines all three.
- [x] CHK002 Is the error envelope defined, including how multiple simultaneous input errors are reported? [Completeness, Spec §FR-005/006] — `error` + `details[]` in contracts/cli.md.
- [x] CHK003 Are exit codes enumerated per error class with no class mapping to two codes? [Clarity, Spec §FR-007] — 0/1/2/3/4 table.
- [x] CHK004 Is a schema-stability policy defined (what bumps `schemaVersion`)? [Gap → fixed] — added "Output conventions" in contracts/cli.md (breaking changes only; unknown fields ignored).
- [x] CHK005 Is text-mode output specified for success, not only for errors? [Gap → fixed] — `Created/Would create … files` + `Next steps:` block in contracts/cli.md.
- [x] CHK006 Is terminal behaviour (colour, spinners, TTY vs pipe) specified so agents get stable text? [Gap → fixed] — no ANSI, identical on TTY and pipe.
- [x] CHK007 Are default values for every optional flag documented? [Completeness, Spec §FR-003] — flag table in contracts/cli.md (`--dir`, `--entrypoint`, `--with`, `--dry-run`, `--force`, `-o`).

## Requirement Clarity — dry run, force, rollback

- [x] CHK008 Is it explicit that dry-run output is identical in shape to a real run and lists overwrites? [Clarity, Spec §FR-004] — "same shape … `dryRun: true`"; edge case "dry run + force".
- [x] CHK009 Is the scope of `--force` bounded (which files may be overwritten, which must be untouched)? [Clarity, Spec §FR-008] — only generated paths; others untouched.
- [x] CHK010 Is rollback scope defined precisely, including the asymmetry for files overwritten under `--force`? [Clarity, Spec §FR-009] — created files/dirs removed; overwritten files not restored and reported in `details` (contracts/cli.md, research R6).
- [x] CHK011 Is "non-empty target" defined unambiguously (hidden OS files)? [Clarity, Spec §Edge Cases] — `.DS_Store`-only counts as non-empty.
- [x] CHK012 Are list orderings in JSON output specified so results are deterministic? [Clarity] — `integrations` and file lists sorted, slash-separated relative paths.

## Requirement Consistency

- [x] CHK013 Do the spec's "every supported combination" (FR-022, SC-001) and the gate matrix agree on what "supported" means? [Conflict → fixed, Spec §FR-030] — all 16 supported; `make validate` gates 6, `make gate-full` all 16 and is required before merge/release.
- [x] CHK014 Is the error-class vocabulary consistent across spec (FR-007), data-model (`ErrorClass`) and the contract? [Consistency] — `invalid_input`, `target_conflict`, `filesystem`, `internal` everywhere.
- [x] CHK015 Is the "no CI in generated repos" decision consistent with the generated `/implement-task` flow? [Consistency, Spec §FR-018b/FR-024] — the command ends at an open PR with a local validate + bdd gate.

## Scenario Coverage — generated repository

- [x] CHK016 Is "nothing for unselected blocks" broken down into checkable categories? [Measurability, Spec §FR-017] — code, configuration, dependency, test, fake, documentation, skill; `[block]` paths in contracts/generated-repo.md; T025.
- [x] CHK017 Is the effect of each integration on the example flow specified in observable terms? [Clarity, Spec §FR-013–016] — table/row, cache key + TTL, event payload, outbound request/response (data-model.md B).
- [x] CHK018 Is the order of effects in the create flow defined? [Clarity] — research R10: validate → outbound → store → publish.
- [x] CHK019 Are partial-failure requirements defined for each integration (outbound down, cache down, publish fails after store)? [Gap → fixed, Exception Flow] — 502 nothing stored (FR-016); cache failures non-fatal (FR-014); publish failure → 500, change stays stored, outbox noted (FR-015).
- [x] CHK020 Are health-check semantics specified (liveness vs dependency probing)? [Gap → fixed, Spec §FR-012] — liveness only.
- [x] CHK021 Is list behaviour specified (ordering, pagination)? [Gap → fixed, Spec §FR-012] — newest first, no pagination in v1.
- [x] CHK022 Is schema management for Postgres specified including when migrations run? [Completeness, Spec §FR-013] — versioned up/down SQL, applied on startup and by make target.
- [x] CHK023 Are local-runtime requirements bounded so tests never depend on containers? [Clarity, Spec §FR-018a] — compose only for selected services; suite must not depend on it.
- [x] CHK024 Is the content of the AI workspace specified in checkable terms? [Measurability, Spec §FR-023–027, SC-005] — required `CLAUDE.md`/README sections and "every referenced skill/command exists".
- [x] CHK025 Are derived identifiers (issue prefix, repo slug) defined with deterministic rules and fallbacks? [Clarity] — research R11 (`TASK` fallback; no `--repo` for non-GitHub modules).

## Edge Case Coverage

- [x] CHK026 Are input-normalisation rules defined (duplicates, case, default entrypoint)? [Edge Case, Spec §Edge Cases] — case-insensitive, de-duplicated, `api` default.
- [x] CHK027 Are invalid target states covered (missing parents, path is a file, unwritable)? [Edge Case] — created / exit 4 / exit 4.
- [x] CHK028 Are template-integrity failure modes (base/overlay path collision) defined? [Edge Case] — internal error at render; `template_integrity.feature` guards in CI.
- [x] CHK029 Is path-traversal from template content into locations outside the target addressed? [Coverage] — not applicable: template paths are embedded at build time and validated by `template_integrity.feature`; only `--dir` is user input and it is the intended destination.

## Non-Functional — security of generated output

- [x] CHK030 Are accepted JWT algorithms specified, with `none`/HMAC explicitly rejected? [Gap → fixed, Spec §FR-012a] — RS256/ES256 only.
- [x] CHK031 Are time-claim rules (`exp`, `nbf`, clock skew) specified? [Gap → fixed, Spec §FR-012a] — enforced, 30 s skew.
- [x] CHK032 Are issuer/audience validation requirements specified? [Gap → fixed, Spec §FR-012a] — validated when `JWT_ISSUER`/`JWT_AUDIENCE` set.
- [x] CHK033 Is the scope claim format specified? [Gap → fixed, Spec §FR-012a] — space-delimited `scope`; `items:read` / `items:write`.
- [x] CHK034 Are key-set caching, rotation and unavailability behaviours specified? [Gap → fixed, Spec §FR-012a] — 10 min cache, one refetch on unknown `kid`, 503 when no key set loads.
- [x] CHK035 Is there a requirement that tokens / Authorization headers are never logged? [Gap → fixed, Spec §FR-012a].
- [x] CHK036 Is "no secrets" made measurable for generated files and test fixtures? [Measurability, Spec §FR-018, Constitution VI] — names + local defaults only; per-run in-memory test keys; T025 scans for key/token literals.
- [x] CHK037 Is the compose default password explicitly classified as a local-development default rather than a secret? [Assumption, contracts/generated-repo.md] — documented.
- [x] CHK038 Are generated file permissions specified? [Gap → fixed] — `0644` files, `0755` dirs and `.specify` shell scripts.

## Non-Functional — performance and offline

- [x] CHK039 Is generation time quantified? [Clarity, Spec §SC-002] — < 2 s, measured by T086.
- [x] CHK040 Is "no network to generate" testable? [Measurability, Spec §FR-031] — T024 runs generation with `GOPROXY=off` and proxies unset.

## Dependencies & Assumptions

- [x] CHK041 Are prerequisites for the generated repo (Go, container runtime only for compose, network for first module download) stated? [Assumption, Spec §Assumptions, quickstart.md].
- [x] CHK042 Is the JWT issuer's position (external to the generated service) stated? [Assumption, Spec §Assumptions].

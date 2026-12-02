# Automation & Supply-Chain Requirements Checklist: INIT-008 dependency refresh

**Purpose**: Unit tests for the requirements covering workflow permissions and token scope, PR lifecycle,
failure/restore behaviour of the lockfile tool, vulnerability gating, and toolchain policy.
**Created**: 2026-12-02
**Audience**: PR reviewer · **Depth**: standard · **Feature**: [spec.md](../spec.md)

## Requirement Completeness

- [x] CHK001 Are the workflow's token permissions enumerated exactly, with nothing broader than needed? [Spec §D7,
  §FR-006]. contents/pull-requests/actions write only, and `actions: write` is limited to the refresh workflow
  (Clarifications).
- [x] CHK002 Is the credential source specified, with no long-lived secret involved? [Spec §D7, contracts]. Only
  `GITHUB_TOKEN` via the `GH_TOKEN` env, so constitution VI holds.
- [x] CHK003 Are triggers fully specified (schedule time and timezone, manual dispatch)? [Spec §D7]. Cron
  `0 6 * * 1` UTC plus `workflow_dispatch`.
- [x] CHK004 Is the no-change outcome defined? [Spec §D7, US2 AS1]. Exits successfully with `nothing to refresh`.
- [x] CHK005 Is what the workflow may commit bounded? [contracts step 4, plan BDD scope guard]. Only `templates/go`,
  never `.github/`.
- [x] CHK006 Is the PR body content defined? [Spec §FR-009, contracts/lockfiles-cli.md report format].
- [x] CHK007 Are the tool's flags, exit status and output lines documented? [contracts/lockfiles-cli.md].

## Requirement Clarity

- [x] CHK008 Is "latest compatible version" defined unambiguously? [Spec §D1]. `@latest` within the major version
  under the `go`/`toolchain` pins, direct requires only.
- [x] CHK009 Is "affects called code" defined in measurable terms? [Spec §D4, research R3]. govulncheck source-mode
  exit status 3.
- [x] CHK010 Is "held back" defined, with the reason captured? [Spec §D2, data-model heldBack].
- [x] CHK011 Is the seed rewrite scoped precisely (which lines change, which never do)? [Spec §D3, §D10,
  data-model seed].

## Requirement Consistency

- [x] CHK012 Is the brief's "workflow runs validate and gate-full" reconciled with the dispatch design? [Spec
  Clarifications, §D9]. The owner chose dispatch, so the gates run once, as the required CI on the PR head.
- [x] CHK013 Is the ordinary-mode behaviour consistent between FR-001, D3 and D5? [Spec §FR-001, §D3, §D5]. The seed
  rewrite runs in both modes and is a no-op on today's tree; FR-001 is worded "on today's tree".
- [x] CHK014 Are the required check names consistent with branch protection? [research R4]. `validate` and
  `gate-full` job names in `ci.yml` are unchanged.

## Scenario & Edge Case Coverage

- [x] CHK015 Is the PR-creation-refused path specified? [Spec §D8, §FR-008, US2 AS4].
- [x] CHK016 Is at most one open PR guaranteed, including the merged/closed-between-runs case? [Spec §SC-005, edge
  cases, research R6].
- [x] CHK017 Are human commits on the bot branch addressed? [Spec edge cases]. They are overwritten by design, and
  the PR body warns.
- [x] CHK018 Is a redundant CI run on an unchanged PR avoided? [Spec edge cases, contracts step 3b].
- [x] CHK019 Is `main` moving under a strict-protected PR addressed? [Spec edge cases]. Through "Update branch" or
  the next weekly rebuild.
- [x] CHK020 Are network/proxy/vuln-DB failures addressed? [Spec edge cases]. The run fails and the tree is restored.
- [x] CHK021 Is a module needing a newer Go addressed without violating the toolchain policy? [Spec §D2, §D10].
- [x] CHK022 Is a called stdlib vulnerability addressed? [Spec edge cases]. The run fails, and a toolchain bump is a
  separate task.
- [x] CHK023 Is an interrupted local run addressed? [Spec edge cases]. Recovered by git restore, the same as today.

## Recovery

- [x] CHK024 Are restore-on-failure requirements defined for every state the tool mutates? [Spec §D4a, §FR-004a].
  Both `modules/` and `go.mod.tmpl`.
- [x] CHK025 Is rollback of a bad merged refresh described? [Spec edge cases]. Revert the merge, then pin the seed.

## Acceptance Criteria Quality

- [x] CHK026 Are success criteria objectively measurable? [Spec §SC-001–005]. Percentages, zero-diff, at most one
  PR, zero manual steps.
- [x] CHK027 Does every FR map to a validation path (BDD or quickstart)? [plan BDD table, quickstart 1–7]. Covered
  by the analysis coverage table, 12/12.

## Dependencies & Assumptions

- [x] CHK028 Is the dependency on the repository Actions-PR setting recorded with an owner and blast radius? [Spec
  Assumptions, §D8]. The repository owner decides. It doesn't block implementation, and only SC-004's "zero manual
  steps" depends on it.
- [x] CHK029 Is the reliance on no new third-party actions stated? [plan Constraints]. Only `actions/checkout@v4` and
  `actions/setup-go@v5`, already used by `ci.yml`.

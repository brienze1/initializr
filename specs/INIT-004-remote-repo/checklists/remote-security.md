# Remote & Security Requirements Checklist: INIT-004 Remote repo creation

**Purpose**: Unit tests for the requirements. Is credential handling, remote failure and rollback, and the agent
contract for `--git`/`--github` specified completely, clearly and consistently?
**Created**: 2026-12-02
**Audience / depth**: PR reviewer, standard depth
**Feature**: [spec.md](../spec.md) · [contracts/cli-remote.md](../contracts/cli-remote.md) · [research.md](../research.md)

## Credential handling

- [x] CHK001 Are all places the token must never appear listed exhaustively (disk, git config, remote URL, logs, stdout, stderr, fixtures)? [Completeness, Spec §FR-005, SC-003]: yes, FR-005 plus SC-003.
- [x] CHK002 Is the token's source unambiguous, including precedence when both variables are set? [Clarity, Spec §FR-005, Edge Cases]: `GH_TOKEN` then `GITHUB_TOKEN`.
- [x] CHK003 Is the behaviour for an empty or whitespace-only token variable defined? [Edge Case, Spec §Edge Cases]: added in this pass; it counts as unset.
- [x] CHK004 Is it specified over which transports the token may be sent (HTTPS only, never plain http or local paths)? [Clarity, Spec §Edge Cases, research R1]: added in this pass.
- [x] CHK005 Is it documented where the token can be sent when the API base URL is overridden, and who controls that override? [Assumption, Spec §Assumptions, FR-014]: added in this pass; environment only.
- [x] CHK006 Is it specified that error messages and error details never echo the token, including messages derived from API responses? [Completeness, contracts/cli-remote.md "Errors"]: "Error messages never contain the token".
- [x] CHK007 Is the requirement that BDD fixtures use a fake token, and that no scenario touches real GitHub, written down? [Completeness, Spec §Assumptions, plan Constitution VI]
- [x] CHK008 Does the spec state that the credential-free `origin` URL is checked after a successful run? [Measurability, Spec §US2-5, FR-002]

## Remote failure handling & rollback

- [x] CHK009 Is the rollback scope ("everything this run created", `.git` included, pre-existing files kept) defined without ambiguity? [Clarity, Spec §FR-011, Clarifications]
- [x] CHK010 Is the behaviour defined for every post-write failure point (commit, create, push)? [Coverage, Spec §FR-011, US3-5/6]
- [x] CHK011 Is the remote cleanup outcome reporting specified for both success and failure, with exact wording? [Clarity, Spec §FR-011, contracts "Errors"]: `deleted <repo>` / `failed: delete <repo> by hand`.
- [x] CHK012 Is the limit of rollback for files that `--force` overwrote stated? [Edge Case, Spec §Edge Cases, Assumptions]
- [x] CHK013 Is the ordering defined so that every non-`remote` failure happens before anything is written or created? [Consistency, Spec §FR-006/FR-010, research R8]
- [x] CHK014 Are timeouts and the retry policy for GitHub calls quantified? [Clarity, Spec §FR-017]: 30 s, no retries.
- [x] CHK015 Are the mappings for rate limiting, 5xx, unreachable API and unexpected statuses defined? [Coverage, Spec §FR-017, contracts "GitHub API calls"]
- [x] CHK016 Is the behaviour of an interrupted run (signal mid-push) addressed? [Gap → resolved, Spec §Assumptions]: explicitly no rollback; recovery documented.
- [x] CHK017 Is the case "token may create but not delete repositories" covered, so a failed cleanup is surfaced and never hidden? [Edge Case, Spec §Edge Cases, US3-6]

## Agent contract (exit codes, classes, dry run)

- [x] CHK018 Does every failure in the spec map to exactly one class and exit code? [Consistency, Spec §FR-008/009/010, SC-004, research R6]
- [x] CHK019 Is each error code unique and assigned to one origin? [Traceability, research R6]: the INIT-4xxxx range avoids collisions with INIT-011.
- [x] CHK020 Is the `field` value specified for every new error (`github`, `visibility`, `git`)? [Completeness, Spec §US3, FR-004/008/010]
- [x] CHK021 Are the JSON result additions specified with their presence rules (only when requested, `commit` omitted in a dry run)? [Clarity, Spec §FR-012/013, contracts "Success"]
- [x] CHK022 Is it stated that output without the new flags stays identical, and that `schemaVersion` stays "1"? [Consistency, Spec §FR-012, SC-005]
- [x] CHK023 Is it unambiguous which network calls a dry run may make (read-only `GET`s only) and that it requires the token? [Clarity, Spec §FR-013, Clarifications]
- [x] CHK024 Do dry-run failures match the real run's codes, so an agent can rely on the preview? [Consistency, Spec §US4-2]
- [x] CHK025 Is text-mode output specified for success, dry run and errors? [Completeness, Spec §FR-016, Edge Cases]
- [x] CHK026 Are the flag interaction rules complete (`--github` implies `--git`, `--visibility` requires `--github`, default `private`)? [Completeness, Spec §FR-002/003]
- [x] CHK027 Are the owner/name validation rules precise enough to test (lengths, characters, reserved names)? [Measurability, Spec §FR-004]
- [x] CHK028 Is the user-versus-organization choice defined, including case-insensitivity and the org-not-found outcome? [Clarity, Spec §FR-007, research R9]

## Dependencies & assumptions

- [x] CHK029 Is the `git` binary dependency of the BDD fake remote, and its absence from the production path, documented? [Assumption, research R1]
- [x] CHK030 Are the out-of-scope items (other forges, branch protection, label seeding, custom branch) explicit? [Scope, Spec §Assumptions]

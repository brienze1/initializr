<!--
Sync Impact Report
- Version change: (template) → 1.0.0
- Principles defined: I. Agent-First CLI · II. Green on Arrival · III. Architecture Skills Are Law ·
  IV. BDD-First · V. Only What Was Selected · VI. No Secrets in Output
- Added sections: Technology & Distribution Constraints, Development Workflow, Governance
- Removed sections: none
- Templates:
  ✅ .specify/templates/plan-template.md — Constitution Check gates filled in (I–VI)
  ✅ .specify/templates/tasks-template.md — tests line now cites principle IV, Vitest reference removed
  ✅ .specify/templates/spec-template.md — no change needed
  ✅ CLAUDE.md — consistent (block-based skills, BDD-first, task flow)
- Deferred TODOs: none
-->

# initializr Constitution

## Core Principles

### I. Agent-First CLI

- Every command MUST be fully usable without a human: it MUST NOT prompt, and missing input is an error naming
  every missing field.
- Every command MUST offer JSON output with a versioned schema; errors MUST be structured (code, message, field)
  and use distinct non-zero exit codes per error class.
- Commands that write MUST offer a dry run that writes nothing.
- initializr MUST ship as a single self-contained binary: generating a repository needs no container runtime and
  no network access (templates and skills are embedded).
- CLI (and later MCP) entrypoints are thin adapters onto the same controllers — no logic lives in an entrypoint.

Rationale: AI agents are a primary user; a prompt or prose-only output makes the tool unusable for them.

### II. Green on Arrival

- Every supported block combination MUST produce a repository that builds and passes its own `make validate` and
  BDD suite immediately, with zero manual edits.
- This is enforced by a generate → build → test gate in initializr's own test suite; a template change that breaks
  any covered combination fails the build.

Rationale: a generated repo that is red on day one teaches the AI session (and the human) the wrong baseline.

### III. Architecture Skills Are Law

- initializr itself and every Go template follow the custom 4-layer Clean Architecture (domain, application,
  integration, infrastructure) defined in the Go skill set. Dependencies point inward only.
- When code and a skill disagree, the code is wrong. "Existing pattern", "too many files" or "later" never exempt
  a violation.
- Skills are loaded per block (see `CLAUDE.md`), never all at once.

Rationale: the product's promise is that people who cannot code still get correct architecture; that only holds if
the rules are absolute in the tool and in what it emits.

### IV. BDD-First

- Scenarios are written first and proven red before implementation, then made green, then the full suite stays
  green.
- Only the outermost boundary is faked (filesystem root, external APIs, databases, queues, clock); persistence,
  services, use cases and controllers are never mocked.
- Step definitions form a generic, reusable catalog.
- Unit tests exist only for domain logic and `pkg/` helpers; everything else is covered by BDD.

Rationale: behaviour-level tests survive refactors and are the executable contract an AI session works against.

### V. Only What Was Selected

- A generated repository MUST contain nothing — code, dependency, configuration, test, fake, documentation, skill —
  for a block that was not selected.
- Skills and commands are organized per language; language-neutral parts (Spec Kit, issue flow) exist once and are
  shared.
- initializr's own repository uses the Go skill set from the same single source shipped to generated repos; a drift
  check in validation fails when they differ.

Rationale: unused code and irrelevant skills mislead AI sessions and bloat context.

### VI. No Secrets in Output

- Tokens, passwords and credentials MUST NOT be written into generated repositories, logs, test fixtures or commits.
  Configuration holds names and local-development defaults only.

Rationale: generated repos are pushed to remotes and read by agents; a leaked secret spreads instantly.

## Technology & Distribution Constraints

- initializr is written in Go wherever possible; there is no UI.
- Distribution: `go install` and release binaries now; Homebrew (GoReleaser `homebrew_casks`) as a follow-up.
- Generated Go repos use the stack fixed by the Go skill set (Fiber, GORM, godog, the `pkg/` helpers).

## Development Workflow

- Tasks are GitHub issues with an `INIT-NNN` id; one branch per task; flow
  `/research-task → /spec-task → /create-tests → /implement-task`.
- `main` is PR-only. `/refactor-diff` runs until clean before a PR; `make validate` is the final gate.

## Governance

- This constitution supersedes other practices. Amendments are made by pull request that updates this file and
  every dependent template (`.specify/templates/*`, `CLAUDE.md`) in the same change.
- Versioning: MAJOR for removing or redefining a principle, MINOR for adding a principle or materially expanding
  one, PATCH for wording.
- Every plan's Constitution Check answers each principle (✅, or ❌ with justification in Complexity Tracking); every
  review checks compliance.

**Version**: 1.0.0 | **Ratified**: 2026-11-16 | **Last Amended**: 2026-11-16

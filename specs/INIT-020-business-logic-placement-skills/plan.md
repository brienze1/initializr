# Implementation Plan: Skills that keep business logic out of persistence

**Branch**: `init-020` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-020-business-logic-placement-skills/spec.md` (issue #40 and its two
correcting comments)

## Summary

This change tightens the Go skills and the `refactor-diff` command that initializr ships, and brings the shipped code
in line with them:

1. **Skills** (`templates/go/claude/skills/`):
   - **`core/persistence.md`**:
     - Anti-Pattern 3 lists five shapes; BAD 5 is a transition or change set handed to persistence.
     - The GOOD example: the entity changes itself, the service saves it (lock, then change, then save for atomic
       changes), and persistence is generic, with `Create`/`Update`/`UpdateAll` taking entities.
     - The "no operation vocabulary" bullets are added.
     - New Rule 13 requires inline queries and log maps.
     - The Rule 10 scopes bullet is removed.
     - Rule 11 allows the builder's locking clause.
     - The checklist is extended.
   - **`core/entities.md`**: Rule 5 is rewritten so that entities own state changes, criteria and atomic decisions,
     anemia is defined across every layer, and the no-methods allowance is narrowed. Anti-Pattern 2 also names
     persistence.
   - **`core/pkg-logger.md`**: a key rule that log field maps are written inline.
   - **`core/architecture.md`**: principle 1 also names persistence, and principles 12 and 13 are new.
   - **`blocks/sql/models.md`**: the scopes bullet and the `ActiveScope` example are removed. The file gains the
     transaction adapter how-to (transaction carried in the context), the locking read with `clause.Locking` (ignored
     by the in-memory SQLite), and a model rule: convert only, with `autoCreateTime:false` / `autoUpdateTime:false`.
2. **Commands**:
   - `templates/go/claude/commands/refactor-diff.md.tmpl` gets a mandatory cross-layer pass as a new step, and the
     report lists its results.
   - initializr's own `.claude/commands/refactor-diff.md` gets the same pass.
3. **Shipped code** (the templates' Go payloads):
   - `pkg/http/client.go` logs with inline field maps.
   - The item persistence (SQL and in-memory) and the worker job lock write cache keys and the lock value inline.
   - The SQL item `Update` writes the whole entity row.
   - The SQL item model turns off GORM's automatic timestamps.
   - The generated SQL suite gains an update scenario proving that `updated_at` comes from the entity's clock.
4. **Sync and golden**:
   - `make sync-skills` copies the skills into `.claude/skills/`.
   - The six changed default files get new checksums in `test/integration/testdata/golden/default.sha256`.

Wording source: the user-level skills named in the issue, rewritten so they name no vendor and use the template's
numbering. The decisions are in [research.md](research.md). The exact phrases the BDD suite checks are in
[contracts/skill-text.md](contracts/skill-text.md).

## Technical Context

**Language/Version**: Go (initializr and generated repositories, as pinned in `go.mod` and the lockfiles). Most of the
deliverable is Markdown skill text.

**Primary Dependencies**:

- godog for the BDD suite;
- in generated repositories with a SQL database: GORM and `glebarez/sqlite`, the in-memory BDD substitute.
  `glebarez/sqlite` v1.11.0 drops `clause.Locking` (see `sqlite.go`, the `"FOR"` clause builder), so a locking read
  stays portable.

**Storage**: N/A for initializr. In generated SQL repositories, the `items` table keeps the same columns; only who sets
the timestamps changes.

**Testing**:

- initializr's own suite: `make bdd-fast` for the skill-text and shipped-code features, `make bdd` for `@gate`, and
  `make gate-full`.
- Each generated repository's own suite, through the gates.

**Target Platform**: macOS and Linux developer machines, and GitHub Actions. No Docker.

**Project Type**: CLI code generator with embedded templates.

**Performance Goals**: N/A.

**Constraints**:

- Core skills name no vendor. The `vendor_terms.json` fixture bans GORM and SQLite terms unless postgres or mysql is
  selected.
- Skills stay identical to `.claude/skills/` (drift check).
- The golden output is changed on purpose only.
- No import changes, so the lockfiles are unchanged. `make templates-gomod` is not needed. `go mod tidy` in the gate
  proves it.

**Scale/Scope**:

- 5 skill files and 2 command files.
- 5 Go template files (`client.go`, sql `item.go`, sql `model/item.go`, memory `item.go`, `job_lock.go`) and 1
  generated feature template.
- 6 golden checksums.

## Constitution Check

- [x] **I. Agent-first CLI**: ✅ the CLI surface, JSON output, exit codes and dry run are unchanged.
- [x] **II. Green on arrival**: ✅ the changed Go payloads are covered by `@gate`: postgres, mysql and redis cover the
  SQL item persistence and model, and redis covers the memory and SQL cache variants. `@gate_full` covers the worker
  combinations with redis (`job_lock.go`) and gin. The new generated update scenario runs inside every SQL gate
  combination.
- [x] **III. Architecture skills**: ✅ no new Go file. Every edited payload stays in its layer: integration/persistence,
  integration/persistence/model, and `pkg/http`. The work is planned block by block (table below). The skills
  themselves are the change.
- [x] **IV. BDD-first**: ✅ the feature files are listed per requirement below and are written red first by
  `/create-tests`. They reuse existing generic steps (`the file … should (not) contain`, `no file under … should
  match`), so no new step definitions or unit tests are needed.
- [x] **V. Only what was selected**: ✅ the SQL how-to lives in the `sql` block's `models.md`, which is rendered only
  with a SQL database. Core skills stay vendor-neutral, and the existing `@vendor_neutrality` scenarios prove it. The
  drift check stays intact.
- [x] **VI. No secrets**: ✅ no credential handling is touched.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-020-business-logic-placement-skills/
├── spec.md
├── plan.md               # this file
├── research.md           # decisions R1–R9
├── data-model.md         # the rule set and the changed files, as entities
├── quickstart.md         # how to validate
├── contracts/
│   └── skill-text.md     # phrases each shipped file must / must not contain (what BDD asserts)
├── checklists/
│   ├── requirements.md
│   └── skill-rules.md    # produced by /speckit-checklist
└── tasks.md              # produced by /speckit-tasks
```

### Source Code (files this feature changes)

| Block (CLAUDE.md) | File | Change |
|---|---|---|
| Templates → Domain/Application/Integration skills (Markdown) | `templates/go/claude/skills/core/persistence.md` | AP3 with five shapes plus the GOOD example; "no operation vocabulary"; Rule 10 scopes bullet removed; Rule 11 allows locking; Rule 13 (inline); checklist |
| " | `templates/go/claude/skills/core/entities.md` | Rule 5 rewrite; AP2 names persistence |
| " | `templates/go/claude/skills/core/pkg-logger.md` | Key rule: field maps written inline |
| " | `templates/go/claude/skills/core/architecture.md` | Principle 1 names persistence; principles 12 and 13 |
| " | `templates/go/claude/skills/blocks/sql/models.md` | Scopes removed; models convert only, with auto timestamps off; transaction and locking how-to |
| Templates → commands | `templates/go/claude/commands/refactor-diff.md.tmpl` | New "Step 5 — Cross-layer pass (mandatory)"; verify and report renumbered to 6 and 7; the report includes the pass |
| Repo commands | `.claude/commands/refactor-diff.md` | Same step, keeping this repository's extra template-payload exclusion |
| Templates → Integration·Out (persistence + models) | `templates/go/blocks/sql/internal/integration/persistence/item.go.tmpl` | `"item:"+id` inline (3×); `Update` → `Model(&model.Item{}).Where("id = ?", item.Id).Select("*").Omit("created_at").Updates(model.NewItem(item))` |
| " | `templates/go/blocks/sql/internal/integration/persistence/model/item.go.tmpl` | `CreatedAt` tag `autoCreateTime:false`, `UpdatedAt` tag `autoUpdateTime:false` |
| " | `templates/go/base/internal/integration/persistence/memory/item.go.tmpl` | `"item:"+id` inline (3×) |
| " | `templates/go/blocks/worker/internal/integration/persistence/job_lock.go.tmpl` | `"jobs:lock:"+job` and `"locked"` inline |
| Templates → Packages | `templates/go/blocks/api/pkg/http/client.go.tmpl` | The three log calls carry `map[string]any{"method": …, "url": …, "headers": maskHeaders(…)}` inline; the `request` variable is removed |
| Templates → Tests (generated) | `templates/go/blocks/sql/test/integration/features/items/items_persistence.feature.tmpl` | New `@persistence_update` scenario |
| Sync | `.claude/skills/{persistence,entities,pkg-logger,architecture,models}.md` | `make sync-skills` |
| Tests | `test/integration/features/workspace/workspace_business_logic_rules.feature` (new) | Skill and command text (contract) |
| Tests | `test/integration/features/generate/generate_persistence_compliance.feature` (new) | Shipped code complies |
| Tests (data) | `test/integration/testdata/golden/default.sha256` | 6 checksums regenerated; `default.files` unchanged (no file added or removed) |

**Structure Decision**: no new directories. Two new feature files sit next to their peers: `workspace/` holds the
shipped-workspace content and `generate/` holds the generated-code assertions.

### BDD feature files that lock each requirement

| Requirement | Feature file / tag |
|---|---|
| FR-001…FR-007, FR-013 (persistence skill) | `workspace/workspace_business_logic_rules.feature` `@business_logic_persistence_skill`; vendor neutrality by the existing `generate/generate_vendor_neutrality.feature` |
| FR-006, FR-008 (SQL models skill) | `workspace/workspace_business_logic_rules.feature` `@business_logic_models_skill` |
| FR-009 (entities) | `@business_logic_entities_skill` |
| FR-010 (logger), FR-011 (architecture) | `@business_logic_logger_skill`, `@business_logic_architecture_skill` |
| FR-012 (shipped refactor-diff), FR-016 (repo refactor-diff) | `@business_logic_refactor_diff` (generated), `@business_logic_refactor_diff_repo` (`{{repo}}/.claude/commands/refactor-diff.md`) |
| FR-014 (shipped code) | `generate/generate_persistence_compliance.feature` `@persistence_compliance_*`; behaviour by the generated `items_persistence.feature` `@persistence_update` through `@gate` |
| FR-015 (drift and golden) | existing `workspace/skill_drift.feature` and `generate/golden_output.feature` (data regenerated) |
| Scope guard: unselected blocks unchanged | `@business_logic_scope_guard`: a default repository has no `models.md`; the `api`-only repository's `.claude/skills` has no `clause.Locking` |

## Complexity Tracking

No constitution violations.

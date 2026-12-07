---
description: "PR-diff scoped refactoring — refactors ONLY files changed in the current branch vs main, never touches untouched code"
---

Run a **PR-diff scoped** refactoring **yourself, in this session** — no sub-agents. Scope is **strictly limited** to
files changed in the current branch vs `main` (committed diff) **AND** any files with local uncommitted changes
(staged or unstaged). The two sets are unioned — every run recomputes both, so prior uncommitted refactor output
naturally feeds the next pass.

The block system, change discipline and review checklist this command relies on live in `CLAUDE.md`
("Skills — work in blocks" and "How to change code"). Follow them.

## Step 1 — Skills are loaded per block, not up front

Do **not** load every skill at the start. Compute the scope (Step 2), group the files by block (`CLAUDE.md` → Blocks
table), and load each block's skills when you enter that block (Steps 3–4). The baseline (`comments.md`,
`naming-conventions.md`, plus `architecture.md` for this run since file placement is in question) applies to every
Go block.

## Step 2 — Compute the scope

UNION of:

- **Committed PR diff:** `git diff --name-only $(git merge-base HEAD main)...HEAD`
- **Tracked local changes:** `git diff --name-only HEAD`
- **Untracked files:** `git ls-files --others --exclude-standard`

Keep `.go` files (and `test/integration/features/*.feature` when tests are in scope). Exclude `vendor/`, generated
`*_mock.go`, `.claude/`, `.github/`, `specs/`, and template payloads under `templates/` that are rendered for
*generated* repos — those follow the same skills but are checked by the generated repo's own suite.

## Step 3 — Group by block

Group the scope by block, in block order: Domain → Application → Integration·In → Integration·Out → Infrastructure →
Packages → Tests → Build. Skip blocks with no files in scope.

## Step 4 — For each block: load, scan, fix, test, then leave

1. **Load** that block's skills (only the sub-skills its files need) plus the baseline. Re-read them even if you read
   them earlier in the run — another block has been in context since.
2. **Scan** every file of the block against **every rule** of those skills, and write the findings down before fixing:
   ```
   - <file>:<line> — <skill>: <rule> — current: <what is there> — expected: <what the skill requires>
   ```
   Every violation is a finding — "existing pattern", "it works", "too many files" never excuse one. Also apply the
   `CLAUDE.md` review checklist (step-definition size, factory setters, …).
3. **Fix** the block's findings in 1–3 file batches — the minimum change, but **all** its cascading changes. A
   cascade that lands in another block's file is made now (load that file's skill just for that edit); a cascade
   that lands **outside the diff scope** is not made — log it as skipped-out-of-scope. If a skill's rule and example
   disagree, follow the rule and note it. Preserve behaviour.
4. **Test**: `make sort-imports`, then the tests touching the block (`go test ./...`, `make bdd TAG=@<tag>` when
   known). Red means the refactor broke something — fix the code, never weaken the test.
5. **Self-review** the block against its skills and the review checklist; fix anything left, then move to the next
   block.

## Step 5 — Cross-layer pass (mandatory, once per run)

The per-file scan cannot see logic that sits in the wrong layer. Run these checks over the whole scope and record
every result in the report, even when it finds nothing:

1. **Writes**: every persistence write takes an entity (or entities) and stores it. Any status, flag, timestamp or
   actor chosen inside persistence, and any `*Transition`/`*Changes` struct, operation enum or `New<Entity>Changes`
   builder passed into or living in persistence/models → the entity changes itself, the service saves it
   (`persistence.md` Anti-Pattern 3 BAD 2 and BAD 5, `entities.md` Rule 5).
2. **Criteria**: for every persistence query with business enums or time windows in its `WHERE`, is the criterion
   defined by the domain and passed in as plain filter values? If not → move it to the entity (`persistence.md`
   Anti-Pattern 3 BAD 3).
3. **Transactions**: for every transaction, is a business decision made inside persistence? → the service
   locks through the `Lock` port first, plain-finds, a pure domain function decides, the changed entities are saved
   (`persistence.md` Anti-Pattern 3 BAD 4, Rule 14).
4. **Thin entities**: for every entity with 0–1 methods, grep its status enums and fields in
   `internal/integration/persistence/` and `internal/application/`. A hit is an anemic entity (`entities.md` Rule 5).
5. **Inline**: no const/var/helper that only names a SQL fragment, column, lock, alias, cache key or log field map; no
   variable built only to be logged; no single-use intermediate that adds a line and nothing else (`persistence.md`
   Rule 13, `pkg-logger.md` Key Rules, `architecture.md` principle 12). No private function or method
   called from exactly one place: write it inline at its caller unless an exception of principle 12 applies (goroutine/`defer`/
   `recover()`, a per-case table or registration list, three or more nesting levels). `make bdd TAG=@single_use_self`
   runs the shipped `single_use_test.go` over this repository and lists what is left.
6. **Legacy shapes**: methods named after business events (`MarkStuckAsFailed`, `ApproveAndClear…`) or copied from a
   legacy service (`architecture.md` principle 13) → rename to the data operation and move the rule to the entity.
7. **Locks**: every row lock is a `usecase.Lock` method implemented in `internal/integration/persistence/lock.go` —
   the only file with the locking clause, `FOR UPDATE` only; every lock call is the first statement of its
   `InTransaction` (`test/unit/application/lock_first_test.go` green); every `Lock` method's doc comment names its
   competing writer, and a non-PK one its exact index (with `EXPLAIN` in the PR); no lock on a single-writer path, on
   another service's table, or held across an outbound call; no `…ForUpdate` find exists (`persistence.md` Rule 14).
8. **Path variables**: every HTTP path variable is declared once with its kind (`pathvar.New(varkind.<Kind>, name)`),
   validated in the route's middlewares (`Validate(code)` / `ValidateWith(refusal)`) and read typed with `Get(ctx)`.
   Findings: a `ctx.Locals(<path var>).(T)` assertion; `ctx.PathParam` outside `pathvar` and the context adapter; a
   controller that parses a path string; `Get` on a variable the route never validated; a kind kept in sync by an
   enum or an `if` chain instead of one value in `pkg/varkind` (`rest-router.md`, Path variables).

Fix what the pass finds with the Step 4 cycle (fix → test → self-review), inside the same diff-scope boundary.

## Step 6 — Verify and loop

Re-run Step 4 (load → scan) over the **whole** scope, block by block, then Step 5. Any violation left → fix it in that block. Repeat until a scan finds **zero**.
Stuck on the same finding 3 times → try another approach; after 5 attempts log it and continue, then revisit it in
the next verification pass.

## Step 7 — Final gate and report

1. `make validate` — must be green.
2. Write `REFACTORING_REPORT.md` (git-ignored, never committed):
   - scope (file list), findings fixed per layer with the skill/rule, findings skipped (out of scope / stuck) and why,
   - cross-layer pass results — each of the eight Step 5 checks with its findings or "none",
   - skill inconsistencies noticed (rule vs example, contradictions between skills, missing rules) — these are
     suggestions for improving `.claude/skills/`, not changes to make now,
   - final verdict: **CLEAN** or **NOT CLEAN** (with what remains).

## Rules

- **Hard scope boundary** — files outside the diff list are off-limits.
- **Fully autonomous** — no questions, no "shall I continue?", no pausing.
- **Zero tolerance** — the skills define what is right; the existing code is wrong until it complies. Partial
  compliance is non-compliance.
- **NEVER commit, stage, stash, reset, checkout or push.** Read-only git only. All changes stay in the working tree
  for the user (or `/implement-task`) to review.
- Safe inside `/loop`: each run re-reads the diff; once a run returns **CLEAN**, further runs are no-ops — stop the
  loop.

$ARGUMENTS

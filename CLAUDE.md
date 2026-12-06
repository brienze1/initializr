# Claude Code Rules for initializr

initializr is an **agentic project initializer**: a Go CLI (installed with Homebrew, no Docker) that generates
ready-to-code repositories — architecture skeleton, BDD suite with a working end-to-end example, `.claude/` skills and
commands, a `CLAUDE.md` and a `README.md` — and can create the remote repo and push the initial commit. It is driven
by humans or AI agents through the CLI (and, later, an MCP server over the same core). There is **no UI**.

The first generator is a **Go REST API** in our custom Clean Architecture. Later generators (Go gRPC, CLI, Lambda,
queue/Kafka consumers, then Java, frontend, mobile, …) plug into the same core.

Repo: `github.com/brienze1/initializr`. The design source of truth is the Spec Kit spec in `specs/`.

## Repository layout

```
initializr/
├── cmd/initializr/          ← CLI entry point (main.go)
├── assets.go                ← //go:embed all:templates
├── internal/                ← the CLI itself — Clean Architecture, see below
│   ├── domain/              ← catalog, blocks, generation request/plan/result
│   ├── application/         ← list-catalog and generate-project services
│   ├── integration/         ← controllers + DTOs (entrypoint), catalog/target persistence, renderer, validation
│   └── infra/               ← cobra commands (router role), presenter, properties, dependency factories
├── pkg/                     ← errs, logger
├── templates/
│   ├── shared/              ← language-neutral: Spec Kit files, speckit-* skills, github-issues
│   └── go/                  ← catalog.json, base/, blocks/<block>/, claude/{skills,commands,root}, modules/<lock key>/
├── scripts/                 ← lockfiles (make templates-gomod), sync-skills.sh, coverdir
├── test/integration/        ← Godog BDD suite — runs the real binary as a subprocess
├── test/unit/               ← domain + pkg unit tests
├── specs/<ID>-<slug>/       ← Spec Kit feature specs
├── .specify/                ← Spec Kit scripts/templates/constitution
└── .claude/                 ← commands, skills (Go skills are synced from templates/)
```

### Working on templates

- Every Go file in a template is `*.go.tmpl` (rendered with `[[ ]]` delimiters; `has "<block>"` tests the
  selection, `option "<name>"` returns a block option's value, e.g. `[[if eq (option "server") "gin"]]`). A `.tmpl`
  that renders empty is not written. Overlays add files; they never replace base files.
- Instance blocks (`instances: true`) render through `.Instances` (every instance), `.Databases` (the SQL family)
  and `.DynamoDbs`; `.PrimaryDb` is the first instance and `.ItemsStore` (`memory`, `sql` or `dynamodb`) names the
  store that holds the items. A path containing `__db__` renders once per SQL instance, `__dynamodb__` once per
  DynamoDB instance.
- Overlays: `blocks/<id>/` per selected block, `options/<option>/<value>/` per chosen option value (e.g.
  `options/server/gin/`); skills likewise under `claude/skills/{blocks,options}/`.
- Dependencies are locked per **atom** in `templates/go/modules/<atom>/{go.mod.lock,go.sum}`: the entrypoint with one
  value per option (`api.server-gin`), and that base plus one integration (`api.server-gin+redis`); an integration's
  own options stay on its atom, one atom per value (`api.server-gin+email.email-provider-smtp`). An integration
  whose dependencies change with the other add-ons (e.g. `otel`: the GORM plugin with a DB, redisotel with redis)
  declares `"pairs": true` in `catalog.json`, which adds **pair atoms**, base plus it plus one other add-on
  (`api.server-gin+otel+redis`); the renderer and the script both honour the flag. A generated repo's
  `go.mod`/`go.sum` starts as the union of its atoms, and generation then runs `go mod tidy` in the new repository
  (before the `--git` commit); when tidy cannot run (offline, no Go, 5-minute timeout) the repo keeps the union and the
  result carries an `INIT-48502` warning. After changing anything that affects imports or adding a block/option, run
  `make templates-gomod` (`scripts/lockfiles`): it resolves every atom against one shared set of versions and writes
  the atom lockfiles only — the gate's `go mod tidy` check proves every gated combination arrives tidy.
- The default output is pinned by `test/integration/testdata/golden/` (checksums, `go.mod`/`go.sum` excluded). Change
  it only on purpose, regenerating both files from a default `new go --name orders --module github.com/acme/orders`.
- Rendered Go is formatted with `go/format` by the renderer (a template that does not format fails generation with
  `INIT-16500`). Template Go must already be stable under the generated `make validate` (goimports, golines at 150,
  betteralign): write long calls one argument per line, conditional arguments on their own `[[- if]]` lines, and
  struct fields in betteralign order. The gate fails on any file `make validate` changes in a fresh repository.
- The Go skills' source of truth is `templates/go/claude/skills/`; run `make sync-skills` after editing them — the
  `@skill_drift` scenarios fail when `.claude/skills/` differs (core, blocks and the default option variants).
- `make bdd-fast` skips the generated-repo gates; `make bdd` runs the 6-combination `@gate`; `make gate-full` runs the
  other combinations (incl. gin) and must pass before merging.

## Go — Clean Architecture (strict)

Custom 4-layer Clean Architecture (**not** Uncle Bob's standard layout) with DDD:

- **Domain** — entities, enums, business rules. Depends on nothing.
- **Application** — use cases, services, adapter interfaces. Depends on domain only.
- **Integration** — entrypoints, DTOs, models, persistence, webservices, publishers.
- **Infrastructure** — startup, properties, dependency injection, wiring.

Dependencies point inward, always. Start at `.claude/skills/architecture.md` and follow the per-concern skill for
whatever you write. **The skills are law**: when code and a skill disagree, the code is wrong. No exemptions for
"existing pattern", "project convention", "too many files" or "later".

How this repo maps onto the layers:

- **Commands are declared once, bindings stay in infra.** Each controller-backed command's contract — name,
  description, inputs (flag, positional, kind, help, agent note, block option) and the handler calling the
  controller (which decodes with the command's payload error code) — is declared framework-free in `internal/integration/entrypoint/route/` (`route.Generate`,
  `route.Catalog`), the same place generated APIs declare their HTTP routes. `internal/infra/server/cli/` builds the
  cobra commands and `internal/infra/server/mcp/` builds the MCP tools from those declarations; neither writes a help
  text or an input list. Controllers in `internal/integration/entrypoint/controller/` keep the full controller pattern
  (validation, `ToEntity`, application adapter, error handler). cobra and the MCP SDK are imported only by
  `internal/infra/` and `cmd/`; `version` and `mcp` stay infra-only commands.
- The filesystem, embedded templates, `git` and the GitHub API are outer boundaries reached through adapter
  interfaces — implementations in `internal/integration/`, never called from use cases.
- **Generated repos follow the same rules.** Template payloads under `templates/` must themselves comply with the
  skills, and each generated repo's own BDD suite must pass.

## BDD-first

1. Write the Gherkin scenarios for the expectation (`bdd-feature-files.md`).
2. Run them and **prove they are red**. A scenario green before the code exists tests nothing.
3. Implement innermost layer outward until green.
4. Run the full suite — new and pre-existing scenarios — and keep it green.

Harness: `test/integration/` — `make bdd`, `make bdd TAG=@tag`. Only the outermost boundary is faked (filesystem
root, git remote, GitHub API, clock); persistence, services, use cases and entrypoints are never mocked. Only BDD
tests — no standalone unit tests unless a skill asks for them. Step definitions are a shared **generic** catalog:
reuse what exists in `test/integration/steps/`, extend it only generically.

## Skills — work in blocks, load per block

Skills are loaded **per block, never all at once**. A block is one area of the code with a small, fixed skill set.
Skills from another block are **never** relevant inside this one: editing `internal/domain/` never needs
`persistence.md`, `controllers.md` or `rest-router.md`.

### The rule (MANDATORY, every time you open or change a file)

1. **Find the file's block** in the table below (match by path, top to bottom, first match wins).
2. **Is that block's skill set loaded right now?** If not — you are switching blocks — **read that block's skills
   now**, before touching the file. Loading a skill earlier in the session does not count once you have worked in
   another block since; re-read it.
3. **Group the work by block.** Collect every file the task touches, group them by block, and do one block start to
   finish (all its files, then `make sort-imports` and the block's tests) before moving to the next. Ten domain files
   are one block — not ten trips back and forth.
4. **Block order**: Domain → Application → Integration·In → Integration·Out → Infrastructure → Packages → Tests →
   Build. (BDD-first still applies: red scenarios are written before code — the Tests block's skills are loaded for
   that step, then again at the end.)
5. Inside a block, load only the sub-skills its files use (e.g. Integration·Out with only persistence files →
   `persistence.md` + `models.md`, not `webservices.md`).

**Baseline for every Go block**: `comments.md`, `naming-conventions.md`. Add `architecture.md` only when creating a
new file or deciding where something goes.

### Blocks

| Block | Paths | Load | Never needed here |
|---|---|---|---|
| **Domain** | `internal/domain/**` | `entities.md`, `enums.md` | everything integration/infra/test |
| **Application** | `internal/application/**` | `usecases.md`, `services.md`, `adapters.md` (+ `entities.md` / `enums.md` when reading domain types) | controllers, DTOs, persistence, router, DI |
| **Integration·In** | `internal/integration/entrypoint/**` | `controllers.md`, `error-handler.md`, `dtos.md`, `adapters.md` | persistence, models, webservices, publishers, DI |
| **Integration·Out** | `internal/integration/persistence/**`, `webservice/**`, `publisher/**`, `integration/adapter/**` | per folder: `persistence.md` + `models.md` · `webservices.md` · `publishers.md`; plus `dtos.md`, `adapters.md` | controllers, error handler, router, DI |
| **Infrastructure** | `internal/infra/**`, `cmd/**` | `dependency-injection.md`, `properties.md`, `rest-router.md` (CLI/MCP wiring plays the router's role) | entities, use cases, persistence internals |
| **Packages** | `pkg/<name>/**` | `pkg-generic.md` + `pkg-<name>.md` if it exists | every `internal/` skill |
| **Tests** | `test/**` | `bdd-testing.md`, `bdd-feature-files.md`, `bdd-step-definitions.md`, `testing-setup.md`, `mock-generic.md` + `mock-<type>.md` per mock touched | layer skills (tests exercise behaviour, not layers) |
| **Build** | `Makefile`, `.github/**`, `.goreleaser.yaml` | `makefile.md` | all code skills |
| **Templates** | `templates/<type>/**` | treat the path *inside* the template as if it were this repo's and use that block (e.g. `templates/go-api/internal/domain/x.go` → Domain) | — |

## How to change code

- **Block by block** (above), innermost first.
- **Small batches inside a block**: 1–3 files per change/test cycle, so the tree is green and shippable at any point.
- **Minimum change, all cascades**: don't refactor unrelated code or add unrequested features, but when a change needs
  callers, imports, factories or tests updated, update **all** of them.
- **Rules beat examples**: if a skill's rule and its example disagree, follow the rule and mention the inconsistency.
- **Preserve behaviour** unless the task is to change it.
- After each batch of Go changes: `make sort-imports`, then the relevant tests. Final gate: `make validate`.
- Stuck on the same failure 3 times → try a different approach; after 5, stop and report it rather than looping.
- A failing test after a change is a code bug until proven otherwise — never weaken an assertion to go green.

## Review checklist (self-review every batch, and before pushing)

- Every changed file follows every rule of its routed skills — location, naming, dependency direction, patterns.
- No change beyond what the task needs; no rule left half-applied.
- Step definitions are generic and reusable; feature files follow Gherkin conventions; mocks only at the outermost
  boundary; scenarios cover success, failure, edge and scope-guard ("Y stays unchanged") cases.
- Step-definition files stay under the size limit in `bdd-step-definitions.md` (split when over ~200 lines).
- Dependency factory setters assign the received parameter to the singleton — they never call creation functions.

## Commands — the task flow

Tasks are **GitHub issues** on `brienze1/initializr`, handled with `gh` per `.claude/skills/github-issues.md`. Each
task has an id `INIT-NNN` in its issue title and one branch (the lowercased id, e.g. `init-008`):

```
/research-task → /spec-task → /create-tests → /implement-task
  (issue desc)     (specs/)     (red .feature)   (green code → push → PR → merge on green CI → release)
```

- `/research-task <issue>` — verify the issue against the code, resolve questions, rewrite the issue. No code.
- `/spec-task <issue>` — Spec Kit chain (specify → clarify → plan → tasks → analyze → checklist) into
  `specs/<INIT-ID>-<slug>/`, zero open questions, commit + push.
- `/create-tests <issue>` — red BDD features from the spec, commit + push to the task branch.
- `/implement-task <issue | description>` — fresh branch off `origin/main`, red → green, `/refactor-diff` until clean,
  push, PR, merge once CI is green (never merge red), then watch the automatic `v*` release (cut by `release.yml`
  once `main` CI passes) publish.
  It is this repo's `.claude/commands/implement-task.md`; a global command of the same name (no PRs) shadows it in
  the Skill tool, so the chain executes the repo file directly.
- `/refactor-diff` — refactor only the files changed vs `main` plus uncommitted work. Runs in-session, never commits.

Spec Kit skills (`speckit-*`) are also available directly.

## Conventions

- Work in a dedicated worktree branched from a **freshly fetched** `origin/main`. `main` is PR-only.
- Never commit `REFACTORING_REPORT.md` or other refactor artifacts.
- Build/validation targets follow `.claude/skills/makefile.md`.
- Never write tokens or credentials into generated repos, logs, fixtures or commits.
- Use Context7 for library docs (cobra, godog, go-git, go-github, the MCP Go SDK, GoReleaser, …) without being asked.

# Research: INIT-001 Go project generator CLI

Background research (distribution, agent CLI design, MCP, prior art) lives in
`docs/research/001-foundations.md`. This file records the technical decisions the plan depends on.

## R1. Template mechanism

- **Decision**: *Base + block overlays + `.tmpl` only where content depends on the selection.*
  - `templates/go/base/` — files every Go repo gets. Copied verbatim except for module-path rewriting.
  - `templates/go/blocks/<block>/` — files a block adds (e.g. `blocks/redis/internal/integration/cache/...`,
    `blocks/redis/test/integration/mock/redis_mock.go`). Copied only when the block is selected.
  - Any file in either tree ending in `.tmpl` is rendered with `text/template` and the suffix dropped. Used for
    files whose content varies by selection: item service, DI factories, properties, `go.mod`, `Makefile`,
    `docker-compose.yml`, feature files, `CLAUDE.md`, `README.md`, commands.
  - Go source files in templates are always stored as `*.go.tmpl`: a plain `.go` file under `templates/` would be
    compiled as part of initializr's own module (breaking `go build ./...`, vet and deadcode), a nested `go.mod`
    would exclude it but `go:embed` cannot embed another module's files, and every generated Go file needs the
    module path injected anyway (`[[.Module]]`). Non-Go files stay plain unless their content varies.
  - A `.tmpl` whose rendered output is empty (only whitespace) is not written — this is how a base file is
    excluded for a selection (e.g. the in-memory store when `postgres` is selected, the compose file when no
    service needs it).
  - Delimiters `[[` `]]` (not `{{ }}`): generated feature files use `{{var}}` step placeholders and Go code may
    contain `{{`.
  - The same relative path in base and an overlay is a build-time error in initializr's own tests (overlays add,
    they never replace).
- **Rationale**: Selectable blocks make a single compiling "golden skeleton" impossible without marker-stripping,
  which hides conditional code inside Go files and breaks tooling anyway. Overlays keep 90% of files as plain,
  reviewable Go; conditionals are confined to a known, small set of `.tmpl` files. Correctness of every
  combination is proven by the generate → build → test gate (constitution II), not by compiling the template tree.
- **Alternatives**: golden skeleton with `// initializr:block redis` markers (rejected: invalid Go between markers,
  confusing for skills/linters); everything `.tmpl` (rejected: no tooling on 100% of files); external engines
  (cookiecutter/copier: rejected, need Python — violates constitution I).

## R2. Embedding

- **Decision**: a root-level package file `assets.go` (package `initializr`) with
  `//go:embed all:templates` exposing an `embed.FS`; the integration-layer template store receives it via DI.
- **Rationale**: `all:` is required so dotfiles (`.claude/`, `.specify/`, `.gitignore`, `.env.example`) are
  embedded — without it, names starting with `.` or `_` are skipped. A root package is the only place that can
  embed `templates/` (embed patterns cannot use `..`).
- **Alternatives**: `embed` inside `internal/` (rejected: cannot reach repo root).

## R3. Single source for skills and commands (FR-028, FR-029)

- **Decision**:
  - `templates/go/claude/skills/core/` — Go core skills (architecture, layers, comments, naming, bdd-*, makefile,
    pkg-generic, pkg-errs, pkg-logger, mock-generic, `unit-testing.md` (new), …).
  - `templates/go/claude/skills/blocks/<block>/` — skills a block brings (`postgres`: `persistence.md`,
    `models.md`, `mock-database.md`, `pkg-dbutils.md`; `redis`: `pkg-redis.md`, `mock-redis.md`; `sqs`:
    `publishers.md`, `mock-sqs.md`, `pkg-aws.md`; `api`: `controllers.md`, `error-handler.md`, `rest-router.md`,
    `dtos.md`, `webservices.md`, `mock-api.md`, `pkg-http.md` (the API always calls the JWKS endpoint through a
    webservice tested against an HTTP mock); `http-client` brings no extra skill — it reuses the `api` ones).
  - `templates/shared/` — language-neutral: `.specify/` tree, `speckit-*` skills, `github-issues.md`.
  - `templates/go/claude/commands/*.md.tmpl` — task-flow commands rendered with repo slug and issue prefix; the
    generated `/implement-task` ends at an open PR (clarification Q4).
  - **Source of truth = `templates/`.** initializr's own `.claude/skills/` holds byte-identical copies of the Go core
    + all block skills + shared skills. `make sync-skills` copies templates → `.claude/skills/`; a BDD
    scenario (`@skill_drift`) fails on any difference and names the files.
  - Skills in initializr's own `.claude/skills/` that are **not** shipped (e.g. `mock-s3.md`, `pkg-tracer.md`,
    `mock-mongodb.md`, …) stay only in this repo until a block needs them; the drift check covers only shipped ones.
- **Rationale**: templates must be self-contained for `go:embed`; symlinks are not followed by `embed` and are
  unreliable on Windows. One direction of sync + a failing check is the simplest drift guarantee.
- **Alternatives**: `.claude/skills` as source embedded directly (rejected: embeds this repo's private commands and
  unshipped skills; mixes concerns).

## R4. CLI framework and output

- **Decision**: `github.com/spf13/cobra`, imported only in `internal/infra/server/cli/` (router role) and
  `cmd/initializr/`. Each cobra command parses flags into a request DTO, calls a controller, and hands the result or
  error to a presenter that prints text or JSON. Cobra's own interactive features are unused; `SilenceUsage` and
  `SilenceErrors` on so all errors go through the structured path.
- **Rationale**: de-facto standard (gh, kubectl), flag parsing + help + completion for free.
- **Alternatives**: urfave/cli v3, kong (fine, smaller ecosystems; no reason to deviate).

## R5. Validation rules

- **Decision**: project name `^[a-z][a-z0-9-]{1,48}[a-z0-9]$`; module path validated with
  `golang.org/x/mod/module.CheckPath`; block ids lower-cased and de-duplicated; unknown or `planned` block → invalid
  input.
- **Rationale**: names become folder, binary and service names; `x/mod` is the authoritative module-path check.

## R6. Atomic writes and rollback (FR-008, FR-009)

- **Decision**: build the full in-memory file plan first (render everything), then write. Before writing, record
  which target paths already exist. On any write error, delete files created in this run and directories created
  in this run (deepest first); never touch pre-existing paths. With `--force`, overwritten files are reported but
  not restored on failure (documented in the contract).
- **Rationale**: rendering cannot fail mid-write if it happens fully in memory first; only I/O can.

## R7. Generated repo stack (from the Go skills)

| Concern | Choice | Source |
|---|---|---|
| HTTP router | Fiber v2 | `rest-router.md` |
| Validation | go-playground/validator v10 | `rest-router.md` |
| JWT | lestrrat-go/jwx v2 (JWKS fetched through a use case + webservice, cached) | `rest-router.md` authorization validator |
| ORM | GORM + postgres driver; SQLite in-memory in BDD | `persistence.md`, `mock-database.md` |
| Migrations | golang-migrate v4 with embedded `iofs` source, run on startup + `make migrate-up/down` | clarification Q2 |
| Redis | go-redis v9; miniredis in BDD | `pkg-redis.md`, `mock-redis.md` |
| SQS | aws-sdk-go-v2 SQS publisher; SQS mock per skill | `publishers.md`, `mock-sqs.md`, `pkg-aws.md` |
| Outbound HTTP | `pkg/http` client wrapper; `httptest` server in BDD | `webservices.md`, `mock-api.md` |
| BDD | godog | `bdd-testing.md` |
| Local deps | compose: `postgres:17`, `redis:7`, `softwaremill/elasticmq-native` (SQS-compatible) | clarification Q1 |

## R8. go.mod / go.sum per selection

- **Decision**: *one lockfile pair per combination.* `templates/go/base/go.mod.tmpl` lists only the direct requires
  (pinned, conditional per block). `templates/go/modules/<key>/` (key = `api` + sorted integrations joined by `+`,
  e.g. `api+http-client+postgres`) holds the exact `go mod tidy` output (`go.mod.tmpl` with `[[.Module]]` and
  `go.sum`) for that combination; the renderer's last source overrides the base `go.mod`. `make templates-gomod`
  (`scripts/templates-gomod.sh`) regenerates all 16 by generating each repo and running `go mod tidy`.
- **Rationale**: merging per-block `go.sum` fragments is not equivalent to `go mod tidy` (indirect requirements and
  MVS versions differ per combination); recording tidy's own output is exact by construction, keeps generation offline
  and makes the gate's "`go mod tidy` is a no-op" check hold.
- **Trade-off**: lockfiles grow as 2^n with the number of integrations (16 today). When the catalog grows past a
  handful more integrations, switch to direct requires + `go mod tidy` in `make setup`.
- Generated `go.mod` carries `toolchain go1.27.4` (auto-downloaded) so `govulncheck` sees a patched standard library.

## R9. Generate → build → test gate (FR-030)

- **Decision**: BDD feature `test/integration/features/gate/generated_repo_gate.feature`. All 16 combinations are
  supported. Examples tagged `@gate` (run by `make validate`) cover the 6-combination matrix; examples tagged
  `@gate_full` cover the other 10 and run with `make gate-full` before release/merge. The `@gate` matrix: `api` alone; `api`+each integration alone (4); `api`+all four. Each example generates
  into a temp dir, then runs the generated repo's `make setup` (tools), `make validate`, `make bdd`, and asserts
  `go mod tidy` is a no-op. `make bdd` runs everything except `@gate_full`; `make bdd-fast` also excludes `@gate`
  for inner-loop work; `make validate` includes `@gate`; `make gate-full` runs `@gate_full`.
- **Rationale**: the only real proof of constitution II. Six combinations keep runtime bounded (~minutes with a warm
  module cache).

## R10. Example item behaviour

- **Decision**: resource `item` {id uuid, name 1–100 chars required, description ≤500 optional, createdAt,
  updatedAt}. Routes under `/v1/items`. Create flow: validate → (http-client) POST enrichment to
  `OUTBOUND_API_URL/v1/validate-item`; non-2xx or timeout → 502, nothing stored, no event → store
  (postgres or in-memory) → (sqs) publish `item.created` → 201. Read: (redis) cache-aside with 5-minute TTL keyed
  `item:<id>`. Update/delete: store → (redis) delete key → (sqs) publish `item.updated` / `item.deleted`.
- **Rationale**: deterministic order makes every effect assertable; outbound failure before persistence avoids
  partial state.

## R11. Derived identifiers for generated repos

- **Decision**:
  - Issue prefix: uppercase letters of the project name, first 6; fewer than 2 letters → `TASK`
    (`orders-api` → `ORDERS`, `x1` → `TASK`).
  - Repository slug for `gh --repo`: `<owner>/<repo>` when the module path is `github.com/<owner>/<repo>[/…]`;
    otherwise the commands omit `--repo` (use `gh`'s current-repo default) and `CLAUDE.md` says so.
- **Rationale**: deterministic, documented, editable by the user afterwards.

## R12. Exit codes and JSON envelope

- **Decision**: `0` success, `1` internal error, `2` invalid input, `3` target conflict, `4` filesystem error. JSON
  success on stdout: `{"schemaVersion":"1","command":"<name>","result":{…}}`; JSON error on stderr:
  `{"schemaVersion":"1","command":"<name>","error":{"code":"…","class":"…","message":"…","field":"…"}}`.
  Error codes follow `error-handler.md` / `pkg-errs.md` format with prefix `INIT`.
- **Rationale**: matches agent-CLI conventions (structured, stable, stderr for errors).

## R13. Agent context script

- The upstream `update-agent-context` script is not part of this Spec Kit install (`.specify/scripts/bash/` has no
  such script). `CLAUDE.md` is the agent context and is updated by hand in the implementation (layout section loses
  its _(planned)_ markers). This is a task, not an open item.

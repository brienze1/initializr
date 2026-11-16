# Research 001 — initializr foundations

Status: research for the first spec (Go REST API generator). Not a spec. Decisions marked **Recommend** are proposals
for the spec to confirm; **Open** items need a decision before `/speckit-specify`.

## 1. What we are building

A single Go binary, `initializr`, that a human **or an AI agent** runs to produce a repo that is ready for AI-assisted
development:

- an architecture skeleton (Go: our custom Clean Architecture),
- a BDD suite with a **working end-to-end example** entering at the consumer boundary (HTTP request for an API) and
  crossing every layer — controller → DTO → use case/service → entity → persistence → back,
- `test/` with unit and integration folders, each with a passing example,
- `.claude/` with skills and commands ready to use, a `CLAUDE.md` that describes *this generated repo* and routes the
  session to the right commands/skills, and a human `README.md`,
- optionally: the remote GitHub repo created and the initial commit pushed.

Goal for the end user: open the repo, start an AI session, ask in plain English, and the session builds things the
right way because `CLAUDE.md` + commands + skills force it.

No UI, no Docker. Distribution via Homebrew.

## 2. Prior art

| Tool | Takeaway for us |
|---|---|
| Spring Initializr | Closest concept. A **metadata model** (project types, options, dependencies) drives every client (web, IDE, curl). We should have the same: one catalog the CLI and MCP both read. |
| `gonew` (golang.org/x/tools) | Templates are **real, compilable Go modules**; generation = copy + rewrite the module path. No `.tmpl` soup. |
| gosod, goplt, gohatch | Go equivalents of cookiecutter: `text/template` over an `fs.FS` (works with `go:embed`), manifest of variables, render file *paths* and contents. |
| cookiecutter / copier | Copier's "update an existing generated repo when the template changes" is worth keeping in mind for later (not v1). |

## 3. Distribution — Homebrew

- **GoReleaser** builds the binaries and publishes the tap. Since GoReleaser v2.10 the `brews` (formula) section is
  deprecated in favour of **`homebrew_casks`**, and v2.16 makes `goreleaser check` fail on deprecated keys — so use
  casks from day one.
- Cask caveats: casks are **macOS-only** (Linux Homebrew users lose the tap), and an unsigned binary gets the macOS
  quarantine flag — projects strip it with a cask post-install hook, or we sign/notarize later.
- **Recommend**: tap `brienze1/homebrew-tap` → `brew install brienze1/tap/initializr`; also support
  `go install github.com/brienze1/initializr/cmd/initializr@latest` and GitHub release archives for Linux/Windows.

## 4. CLI design for agents

The consensus from agent-CLI write-ups (and `gh` / `kubectl -o json` as the established models):

- **Never prompt when the needed flags are given.** Interactive prompts block agents. Prompts are allowed only on a
  TTY with missing input, and `--no-input` / non-TTY must turn them off.
- **Structured output**: `--output json` (or `-o json`) on every command; stable schema with a `schemaVersion`;
  errors in the same JSON shape on stderr, with meaningful non-zero exit codes.
- **Discoverability**: a machine-readable catalog of what can be generated and its options (Spring's metadata
  endpoint, as a command): e.g. `initializr types -o json`, `initializr options go-api -o json`.
- **Dry run**: `--dry-run` lists the files that would be written without touching disk — cheap for agents to check
  before committing.
- **Idempotent / safe**: refuse to write into a non-empty directory unless `--force`; never overwrite silently.

Sketch (to be settled in the spec):

```
initializr types                          # list project types
initializr options go-api                 # options for one type
initializr new go-api --name orders --module github.com/acme/orders [--dir ./orders] [--dry-run] [-o json]
initializr new go-api ... --github acme/orders [--private] --push    # create remote + initial commit
initializr mcp                            # later: same core over MCP stdio
```

- CLI framework: **Recommend `cobra`** (de-facto standard, used by `gh`/`kubectl`, completions + docs generation for
  free). It is imported only in `internal/infra/` per our architecture; commands are thin adapters onto controllers.

## 5. MCP — later, same binary

- The official Go SDK (`github.com/modelcontextprotocol/go-sdk`) is at v1.x: generic
  `mcp.AddTool(server, &mcp.Tool{...}, handler)` derives JSON Schema from Go structs, and
  `server.Run(ctx, &mcp.StdioTransport{})` serves over stdio.
- **Recommend**: no separate server/Docker. `initializr mcp` serves stdio from the same binary, so registering it is
  `claude mcp add initializr -- initializr mcp`. Each MCP tool is another entrypoint onto the **same controllers**
  as the CLI — zero duplicated logic. Out of scope for spec 1 (agents can already drive the CLI); the architecture
  just has to keep it trivial to add.

## 6. Template engine

**Recommend: "golden skeleton" templates** (gonew-style) over `.tmpl` files:

- Each project type lives in `templates/<type>/` as a **real project that compiles and whose own BDD suite passes**,
  using a placeholder module path (e.g. `github.com/brienze1/initializr/templates/go-api` or a sentinel).
- Generation = walk the embedded `fs.FS`, rewrite the module path and a small set of tokens (project name, service
  name), optionally drop files for options not chosen, render a handful of true templates (`CLAUDE.md`, `README.md`,
  `Makefile` bits) with `text/template`.
- Why: templates stay maintainable with normal Go tooling (`go build`, `go vet`, tests run *on the template itself*),
  and the skills apply to them directly.
- Embedding: `templates/` and the shared `.claude/skills` are packed with `go:embed`. Note: when embedding a directory,
  files whose names start with `.` or `_` are skipped unless the pattern uses the `all:` prefix — the `.claude/` tree
  and dotfiles (`.gitignore`) in a template need `all:` (verify in the spike).

**Single source of truth for skills**: the Go skills in this repo's `.claude/skills/` are the same ones generated Go
repos ship. Embed/copy them from one place (sync step or direct embed) so they can't drift; the generated
`CLAUDE.md` and commands are rendered per project (repo slug, issue prefix, project type).

## 7. Quality gate for generators

The highest-value test in this repo is **generate → build → test**: for each project type (and option combination
we support), BDD scenarios run `initializr new` into a temp dir, then run the generated repo's `make validate` /
`make bdd`, and assert it is green. If a template change breaks a generated repo, CI catches it here. This is the
"working e2e example" guarantee made executable.

## 8. The Go API skeleton (from the skills)

The copied skills already fix the stack: **Fiber v2** (router), **GORM** (persistence), **go-playground/validator**,
**godog** (BDD), SQLite in-memory for the test DB (`mock-database.md`), `httptest` for outbound APIs, plus optional
Redis/AWS mocks. Skeleton for v1:

- one resource end to end (e.g. a minimal `example` / `health` + `item` CRUD-lite: `POST` creates, `GET` reads),
  through every layer, with error handler, properties, DI factories, structured logger;
- `test/integration/` (godog features + generic steps + mocks) and `test/unit/` with a passing example each;
- `Makefile` per `makefile.md` (`validate`, `bdd`, `sort-imports`, …);
- `.claude/` (Go skills + task-flow commands), `.specify/` (Spec Kit) — **Open**: ship Spec Kit in generated repos?

## 9. Creating the remote and pushing

- Local git: **Recommend** shelling out to the system `git` (respects the user's SSH keys and credential helpers;
  go-git's auth is the usual pain point). `git` becomes a declared dependency (`depends_on` in the cask).
- GitHub repo creation: `go-github` with a token from `GH_TOKEN` / `GITHUB_TOKEN`, falling back to `gh auth token`
  if `gh` is installed. Never write the token into the generated repo or logs.
- Both sit behind adapter interfaces (`webservice` for GitHub, an integration adapter for git) and are faked in BDD
  (a local bare repo as the "remote", `httptest` for the GitHub API).

## 10. Decisions (answered 2026-11-16)

1. **Generator model = language + selectable blocks**, not fixed project types. `initializr new go` with:
   - **Entrypoint blocks**: `api` (REST) is the only selectable one in spec 1; `kafka-consumer`, `sqs-consumer`,
     `grpc`, `cli`, `lambda`, … are listed in the catalog as coming later.
   - **Integration blocks**, all implemented in spec 1:
     - `postgres`: GORM + Postgres in the skeleton, SQLite in-memory in BDD (`mock-database.md`),
     - `redis`: go-redis, miniredis in BDD (`mock-redis.md`),
     - `sqs`: publisher, mock per `mock-sqs.md` (RabbitMQ/Kafka come later),
     - `http-client`: outbound webservice, `httptest` mock (`mock-api.md`) (a gRPC client comes later).
   - CLI sketch: `initializr new go --name orders --module github.com/acme/orders --entrypoint api
     --with postgres,redis,sqs,http-client [--dry-run] [-o json]`; `initializr catalog -o json` lists languages,
     blocks and their status.
   - Test matrix: every block alone + all together, at minimum; the generate → build → test gate runs each.
2. **Examples**: a **health check** scenario plus a **CRUD** resource, end to end. The CRUD flow **touches every chosen
   block**: e.g. create → persist (Postgres) → cache (Redis) → publish an event (SQS) → call the outbound API
   (http-client), each asserted in BDD against its own mock. Generated code for blocks not chosen is absent.
3. **Unit tests**: `test/unit/` covers **domain logic and `pkg/` helpers** (pure, no I/O). Everything else is BDD.
   The testing skills currently say "never create unit tests", so a skill rule for unit tests is needed (scope,
   location, style), and it is shipped in generated repos too.
4. **Spec 1 is local files only**: no `git init`, no remote, no push. Git + GitHub come in a later spec.
5. **Generated repos ship the full flow + Spec Kit**: `/research-task` → `/spec-task` → `/create-tests` →
   `/implement-task`, `/refactor-diff`, `.specify/`, the block-based `CLAUDE.md` — with the repo's own issue prefix
   and slug.
6. **Skills and commands are per generator, not global.** The current skills are Go-specific; Java, UI, mobile, …
   each get their own set. Proposed layout:
   ```
   templates/
   └── go/
       ├── skeleton/            ← the project payload (code, tests, Makefile)
       ├── claude/
       │   ├── skills/          ← Go skill set (architecture, entities, …, bdd-*, mock-*)
       │   ├── commands/        ← Go-flavoured task flow (make targets, go test, godog)
       │   └── CLAUDE.md.tmpl   ← rendered per selection
       └── blocks/              ← per-block files + the skills each block brings
           ├── postgres/  redis/  sqs/  http-client/  api/
   ```
   - **Only the skills a repo needs**: a generated repo gets the language's core skills plus the skills of the
     blocks chosen (`sqs` brings `publishers.md` + `mock-sqs.md`; no SQS → neither ships). The rendered `CLAUDE.md`
     block table lists only what is present.
   - **Language-neutral parts are shared**: Spec Kit (`.specify/`, `speckit-*`), `github-issues.md`, and the flow
     structure of the commands (research → spec → tests → implement) live once in a shared set; the language set
     supplies the build/test specifics.
   - **This repo dogfoods the Go set**: its own `.claude/skills/` must be the same files as `templates/go/claude/`
     (one source, synced or checked in CI) so the two never drift.

## Sources

- GoReleaser v2.10 (brews → homebrew_casks): https://goreleaser.com/blog/goreleaser-v2.10/
- GoReleaser deprecations: https://goreleaser.com/deprecations/
- GoReleaser Homebrew casks: https://goreleaser.com/customization/homebrew_casks
- Formula → cask migration notes: https://docs.avisi.cloud/blog/homebrew-formula-to-cask-migration
- MCP Go SDK: https://github.com/modelcontextprotocol/go-sdk , https://pkg.go.dev/github.com/modelcontextprotocol/go-sdk@v1.7.0
- Designing a CLI for AI agents: https://blog.arcjet.com/designing-a-cli-for-ai-agents/
- Agentic CLI design principles: https://dev.to/tumf/agentic-cli-design-7-principles-for-designing-cli-as-a-protocol-for-ai-agents-2c10
- AI agent CLIs (InfoQ): https://www.infoq.com/articles/ai-agent-cli
- gonew: https://go.googlesource.com/website/+show/0ede513f65a6b10971497cfc85fec22d0d006c24/_content/blog/gonew.md
- gosod: https://pkg.go.dev/github.com/leaanthony/gosod
- goplt: https://github.com/piprim/goplt
- gohatch: https://gohatch.readthedocs.io

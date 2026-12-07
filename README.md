# initializr

> Work in progress.

An agentic project initializer: a Go CLI (installed with Homebrew) that humans or AI agents use to generate
ready-to-code repositories — architecture skeleton, BDD suite with a working end-to-end example, `.claude/` skills
and commands, `CLAUDE.md` and `README.md` — and optionally create the GitHub repo and push the first commit.
First target: Go REST APIs. See `docs/research/001-foundations.md`.

## Spec-driven development

This repo uses [GitHub Spec Kit](https://github.com/github/spec-kit) (v0.12.4.dev0, our
customized copy from Xenon) with the Claude integration. Every feature starts as a spec under
`specs/` before any code is written.

```
.specify/            Spec Kit config, templates, scripts and the project constitution
.claude/skills/      speckit-* skills (the slash commands below)
specs/               One folder per feature: spec.md, plan.md, tasks.md, ...
```

### Workflow

| Step | Command                | Output                                    |
|------|------------------------|-------------------------------------------|
| 0    | `/speckit-constitution` | `.specify/memory/constitution.md` (once)  |
| 1    | `/speckit-specify`      | `specs/<ID>-<name>/spec.md`               |
| 2    | `/speckit-clarify`      | Open questions resolved in the spec       |
| 3    | `/speckit-plan`         | `plan.md`, `research.md`, `data-model.md` |
| 4    | `/speckit-tasks`        | `tasks.md`                                |
| 5    | `/speckit-analyze`      | Cross-artifact consistency report         |
| 6    | `/speckit-implement`    | The code                                  |

Also available: `/speckit-checklist`, `/speckit-converge`, `/speckit-taskstoissues`.

### Feature folder naming

Feature folders are prefixed with the task id when one exists (`INIT-008-project-generator`),
taken from the issue title, the arguments or the branch name (`init-008`). Without a task id
they fall back to a sequential number (`001-project-generator`).

## Install

```bash
brew install brienze1/tap/initializr
initializr version
```

A new repository's `go.mod`/`go.sum` start from versions pinned in initializr, and generation then runs `go mod tidy`
in it, so the first commit is already tidy. Offline (or without Go installed) generation still succeeds with the pinned
versions and warns — `Warning: go mod tidy did not run …` on stderr, or a `warnings` entry with code `INIT-48502` in
JSON/MCP output; run `go mod tidy` in the repository once online.

Upgrade with `brew upgrade initializr`. Prebuilt binaries for macOS and Linux (amd64, arm64) are also attached to
every [GitHub release](https://github.com/brienze1/initializr/releases). From source:

```bash
go install github.com/brienze1/initializr/cmd/initializr@latest
```

## Usage

```bash
initializr catalog                       # what can be generated
initializr catalog -o json               # the same, for agents
initializr new go --name orders --module github.com/acme/orders \
  --with postgres,redis,sqs,http-client  # generate ./orders
initializr new go --name orders --module github.com/acme/orders \
  --server gin                           # the API on gin instead of Fiber (default)
initializr new go --name orders --module github.com/acme/orders --dry-run -o json
initializr new go --name orders --module github.com/acme/orders \
  --git                                  # git repo on main with one initial commit
GH_TOKEN=… initializr new go --name orders --module github.com/acme/orders \
  --github acme/orders --visibility private   # create the GitHub repo and push main
initializr version
```

### Blocks and options

`initializr catalog` lists every block with its kind, status, requirements and options (`-o json` for agents).

| Flag | Values | What it adds |
|---|---|---|
| `--entrypoint` | `api` (default), `api,worker` | `api`: REST API with public, authenticated and internal route groups and an item CRUD example. `worker` (requires `api`): message consumers and scheduled jobs in the same binary, selected at runtime by `RUN_MODE` (`api`, `worker`, `all`) |
| `--with` | `postgres`, `mysql`, `redis`, `sqs`, `http-client`, `rabbitmq`, `otel`, `s3` (comma-separated or repeated) | SQL persistence (named instances: `postgres:<name>`, `mysql:<name>`, e.g. `--with mysql:orders,mysql:catalog`), a read-through cache, queue publishing, an outbound HTTP validation call, broker publishing/consuming with retry and dead-letter queues, OpenTelemetry tracing, object storage for item attachments through presigned upload and download urls |
| `--server` | `fiber` (default), `gin` | the HTTP server of the api |
| `--auth` | `jwt` (default), `none` | token validation on the authenticated route group |
| `--db-schema` | `external` (default), `owned`, or per instance (`orders=owned,catalog=external`) | `owned` adds versioned migrations run on startup and `make migrate-up*` targets |

Every generated repository runs entirely in-process in its BDD suite (in-memory database, cache, queue, broker and span
recorder; `httptest` for HTTP), ships `.claude/skills/replacing-a-client.md` (the one getter to edit to build each
client with your own platform library), and enforces its layer boundaries in `make validate` through
`make check-imports` and `import-allowlist.txt`. No vendor name appears in it beyond the modules its selection imports.

Every command accepts `-o json`, never prompts, and fails with a structured error and a distinct exit code
(2 invalid input, 3 target conflict, 4 filesystem, 5 remote, 1 internal). The full contract is in
`specs/INIT-001-go-generator-cli/contracts/cli.md`; the `--git` / `--github` additions are in
`specs/INIT-004-remote-repo/contracts/cli-remote.md`.

`--github owner/name` implies `--git`, reads the token from `GH_TOKEN` (or `GITHUB_TOKEN`) and never writes it
anywhere; `--dry-run` checks the token and that the name is free without creating anything. If a step fails after
the files were written, the target is restored and a repository created by the run is deleted again.

The generated repository builds and passes its own `make validate` and BDD suite immediately — run `make setup`
first to install the tools.

## Use from an AI agent (MCP)

`initializr mcp` serves the same commands as an [MCP](https://modelcontextprotocol.io) server over stdio. Register it
with Claude Code:

```bash
claude mcp add initializr -- initializr mcp
```

| Tool | Same as | Inputs |
|---|---|---|
| `catalog` | `initializr catalog -o json` | none |
| `new` | `initializr new` | `language`, `name`, `module`, `dir`, `entrypoint`, `with` (list), `options` (block options by name, e.g. `{"server": "gin", "auth": "none"}`), `auth`, `server`, `dbSchema` (the same block options as flat inputs, like the CLI flags; a value contradicting `options` is invalid input), `dryRun`, `force`, `git`, `github`, `visibility` |

Each result carries the CLI's JSON envelope (`schemaVersion`, `command`, `result`) as structured content and as
JSON text. A failed call is a tool error whose envelope holds the CLI error contract (`code`, `class`, `message`,
`field`, `details`). The server never prompts. A relative `dir` resolves against the server's working directory (the
directory the agent host started it in), so pass absolute paths. The contract is in
`specs/INIT-005-mcp-server/contracts/mcp-tools.md`.

## Developing initializr

```bash
make setup       # tools
make bdd-fast    # all scenarios except the generated-repo gates
make validate    # full gate, includes generating 8 repos (@gate) and validating each
make gate-full   # the other 29 block combinations, the seam test (fiber, gin) and the import-boundary violations
make release-snapshot   # local GoReleaser dry run into dist/ (needs goreleaser)
make templates-gomod    # re-lock the per-atom go.mod/go.sum after a template's imports change (minutes)
```

### Releasing

Releases are automatic. When the `ci` workflow passes on a push to `main`, the `release` workflow tags that commit
with the next version from `scripts/next-version.sh` — a `feat` commit or breaking change since the latest tag bumps
the minor version, anything else the patch — and runs GoReleaser. A hand-pushed `vX.Y.Z` tag releases the same way.
GoReleaser builds darwin/linux × amd64/arm64,
publishes the GitHub release with checksums, and writes `Casks/initializr.rb` to
[`brienze1/homebrew-tap`](https://github.com/brienze1/homebrew-tap) using the `HOMEBREW_TAP_TOKEN` secret (a
fine-grained token with *Contents: read and write* on the tap only). Tags with a pre-release suffix (`v1.0.0-rc1`)
skip the tap.

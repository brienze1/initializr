# Research: Generated services enforce a 150-character line limit

All measurements on 2026-12-04, initializr at `origin/main` 8350ae2, Go 1.27.4, generating with
`new go --name orders --module github.com/acme/orders <row>` for **every** example row (37) of
`test/integration/features/gate/generated_repo_gate.feature` (`@gate` + `@gate_full`).

## R1 — golines release to pin

- **Decision**: `github.com/segmentio/golines@v0.13.0`.
- **Rationale**: latest published version (`go list -m -versions github.com/segmentio/golines` → `… v0.12.2 v0.13.0`);
  installs and runs under the Go toolchain generated repos use.
- **Alternatives**: `@latest` — rejected, every other tool in `make setup` is pinned (reproducible gate).

## R2 — exact wrap-lines command

- **Decision**:
  `$(GOBIN_DIR)/golines -w -m 150 --base-formatter="$(GOBIN_DIR)/goimports -local $(shell go list -m)" ./cmd ./internal ./pkg ./test`
- **Rationale**: the issue's command; same directories and `-local` as `sort-imports`, so both formatters agree on
  import grouping. Tool defaults kept: tab counts as 4 columns (`--tab-len 4`), struct tags aligned
  (`--reformat-tags`, user decision), comments not shortened (`--shorten-comments` off).
- **Alternatives**: `--no-reformat-tags` — rejected by the user (clarification 2026-12-04).

## R3 — where the drift comes from today (measured)

Fresh repo, first `make validate`, per gate row:

| Fixer | Files changed today | Cause |
|---|---|---|
| goimports (`sort-imports`) | 2–9 per row | conditional `[[if]]` sections leave field alignment that only fits some selections, and blank lines where an optional import was |
| golines (new `wrap-lines`) | 6–32 per row | long calls (constructor/getter calls with many arguments, error constructors, step registrations) + struct-tag alignment in DTOs/models |
| betteralign (`fix-struct-alignment`) | 2–6 per row | struct field order not optimal |

After golines, **no line over 150 columns remains in any row** (checked with tabs expanded to 4): the templates have
no unsplittable string-literal line today.

## R4 — render-time formatting removes all goimports drift

- **Decision**: the renderer (`internal/integration/renderer/project_renderer.go`, `addFile`) passes every rendered
  file whose destination ends in `.go` through the standard library's `go/format.Source` before storing it. A format
  error returns `errs.InternalServerError(err, "INIT-16500", "failed to format generated Go file "+destination)`.
- **Evidence**: running `gofmt -w` over the 7 sampled rows and then `goimports -local` changed **0 files** in every
  row (gofmt collapses the blank-line runs and re-aligns fields; imports were already grouped correctly).
- **Rationale**: user decision (clarification 2026-12-04); covers current and future conditional sections without
  per-combination alignment variants in templates. The renderer serves `new`, dry-run and MCP `generate` alike, so
  every path is covered by one change.
- **Error code**: next free in the renderer's `INIT-NN500` series (used: 05500–15500) → `INIT-16500`.
- **Testability**: like the sibling template defects `INIT-09500` (parse) and `INIT-10500` (execute), the path is
  unreachable with the embedded templates (the BDD harness runs the real binary, whose templates are embedded); the
  `@gate`/`@gate_full` rows prove every shipped template formats. No BDD scenario and no unit test is added for it
  (constitution IV: unit tests only for domain and `pkg/`).

## R5 — templates that must be rewritten (after R4, generated path → template)

golines (`wrap-lines`) touches, across the 37 rows:

| Generated file | Template |
|---|---|
| `internal/infra/dependency/application/{create,delete,update}_item.go` | `base/internal/infra/dependency/application/*.go.tmpl` |
| `internal/infra/dependency/entrypoint/item_controller.go` | `blocks/api/…/dependency/entrypoint/item_controller.go.tmpl` |
| `internal/infra/dependency/integration/item_persistence.go` | `base/…/dependency/integration/item_persistence.go.tmpl` |
| `internal/infra/dependency/integration/item_publisher.go` | `blocks/messaging/…/item_publisher.go.tmpl` |
| `internal/infra/dependency/integration/job_lock.go` | `blocks/worker/…/job_lock.go.tmpl` |
| `internal/infra/dependency/messaging/{item_commands,rabbitmq_item_events}.go` | `blocks/rabbitmq/…/messaging/*.go.tmpl` |
| `internal/infra/dependency/messaging/sqs_item_events.go` | `blocks/sqs/…/messaging/sqs_item_events.go.tmpl` |
| `internal/infra/dependency/server/worker.go`, `internal/infra/server/worker/worker.go` | `blocks/worker/…` |
| `internal/integration/entrypoint/consumer/rabbitmq.go` | `blocks/rabbitmq/…/consumer/rabbitmq.go.tmpl` |
| `internal/integration/entrypoint/dto/{create,update}_item.go` (tag alignment) | `blocks/api/…/dto/*.go.tmpl` |
| `internal/integration/entrypoint/middleware/path_validator.go` | `blocks/api/…/middleware/path_validator.go.tmpl` |
| `internal/integration/persistence/model/item.go` (tag alignment) | `blocks/sql/…/model/item.go.tmpl` |
| `internal/integration/publisher/rabbitmq.go`, `pkg/rabbitmq/{consumer,topology}.go` | `blocks/rabbitmq/…` |
| `internal/integration/publisher/sqs.go`, `pkg/aws/sqs.go` | `blocks/sqs/…` |
| `internal/integration/webservice/enrichment.go` | `blocks/http-client/…/webservice/enrichment.go.tmpl` |
| `test/integration/mock/{db.go}`, `steps/then_db_steps_test.go` | `blocks/sql/test/…` |
| `test/integration/mock/sqs.go`, `steps/then_queue_steps_test.go` | `blocks/sqs/test/…` |
| `test/integration/mock/broker.go`, `steps/{given,then}_broker_steps_test.go` | `blocks/rabbitmq/test/…` |
| `test/integration/steps/given_worker_steps_test.go` | `blocks/worker/test/…` |
| `test/integration/steps/{given,then}_api_steps_test.go` | `blocks/api/test/…` |
| `test/integration/steps/step_definitions_test.go` | `base/test/integration/steps/step_definitions_test.go.tmpl` |
| `test/integration/steps/then_span_steps_test.go`, `test/unit/pkg/logger_trace_test.go` | `blocks/otel/test/…` |

betteralign (`fix-struct-alignment`) touches:

| Generated file | Template |
|---|---|
| `internal/infra/server/router/native_http.go` (all 37 rows) | `options/server/{fiber,gin}/…/router/native_http.go.tmpl` |
| `internal/integration/entrypoint/route/route.go` (all 37 rows) | `blocks/api/…/entrypoint/route/route.go.tmpl` |
| `internal/infra/properties/properties.go` | `base/internal/infra/properties/properties.go.tmpl` |
| `pkg/rabbitmq/{consumer,publisher}.go` | `blocks/rabbitmq/pkg/rabbitmq/*.go.tmpl` |
| `internal/infra/server/worker/scheduler.go` | `blocks/worker/…/worker/scheduler.go.tmpl` |

- **Decision**: rewrite each template so its rendered output already equals the fixers' output in every row
  (multi-line call form, aligned tags, betteralign field order). Method: generate a row, commit, run
  `make validate`, port the diff hunks back into the template, repeat until the gate's clean-tree check passes for
  all rows. Multi-line forms are stable: golines never joins lines.
- **Alternatives**: running golines/betteralign inside initializr — rejected: third-party tools at generation time
  break "single self-contained binary, no network" (constitution I).

## R6 — proving "first `make validate` changes nothing"

- **Decision**: the gate scenario outline generates with `--git` (initializr's own flag: the target becomes a repository
  with one commit of exactly the generated files, authored by initializr when no identity is configured — locked by
  `remote/git_commit.feature`), and after `make validate` runs `git status --porcelain` and expects empty stdout. Build
  outputs (`coverage.out`) are git-ignored by the generated `.gitignore`; any other new or modified file fails it.
- **Dependency**: `git` on the gate machine — already required by the existing `remote/` and `mcp_generate` scenarios
  and present on GitHub Actions runners.
- **Rationale**: uses the existing generic steps (`I run "…" in "…"`, `the exit code should be N`); no new step
  definitions; runs for every `@gate` and `@gate_full` row.

## R7 — proving wrap-lines wraps new code

- **Decision**: one `@gate` scenario in `test/integration/features/gate/line_length.feature`: generate the default
  repo, `make setup`, write `internal/domain/entity/long_line.go` with a call over 150 columns and
  `internal/domain/entity/long_literal.go` with a single string literal over 150 columns (existing step
  `the file "…" exists with content`), run `make wrap-lines` (exit 0), assert no line of `long_line.go` is over 150
  columns (`expand -t4 … | awk 'length > 150'` → stdout empty) and `long_literal.go` still contains the literal on one
  line.

## R8 — documentation touch points

- `templates/go/claude/skills/core/makefile.md` → `make sync-skills` → `.claude/skills/makefile.md`
  (`@skill_drift` locks equality). Step `1b. make wrap-lines`, the 150 limit, the pinned install, the string-literal
  rule; also the skill's example "Makefile Template" (rules beat examples: keep them consistent) and its frontmatter
  description triggers ("line length", "wrap-lines").
- `templates/go/claude/root/CLAUDE.md.tmpl` "Build, run, test": `make setup` row adds golines, new `make wrap-lines`
  row, `make validate` row adds "line wrapping (150)".
- `templates/go/base/README.md.tmpl` "Validate": the `make validate` comment adds "line wrapping at 150".
- **Not changed** (decided): the per-batch instructions "run `make sort-imports`" in generated `CLAUDE.md` and
  `refactor-diff.md.tmpl` stay as they are — `make validate` (the documented final gate) wraps lines; the issue asks
  for nothing more.
- initializr's own `Makefile`, `CLAUDE.md` and Go sources: out of scope (issue targets generated services).

## R9 — `.editorconfig`

- **Decision**: new verbatim file `templates/go/base/.editorconfig`:

  ```ini
  root = true

  [*.go]
  indent_style = tab
  indent_size = 4
  max_line_length = 150
  ```
- **Rationale**: user decision; `indent_size = 4` matches golines' tab length so the editor guide and the tool agree.
  The `//go:embed all:templates` directive already embeds dotfiles (`base/.gitignore` ships today).

## R10 — golden output

- The default output changes (formatted Go, wrapped templates, new `.editorconfig`, Makefile, CLAUDE.md, README,
  makefile skill), so `test/integration/testdata/golden/default.sha256` and `default.files` are regenerated on purpose
  from `new go --name orders --module github.com/acme/orders` per `CLAUDE.md`.

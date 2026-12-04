---

description: "Task list for INIT-021 — generated services enforce a 150-character line limit"
---

# Tasks: Generated services enforce a 150-character line limit

**Input**: Design documents from `specs/INIT-021-line-length-limit/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: MANDATORY (constitution IV, BDD-first). Every user story starts with Godog feature files in
`test/integration/features/` that must be proven red before implementation. All steps used already exist in
`test/integration/steps/` (`I run initializr with args`, `I run "…" in "…"`, `the exit code should be N`,
`the file "…" should contain "…"` / `should not contain`, `the file "…" should contain the text`,
`the file "…" exists with content`, `the stdout should be empty`) — no new step definitions.

**Organization**: grouped by user story; inside a story, files are grouped by CLAUDE.md block (load that block's
skills before touching its files; templates use the block of their inner path).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: US1–US4 from spec.md

---

## Phase 1: Setup

**Purpose**: tooling the template sweep (US2) relies on.

- [ ] T001 Build initializr (`make build`) and install golines v0.13.0, goimports v0.52.0 and betteralign v0.16.1 into a
  scratch `GOBIN` for the template sweep (same pins as the generated `make setup`, research R1)

---

## Phase 2: Foundational

No blocking prerequisite beyond Phase 1: the stories touch disjoint files except the gate feature (US2 only) and the
golden (Polish).

---

## Phase 3: User Story 1 — Long lines are wrapped by the quality gate (Priority: P1) 🎯 MVP

**Goal**: generated Makefile installs golines, has `wrap-lines`, and `make validate` runs it right after
`sort-imports`.

**Independent Test**: `make bdd TAG=@line_length_makefile` (content) and `make bdd TAG=@line_length_wrap` (generated
repo wraps a 200-column call and leaves a long string literal alone).

### Tests for User Story 1 (Tests block — load bdd-testing.md, bdd-feature-files.md, bdd-step-definitions.md, testing-setup.md, mock-generic.md)

- [ ] T002 [P] [US1] Create `test/integration/features/generate/generate_line_length.feature` (feature tags
  `@all @line_length`) with Scenario Outline `@line_length_makefile` over rows `` (default),
  `--with postgres,redis,sqs,http-client`, `--server gin --entrypoint api,worker --with otel,mysql,rabbitmq`:
  generate into `out`; `out/Makefile` contains `go install github.com/segmentio/golines@v0.13.0`; contains the text
  (docstring) `wrap-lines:` + tab + the exact command from contracts/generated-makefile.md; contains the text
  `\t$(MAKE) sort-imports\n\t$(MAKE) wrap-lines\n\t$(MAKE) fix-struct-alignment`; contains
  ` sort-imports wrap-lines ` (`.PHONY` order); does not contain `--no-reformat-tags` (FR-012)
- [ ] T003 [P] [US1] Create `test/integration/features/gate/line_length.feature` (tags `@all @line_length_wrap @gate`):
  generate the default repo into `repo`; `make setup` exit 0; file `repo/internal/domain/entity/long_line.go`
  exists with a `package entity` file holding one `var` whose `fmt.Sprintf` call with ten string arguments is over 150
  columns on one line; file `repo/internal/domain/entity/long_literal.go` holds one `const` whose single string literal
  is 200 characters; `make wrap-lines` in `repo` exit 0; `expand -t4 internal/domain/entity/long_line.go | awk 'length > 150'`
  in `repo` → stdout empty; `repo/internal/domain/entity/long_literal.go` still contains the 200-character literal
  unchanged
- [ ] T004 [US1] Run `make bdd TAG=@line_length_makefile` and `make bdd TAG=@line_length_wrap`; both red (no golines
  install line, no `wrap-lines` target)

### Implementation for User Story 1 (Build block — load makefile.md)

- [ ] T005 [US1] In `templates/go/base/Makefile.tmpl`: add `wrap-lines` to `.PHONY` right after `sort-imports`; add
  `go install github.com/segmentio/golines@v0.13.0` to `setup` right after the goimports line; add
  `$(MAKE) wrap-lines` to `validate` right after `$(MAKE) sort-imports`; add the `wrap-lines:` target right after
  `sort-imports:` with the exact command from contracts/generated-makefile.md
- [ ] T006 [US1] Run `make bdd TAG=@line_length_makefile` and `make bdd TAG=@line_length_wrap`; both green

**Checkpoint**: generated repos wrap long lines on `make validate`.

---

## Phase 4: User Story 2 — A freshly generated repository is already clean (Priority: P1)

**Goal**: for every `@gate`/`@gate_full` row, `make validate` on a freshly generated, committed repo leaves
`git diff` empty.

**Independent Test**: `make bdd TAG=@line_length_gofmt`, then `make bdd` and `make gate-full` (clean-tree step in
every row).

### Tests for User Story 2 (Tests block)

- [ ] T007 [P] [US2] Add Scenario Outline `@line_length_gofmt` to
  `test/integration/features/generate/generate_line_length.feature` over the three T002 rows: generate into `out`;
  `I run "gofmt -l ." in "out"` → exit 0 and stdout empty (FR-013)
- [ ] T008 [US2] Edit `test/integration/features/gate/generated_repo_gate.feature` outline: right after the
  generation step's exit-code check add
  `When I run "git init -q && git add -A && git -c user.name=initializr -c user.email=gate@initializr.invalid commit -qm generated" in "repo"`
  + exit 0; right after `make validate`'s exit-code check add `When I run "git diff --exit-code --stat" in "repo"` +
  `Then the exit code should be 0`
- [ ] T009 [US2] Run `make bdd TAG=@line_length_gofmt` (red: conditional sections leave unformatted Go) and
  `make bdd TAG="@gate && @generated_repo_gate"` (red: `git diff` non-empty on the default row)

### Implementation for User Story 2 — renderer (Integration·Out — load comments.md, naming-conventions.md, adapters.md, persistence.md)

- [ ] T010 [US2] In `internal/integration/renderer/project_renderer.go` `addFile`: after `renderTemplate` and the
  empty-output skip, when `path.Ext(destination) == ".go"` replace `content` with `format.Source(content)` (import
  `go/format`); on error return
  `errs.InternalServerError(err, "INIT-16500", "failed to format generated Go file "+destination)`; run
  `make sort-imports`
- [ ] T011 [US2] Run `make bdd TAG=@line_length_gofmt`; green

### Implementation for User Story 2 — templates (research R5; per file: generate the rows that render it, commit, `make setup && make validate`, port the diff back into the template; 1–3 files per cycle)

Infrastructure templates (load dependency-injection.md, properties.md, rest-router.md):

- [ ] T012 [P] [US2] Multi-line call form in `templates/go/base/internal/infra/dependency/application/{create_item,delete_item,update_item}.go.tmpl`
- [ ] T013 [P] [US2] Multi-line call form in `templates/go/blocks/api/internal/infra/dependency/entrypoint/item_controller.go.tmpl`
  and `templates/go/base/internal/infra/dependency/integration/item_persistence.go.tmpl`
- [ ] T014 [P] [US2] Multi-line call form in `templates/go/blocks/messaging/internal/infra/dependency/integration/item_publisher.go.tmpl`,
  `templates/go/blocks/worker/internal/infra/dependency/integration/job_lock.go.tmpl`,
  `templates/go/blocks/worker/internal/infra/dependency/server/worker.go.tmpl`
- [ ] T015 [P] [US2] Multi-line call form in `templates/go/blocks/rabbitmq/internal/infra/dependency/messaging/{item_commands,rabbitmq_item_events}.go.tmpl`
  and `templates/go/blocks/sqs/internal/infra/dependency/messaging/sqs_item_events.go.tmpl`
- [ ] T016 [P] [US2] betteralign field order in `templates/go/options/server/fiber/internal/infra/server/router/native_http.go.tmpl`,
  `templates/go/options/server/gin/internal/infra/server/router/native_http.go.tmpl`,
  `templates/go/base/internal/infra/properties/properties.go.tmpl`
- [ ] T017 [P] [US2] Multi-line form / field order in `templates/go/blocks/worker/internal/infra/server/worker/{worker,scheduler}.go.tmpl`

Integration·In templates (load controllers.md, error-handler.md, dtos.md, adapters.md):

- [ ] T018 [P] [US2] Aligned struct tags in `templates/go/blocks/api/internal/integration/entrypoint/dto/{create_item,update_item}.go.tmpl`
- [ ] T019 [P] [US2] Multi-line call in `templates/go/blocks/api/internal/integration/entrypoint/middleware/path_validator.go.tmpl`;
  betteralign field order in `templates/go/blocks/api/internal/integration/entrypoint/route/route.go.tmpl`
- [ ] T020 [P] [US2] Multi-line call form in `templates/go/blocks/rabbitmq/internal/integration/entrypoint/consumer/rabbitmq.go.tmpl`

Integration·Out templates (load persistence.md + models.md, publishers.md, webservices.md, dtos.md, adapters.md):

- [ ] T021 [P] [US2] Aligned struct tags in `templates/go/blocks/sql/internal/integration/persistence/model/item.go.tmpl`
- [ ] T022 [P] [US2] Multi-line call form in `templates/go/blocks/sqs/internal/integration/publisher/sqs.go.tmpl`,
  `templates/go/blocks/rabbitmq/internal/integration/publisher/rabbitmq.go.tmpl`,
  `templates/go/blocks/http-client/internal/integration/webservice/enrichment.go.tmpl`

Packages templates (load pkg-generic.md + pkg-aws.md / pkg-rabbitmq.md):

- [ ] T023 [P] [US2] Multi-line call form in `templates/go/blocks/sqs/pkg/aws/sqs.go.tmpl`
- [ ] T024 [P] [US2] Multi-line call form and betteralign field order in `templates/go/blocks/rabbitmq/pkg/rabbitmq/{consumer,publisher,topology}.go.tmpl`

Tests templates (load bdd-testing.md, bdd-step-definitions.md, testing-setup.md, mock-generic.md + mock-database.md / mock-sqs.md / mock-broker.md):

- [ ] T025 [P] [US2] Multi-line form in `templates/go/base/test/integration/steps/step_definitions_test.go.tmpl` and
  `templates/go/blocks/api/test/integration/steps/{given_api_steps_test,then_api_steps_test}.go.tmpl`
- [ ] T026 [P] [US2] Multi-line form in `templates/go/blocks/sql/test/integration/mock/db.go.tmpl` and
  `templates/go/blocks/sql/test/integration/steps/then_db_steps_test.go.tmpl`
- [ ] T027 [P] [US2] Multi-line form in `templates/go/blocks/sqs/test/integration/mock/sqs.go.tmpl` and
  `templates/go/blocks/sqs/test/integration/steps/then_queue_steps_test.go.tmpl`
- [ ] T028 [P] [US2] Multi-line form in `templates/go/blocks/rabbitmq/test/integration/mock/broker.go.tmpl`,
  `templates/go/blocks/rabbitmq/test/integration/steps/{given_broker_steps_test,then_broker_steps_test}.go.tmpl`,
  `templates/go/blocks/worker/test/integration/steps/given_worker_steps_test.go.tmpl`
- [ ] T029 [P] [US2] Multi-line form in `templates/go/blocks/otel/test/integration/steps/then_span_steps_test.go.tmpl`
  and `templates/go/blocks/otel/test/unit/pkg/logger_trace_test.go.tmpl`
- [ ] T030 [US2] Sweep every row of `generated_repo_gate.feature` (37) with the scratch tools: generate, commit,
  `make setup && make validate`, `git diff --exit-code`; port any remaining hunk into its template until all 37 are
  empty. No `make templates-gomod` run: the sweep changes layout only, never imports (research R5)
- [ ] T031 [US2] Run `make bdd` (`@gate` rows) and `make gate-full`; green

**Checkpoint**: first `make validate` changes nothing on every gated combination.

---

## Phase 5: User Story 3 — The limit is documented (Priority: P2)

**Goal**: `CLAUDE.md`, `README.md` and the makefile skill document `make wrap-lines` and the 150 limit.

**Independent Test**: `make bdd TAG=@line_length_docs` and `make bdd TAG=@skill_drift`.

### Tests for User Story 3 (Tests block)

- [ ] T032 [US3] Add Scenario `@line_length_docs` to `test/integration/features/generate/generate_line_length.feature`:
  default generation into `out`; `out/CLAUDE.md` contains `make wrap-lines`, `150` and
  `goimports, golines, betteralign, deadcode, govulncheck`; `out/README.md` contains `line wrapping (150)`;
  `out/.claude/skills/makefile.md` contains `make wrap-lines`, `150 characters` and
  `never extract it into a constant`
- [ ] T033 [US3] Run `make bdd TAG=@line_length_docs`; red

### Implementation for User Story 3 (docs; makefile skill = Build block, load makefile.md)

- [ ] T034 [P] [US3] `templates/go/claude/root/CLAUDE.md.tmpl` "Build, run, test": `make setup` row, new
  `make wrap-lines` row after `make validate`, `make validate` row — exact text in contracts/generated-makefile.md
- [ ] T035 [P] [US3] `templates/go/base/README.md.tmpl` "Validate": `make validate` comment — exact text in
  contracts/generated-makefile.md
- [ ] T036 [P] [US3] `templates/go/claude/skills/core/makefile.md`: frontmatter description adds "line length",
  "wrap-lines"; new step `### 1b. \`make wrap-lines\`` after step 1 (150 characters, golines pinned in `make setup`,
  goimports base formatter, fixes in place, struct tags aligned, a long string literal stays on one line — never
  extract it into a constant to satisfy the limit); "Master Validation Command" text names the new step; the
  example "Makefile Template" gains `wrap-lines` in `.PHONY`, the target and `make wrap-lines` after
  `make sort-imports` in `validate`; "When to Use" adds "After writing long calls: run `make wrap-lines`"
- [ ] T037 [US3] `make sync-skills` (updates `.claude/skills/makefile.md`); run `make bdd TAG=@line_length_docs` and
  `make bdd TAG=@skill_drift`; green

---

## Phase 6: User Story 4 — Editors draw the guide at 150 (Priority: P3)

**Goal**: every generated repo ships `.editorconfig` with `max_line_length = 150` for Go.

**Independent Test**: `make bdd TAG=@line_length_editorconfig`.

- [ ] T038 [US4] Add Scenario Outline `@line_length_editorconfig` to
  `test/integration/features/generate/generate_line_length.feature` over rows `` and
  `--server gin --entrypoint api,worker --with otel,mysql,rabbitmq`: `out/.editorconfig` contains the text of the
  contract in contracts/generated-makefile.md; run it — red
- [ ] T039 [US4] Create `templates/go/base/.editorconfig` with the exact content from contracts/generated-makefile.md;
  run `make bdd TAG=@line_length_editorconfig` — green

---

## Phase 7: Polish & Cross-Cutting

- [ ] T040 Regenerate `test/integration/testdata/golden/default.sha256` and `default.files` from
  `new go --name orders --module github.com/acme/orders` (procedure in CLAUDE.md "Working on templates"); review the
  diff: only the expected files (formatted Go, wrapped templates, Makefile, CLAUDE.md, README.md, makefile skill,
  new `.editorconfig`) change
- [ ] T041 Add a bullet to `CLAUDE.md` "Working on templates": rendered Go is formatted with `go/format` by the
  renderer (`INIT-16500` on failure), and template Go must already be stable under the generated `make validate`
  (goimports, golines at 150, betteralign) — the gate's clean-tree check fails otherwise (FR-014)
- [ ] T042 Run `make sort-imports`, `make bdd-fast`, `make bdd`, `make gate-full` and `make validate` in initializr;
  all green
- [ ] T043 Self-review against the CLAUDE.md review checklist (renderer follows its routed skills; feature files
  follow Gherkin conventions; no step definition added; no unrelated change)

---

## Dependencies & Execution Order

- Phase 1 → everything.
- US1 (T002–T006) is independent; it is the MVP.
- US2: T007–T009 (red) → T010–T011 (renderer) → T012–T029 (templates, parallel across files) → T030 → T031.
  US2's gate sweep (T030) runs after US1's Makefile change (T005) so the sweep exercises `wrap-lines`.
- US3 and US4 are independent of US1/US2 (different files); T037 after T036.
- Polish (T040–T043) after all stories: the golden reflects every change.

## Parallel Opportunities

- T002 ∥ T003 (different feature files).
- T012–T029: all different template files — parallel within their block group.
- T034 ∥ T035 ∥ T036.

## Implementation Strategy

1. MVP = US1: `make validate` wraps lines.
2. US2 makes it invisible on arrival (renderer gofmt + template sweep + gate check).
3. US3/US4 documentation and editor guide.
4. Golden, full suites, merge.

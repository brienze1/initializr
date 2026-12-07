# Implementation Plan: email block — vendor-neutral transactional email with an SMTP or Resend client

**Branch**: `init-028` | **Date**: 2026-12-06 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-028-email-block/spec.md`

## Summary

Add an `email` integration block to the Go generator with a block option `email-provider` (`smtp` default, `resend`).
Generated repos get a neutral `adapter.EmailSender` port, a text + HTML template pattern in
`internal/integration/email/`, an item-created notification called from the create-item service (failure →
`EML-01500`, item kept), one client getter (`internal/infra/dependency/email/client.go`) returning the provider
package's raw transport interface (`pkg/smtp` on the standard library, or `pkg/resend` on `resend-go/v3`), a required-
configuration start check, an otel `send email` span decorator, in-process BDD with an in-memory client fake and golden
bodies, and the skills `email.md`, `mock-email.md`, `pkg-smtp.md` / `pkg-resend.md`. In initializr itself, the
renderer learns to lock an integration block's own option inside that block's atom (the lockfile script already does).
Design decisions: [research.md](research.md) R1–R12.

## Technical Context

**Language/Version**: Go 1.26 (initializr and generated repos)

**Primary Dependencies**: initializr: cobra, MCP Go SDK, godog (unchanged). Generated `email` repos: standard library
(`net/smtp`, `mime/multipart`, `text/template`, `html/template`, `embed`) for `smtp`; `github.com/resend/resend-go/v3`
v3.17.0 for `resend`; `go.opentelemetry.io/otel` (already in the otel atom) for the span.

**Storage**: N/A

**Testing**: initializr: godog BDD in `test/integration/` running the real binary; generated repos: godog BDD
(in-process fake) + `test/unit/pkg/` provider tests.

**Target Platform**: macOS/Linux CLI; generated services are Linux containers/servers.

**Project Type**: CLI code generator (templates embedded in the binary).

**Performance Goals**: N/A (generation time unchanged; generated email send is one call per item creation).

**Constraints**: default output byte-identical (golden); vendor names only in the selected provider's files; BDD
in-process only; template Go stable under the generated `make validate` (goimports, golines 150, betteralign,
deadcode); no secrets in output.

**Scale/Scope**: 1 catalog block + 1 option (2 values); 8 new lock atoms (4 bases `api.auth-*.server-*` × 2 values) + 8 otel pair atoms;
≈ 35 template files; 4 skills; 3 initializr Go files (domain entity, renderer, route).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Agent-first CLI** — `--email-provider` is one more declared route input (CLI flag + MCP option), structured
  field errors with the existing codes/exit classes, dry run unchanged, generation offline (SDK only appears in
  lockfiles and generated `go.mod`).
- [x] **II. Green on arrival** — `@gate` gains `--with email` and `--with email --email-provider resend`; `@gate_full`
  gains email with gin, `--auth none`, worker+rabbitmq, sqs, postgres, redis, http-client and otel (both providers).
- [x] **III. Architecture skills** — every generated file has a layer per research R3 (application usecase/service,
  integration adapter/email, infra dependency/properties, pkg); initializr changes are Domain (entity) →
  Integration·Out (renderer) → Integration·In (route) → Tests → Build, block by block.
- [x] **IV. BDD-first** — initializr features listed below are written red first; generated repos fake only the email
  client (the provider's raw transport interface); template golden tests are BDD; unit tests only for `pkg/smtp` /
  `pkg/resend`.
- [x] **V. Only what was selected** — every email file lives in `blocks/email`, `options/email-provider/<v>` or behind
  `[[if has "email"]]`; the other provider's package/skill/module never appears; drift check extended to the default
  variant `options/email-provider/smtp`.
- [x] **VI. No secrets** — `.env.example`/README carry names and local placeholders only; the BDD API key is the fake
  literal `re_test_key`; logs never carry addresses, subjects or bodies (R11).

Post-design re-check (after Phase 1): unchanged — all six ✅.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-028-email-block/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── cli-email-option.md
│   ├── generated-email.md
│   └── lock-atoms.md
├── checklists/
└── tasks.md
```

### Source Code (repository root)

```text
internal/domain/entity/generation_request.go          ← OptionOwners filled in ResolveOptions        [Domain]
internal/integration/renderer/render_context.go       ← lockBase/lockSuffixes/pairings scope options  [Integration·Out]
internal/integration/entrypoint/route/generate.go     ← emailProvider input                           [Integration·In]
templates/go/catalog.json                             ← email block + email-provider option
templates/go/base/
├── internal/application/service/create_item.go.tmpl  ← [[if has "email"]] notifyItemCreated after publish
├── internal/infra/dependency/application/create_item.go.tmpl ← passes integration.GetItemNotifier()
├── internal/infra/properties/properties.go.tmpl      ← Email + Smtp/Resend properties
├── import-allowlist.txt.tmpl                         ← otel line also for email
├── .env.example.tmpl, README.md.tmpl, docker-compose.yml.tmpl (no change: no service)
└── test/integration/steps/
    ├── step_definitions_test.go.tmpl                 ← env vars, SetEmailClient, register email/start steps
    └── given_start_steps_test.go.tmpl                ← NEW, [[if has "worker" "email"]] (step moved from worker)
templates/go/blocks/worker/test/integration/steps/given_worker_steps_test.go.tmpl ← start step removed
templates/go/options/server/{fiber,gin}/internal/infra/application.go.tmpl ← [[if has "email"]] email.Validate() first in Start
templates/go/blocks/email/
├── internal/application/usecase/notify_item_created.go.tmpl
├── internal/integration/adapter/{email_sender,item_notifier}.go.tmpl
├── internal/integration/email/{message,template}.go.tmpl
├── internal/integration/sender/item_notifier.go.tmpl
├── internal/integration/email/templates/item_created.{txt,html}
├── internal/infra/dependency/email/validate.go.tmpl
├── internal/infra/dependency/integration/{email_sender,item_notifier}.go.tmpl
├── test/integration/steps/{given_email_steps,then_email_steps}_test.go.tmpl
├── test/integration/features/items/items_email.feature.tmpl
└── test/integration/testdata/email/{item_created.txt,item_created.html,item_created_escaped.html}
templates/go/options/email-provider/smtp/
├── pkg/smtp/smtp.go.tmpl
├── internal/integration/sender/smtp_sender.go.tmpl
├── internal/infra/dependency/email/client.go.tmpl
├── test/integration/mock/email.go.tmpl
└── test/unit/pkg/smtp_test.go.tmpl
templates/go/options/email-provider/resend/           ← same five, resend variants
templates/go/blocks/otel/
├── internal/integration/sender/traced.go.tmpl         ← [[if has "email"]]
└── test/integration/features/telemetry/tracing.feature.tmpl ← send email scenario
templates/go/claude/
├── skills/blocks/email/{email.md,mock-email.md}
├── skills/options/email-provider/smtp/pkg-smtp.md
├── skills/options/email-provider/resend/pkg-resend.md
├── skills/core/replacing-a-client.md.tmpl            ← Email client section
└── root/CLAUDE.md.tmpl                               ← pkg list, block rows, faked boundaries
templates/go/modules/…                                ← make templates-gomod
scripts/sync-skills.sh                                ← + options/email-provider/smtp/*.md
.claude/skills/{email.md,mock-email.md,pkg-smtp.md}   ← make sync-skills
test/integration/
├── features/generate/generate_email.feature          ← NEW
├── features/generate/generate_help.feature           ← email-provider row
├── features/generate/generate_vendor_neutrality.feature ← email rows
├── features/generate/template_integrity.feature      ← email overlay + skills rows
├── features/catalog/catalog.feature                  ← `email integration available` row + text-catalog line (index 9, after otel: no index shifts)
├── features/gate/generated_repo_gate.feature         ← @gate / @gate_full rows
├── features/workspace/skill_drift.feature            ← options/email-provider/smtp row
└── testdata/vendor_terms.json                        ← Resend/resend allowed by email-provider=resend
```

**Structure Decision**: single Go project (initializr) whose product is the template tree; generated layout per
research R3.

## BDD feature files that lock each requirement

| Requirement | Feature file (initializr) | Generated-repo proof |
|---|---|---|
| FR-001, FR-003 | `generate/template_integrity.feature` (`email` overlay + skills), `catalog/catalog.feature` | — |
| FR-002 | `generate/generate_email.feature` (`@email_default_provider`, `@email_resend`, `@email_errors`), `generate/generate_help.feature` | — |
| FR-004–FR-008, FR-013–FR-015 | `generate/generate_email.feature` (`@email_files`) | `items/items_email.feature` (+ unit `pkg` tests) via `gate/generated_repo_gate.feature` |
| FR-007a | `generate/generate_email.feature` (start step file present) | `items_email.feature` `@email_required_config` |
| FR-007b | — | `telemetry/tracing.feature` `send email` scenario (gate row with otel) |
| FR-009, FR-016 | `generate/generate_email.feature` (`@email_skills`: `replacing-a-client.md` section, skill files per provider) | — |
| FR-010, FR-011 | `generate/generate_email.feature` (`go.mod` requires/doesn't require the SDK) | unit `pkg` tests |
| FR-012 | `generate/generate_email.feature` (`email.md` contains the logging rule) | — |
| FR-017 | `generate/generate_email.feature` (`.env.example`, README, CLAUDE.md mention the properties only with email) | — |
| FR-018 | `gate/generated_repo_gate.feature` (`go mod tidy` unchanged for every email row) | — |
| FR-019 | `generate/generate_vendor_neutrality.feature`, `gate/generated_repo_gate.feature` | — |
| FR-020 | `generate/golden_output.feature` (unchanged fixture) | — |
| FR-021 | `workspace/skill_drift.feature` | — |

## Implementation order (block by block)

1. **Tests (red)**: initializr feature files above + `vendor_terms.json` rows; prove red.
2. **Domain**: `OptionOwners` in `GenerationRequest.ResolveOptions`.
3. **Integration·Out**: renderer lock-atom scoping (`render_context.go`).
4. **Integration·In**: `route/generate.go` input.
5. **Templates** (each sub-tree uses the block of its inner path): catalog → application (usecase, service) →
   integration (adapters, email/, senders) → infra (getters, properties, validate, application start) → pkg
   (smtp, resend) → generated tests (mock, steps, feature, testdata, unit) → skills/docs.
6. **Build**: `make templates-gomod`, `make sync-skills`, `make sort-imports`, `make validate`, `make bdd`,
   `make gate-full`.

## Complexity Tracking

No constitution violations.

---
description: "Task list for INIT-028 email block"
---

# Tasks: email block — vendor-neutral transactional email with an SMTP or Resend client

**Input**: Design documents from `specs/INIT-028-email-block/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Decision ids**: `R1`–`R12` refer to the numbered decisions in `research.md`.

**Tests**: MANDATORY (constitution IV, BDD-first). Every story starts with Godog feature files in
`test/integration/features/` proven red before implementation. Template paths follow the block of their inner path
(CLAUDE.md "Templates" row): load that block's skills before editing them.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an incomplete task)
- **[Story]**: US1–US4 from spec.md

---

## Phase 1: Setup

- [x] T001 Branch `init-028` is on a freshly fetched `origin/main` (`git fetch origin && git rebase origin/main`); load the Tests block skills (`.claude/skills/bdd-testing.md`, `bdd-feature-files.md`, `bdd-step-definitions.md`, `testing-setup.md`, `mock-generic.md`) before writing any feature file

---

## Phase 2: Foundational (blocks every story)

**Purpose**: the catalog entry, CLI input and lock-atom scoping every email selection needs (R1, R2).

### Tests first (red)

- [x] T002 [P] Add rows to `test/integration/features/catalog/catalog.feature`: `| email | integration | available |` in the `@catalog_json` outline, and in `@catalog_requires_text` a line `And the stdout should match "(?m)^email\s+integration\s+available\s+-\s+Transactional email"`; `email` is block index 9 (after `otel`), so no existing index assertion changes
- [x] T003 [P] Add the row `| email-provider | \sstring | email client of the email block: smtp or resend \(default smtp\) |` between `db-schema` and `server` in `test/integration/features/generate/generate_help.feature`
- [x] T004 [P] Add `email` rows to `test/integration/features/generate/template_integrity.feature`: the overlay outline (`| email |`) and `@template_block_skills` (`| email | email.md |`, `| email | mock-email.md |`)
- [x] T005 Create `test/integration/features/generate/generate_email.feature` (`@all @email`) with the option scenarios of `contracts/cli-email-option.md`, reusing existing generic steps only: `@email_default_provider` (`--with email` → exit 0, `result.options.email-provider` = `smtp`, `out/pkg/smtp/smtp.go` exists, `out/pkg/resend` does not exist, `out/go.mod` does not contain `resend-go`), `@email_resend` (`--with email --email-provider resend` → `result.options.email-provider` = `resend`, `out/pkg/resend/resend.go` exists, `out/pkg/smtp` does not, `out/go.mod` contains `github.com/resend/resend-go/v3`), `@email_errors` outline (`--with email --email-provider sendgrid` → field `email-provider`, message `use one of smtp, resend`; `--email-provider resend` alone → `not offered`; both write nothing), `@email_mcp` (MCP generate with `"options": {"email-provider": "resend"}` → `result.structuredContent.result.options.email-provider` = `resend`), `@email_absent` (default generation: `out/internal/integration/email` and `out/.claude/skills/email.md` do not exist; `result.options.email-provider` does not exist)
- [x] T006 Run `make bdd-fast TAG=@email` and `make bdd-fast TAG=@catalog_json` and record that the new scenarios fail (red)

### Implementation

- [x] T007 Domain (load `entities.md`, `enums.md`, `comments.md`, `naming-conventions.md`): add `OptionOwners map[string]string` to `GenerationRequest` in `internal/domain/entity/generation_request.go`, filled in `ResolveOptions` with option name → block id for every non-`PerInstance` option of a selected block; `make sort-imports`
- [x] T008 Integration·Out (load `comments.md`, `naming-conventions.md`): in `internal/integration/renderer/render_context.go` add `optionOwners` (cloned from the request); `lockBase()` appends only options whose owner is an entrypoint block (`slices.Contains(r.Entrypoints, owner)`) ; `lockSuffixes()` renders an integration that owns options as `<id>.<option>-<value>` (options sorted by name), and `lockAtoms()` uses the same suffixed name when the integration is in `pairings`; existing selections produce identical atoms (no integration owns a non-instance option today)
- [x] T009 Integration·In (load `controllers.md`, `dtos.md`, `adapters.md`): add `{Name: "emailProvider", Flag: "email-provider", Option: "email-provider", Kind: inputkind.Text, Help: "email client of the email block: smtp or resend (default smtp)"}` between `dbSchema` and `server` in `internal/integration/entrypoint/route/generate.go`; the MCP `options` input's help example (`{"server": "gin", "auth": "none"}`) stays unchanged
- [x] T010 Add the `email` block of `data-model.md` to `templates/go/catalog.json` after `otel` (kind `integration`, option `email-provider` default `smtp` values `["smtp","resend"]`, skills `["email.md","mock-email.md"]`, no `pairs`)
- [x] T011 Create empty overlay roots so the integrity rows resolve: `templates/go/blocks/email/`, `templates/go/options/email-provider/smtp/`, `templates/go/options/email-provider/resend/`, `templates/go/claude/skills/blocks/email/`, `templates/go/claude/skills/options/email-provider/{smtp,resend}/` (filled by the story phases)

**Checkpoint**: `@catalog_json`, `@generate_help`, `@email_errors` green; `make bdd-fast` otherwise unchanged.

---

## Phase 3: User Story 1 — SMTP email from a generated service (P1) 🎯 MVP

**Goal**: `--with email` generates a repo that sends the item-created email over SMTP and is green on arrival.

**Independent test**: `make bdd TAG=@generated_repo_gate` row `--with email`; `generate_email.feature` `@email_files`.

### Tests first (red)

- [x] T012 [US1] Add `@email_files` to `test/integration/features/generate/generate_email.feature`: after `--with email`, every `+`/`S` path of `contracts/generated-email.md` exists; `out/internal/application/service/create_item.go` contains `notifyItemCreated`; `out/internal/integration/sender/item_notifier.go` contains `EML-01500`; `out/internal/infra/dependency/email/validate.go` contains `EMAIL_NOTIFY_TO is required`; `out/.env.example` contains `EMAIL_NOTIFY_TO=` and `SMTP_HOST=`; `out/README.md` contains `EMAIL_FROM`; `out/test/integration/features/items/items_email.feature` contains `@email_golden`; and with `--entrypoint api` (no email) `out/.env.example` does not contain `EMAIL_`
- [x] T013 [US1] Add `| --with email |` to the `@gate` examples of `test/integration/features/gate/generated_repo_gate.feature`, and to `@gate_full`: `| --server gin --with email |`, `| --auth none --with email,http-client |`, `| --entrypoint api,worker --with email,rabbitmq,redis |`, `| --with email,postgres,sqs |`, `| --with email,otel |`, `| --server gin --auth none --with email,otel,mysql,redis,sqs,http-client |`
- [x] T014 [US1] Run `make bdd-fast TAG=@email_files` → red

### Generated application layer (Application block: `usecases.md`, `services.md`, `adapters.md`)

- [x] T015 [P] [US1] Create `templates/go/blocks/email/internal/application/usecase/notify_item_created.go.tmpl`: `type NotifyItemCreated interface { Notify(ctx context.Context, item entity.Item) error }`
- [x] T016 [US1] Edit `templates/go/base/internal/application/service/create_item.go.tmpl`: under `[[- if has "email"]]` add field/param `notifyItemCreated usecase.NotifyItemCreated` (last, betteralign order) and call `c.notifyItemCreated.Notify(ctx, created)` after the event publish, returning `entity.Item{}, err` on error; the default render stays byte-identical

### Generated integration layer (Integration·Out: `adapters.md`, `dtos.md`; the new folder is described in `email.md`)

- [x] T017 [P] [US1] Create `templates/go/blocks/email/internal/integration/adapter/email_sender.go.tmpl` (`EmailSender{ Send(ctx, msg email.Message) error }`) and `item_notifier.go.tmpl` (`ItemNotifier{ usecase.NotifyItemCreated }`)
- [x] T018 [P] [US1] Create `templates/go/blocks/email/internal/integration/email/message.go.tmpl`: `Message{Template, To, Subject, Text, Html, ReplyTo, Tags}`, `Tag{Name, Value}`, `Validate() error` (no recipient / empty recipient / no subject / no body → error whose text names the rule, never a value) and `ErrSendFailed` per `data-model.md` and R11
- [x] T019 [P] [US1] Create `templates/go/blocks/email/internal/integration/email/template.go.tmpl` (`//go:embed templates`, `Body{Text, Html}`, `NewTemplate[T](name)` parsing `templates/<name>.txt` with `text/template` and `.html` with `html/template`, panicking on parse error; `Render(data T) (Body, error)`) and the plain files `templates/go/blocks/email/internal/integration/email/templates/item_created.txt` (`The item "{{.Name}}" was created.` + newline) and `item_created.html` (minimal `<!doctype html>` page with `<p>The item <strong>{{.Name}}</strong> was created.</p>`)
- [x] T020 [US1] Create `templates/go/blocks/email/internal/integration/sender/item_notifier.go.tmpl`: `NewItemNotifier(sender adapter.EmailSender, to []string) adapter.ItemNotifier`; renders `item_created` with `{Name}`, subject `Item created: <name>`, tag `type=item-created`, `Template: "item_created"`; any error → `errs.InternalServerError(err, "EML-01500", "failed to send the item created email")`; logs only `{"template", "recipients"}` (R11)
- [x] T021 [US1] Create `templates/go/options/email-provider/smtp/internal/integration/sender/smtp_sender.go.tmpl`: `NewSmtpSender(helper smtp.Helper, from string) adapter.EmailSender` — `msg.Validate()`, Debug Started/Finished with `{template, recipients}`, maps to `smtp.Email`; any helper error → Error log `{template, recipients}` and return `ErrSendFailed` (declared in `message.go`: `errors.New("email send failed")`), never the provider error

### Generated provider package (Packages: `pkg-generic.md`; new `pkg-smtp.md`)

- [x] T022 [US1] Create `templates/go/options/email-provider/smtp/pkg/smtp/smtp.go.tmpl` per R4/R6: `Api` (`SendMail(ctx, from, to, message []byte) error`), `Client(host, port, username, password string) Api` (DialContext; deadline = context deadline or now+10 s, whichever is sooner, set on the connection; `smtp.NewClient`, STARTTLS when offered, PlainAuth only when username set), `Email`/`Tag`, `Helper` + `Smtp(api Api, logger loggerAdapter) Helper` building `multipart/alternative` (text part then HTML part, `From`, `To`, `Reply-To`, `mime.QEncoding`-encoded `Subject` (CR/LF never reach the header), `MIME-Version`, `X-Tag-<Name>` headers); local `loggerAdapter` interface; never logs addresses or bodies
- [x] T023 [P] [US1] Create `templates/go/options/email-provider/smtp/test/unit/pkg/smtp_test.go.tmpl`: helper driven by an in-test `Api` (no network, `unit-testing.md` Rule 4); assert envelope recipients, both MIME parts, `Reply-To`, `X-Tag-Type`, and that a subject containing `\r\nBcc: x@example.com` arrives encoded with no `Bcc` header; a client error → returned unchanged

### Generated infrastructure (Infrastructure: `dependency-injection.md`, `properties.md`, `rest-router.md`)

- [x] T024 [US1] Edit `templates/go/base/internal/infra/properties/properties.go.tmpl`: under `[[if has "email"]]` add `Email *email{From string; NotifyTo []string}` (`EMAIL_FROM`, `EMAIL_NOTIFY_TO` split on `,` and trimmed, empty → nil); under `[[if eq (option "email-provider") "smtp"]]` `Smtp *smtp{Host, Port, Username, Password}` (`SMTP_PORT` default `587`); under `resend` `Resend *resend{ApiKey, BaseUrl}`; keep betteralign field order and `strconv` import conditions
- [x] T025 [US1] Create `templates/go/blocks/email/internal/infra/dependency/email/validate.go.tmpl`: `Validate() error` returning `errors.New("<NAME> is required")` for the first empty of `EMAIL_FROM`, `EMAIL_NOTIFY_TO`, then `SMTP_HOST` (smtp) / `RESEND_API_KEY` (resend)
- [x] T026 [US1] Create `templates/go/options/email-provider/smtp/internal/infra/dependency/email/client.go.tmpl`: `GetEmailClient() smtp.Api` (`sync.Once`, `smtp.Client(props…)`, no closer: one connection per send) and `SetEmailClient(client smtp.Api)` (consumes the once, assigns only)
- [x] T027 [US1] Create `templates/go/blocks/email/internal/infra/dependency/integration/email_sender.go.tmpl` (`GetEmailSender() adapter.EmailSender` building `sender.NewSmtpSender(smtp.Smtp(emailDependency.GetEmailClient(), logger.LoggerWrapper()), props.Email.From)` or the resend equivalent by `option "email-provider"`, wrapped in `sender.NewTracedSender(…)` when `has "otel"`; extend the `pkg/logger/wrapper.go.tmpl` render condition with `"email"`) and `item_notifier.go.tmpl` (`GetItemNotifier() adapter.ItemNotifier` → `sender.NewItemNotifier(GetEmailSender(), props.Email.NotifyTo)`)
- [x] T028 [US1] Edit `templates/go/base/internal/infra/dependency/application/create_item.go.tmpl` to pass `integration.GetItemNotifier()` under `[[- if has "email"]]` (one argument per line)
- [x] T029 [US1] Edit `templates/go/options/server/fiber/internal/infra/application.go.tmpl` and `templates/go/options/server/gin/internal/infra/application.go.tmpl`: under `[[- if has "email"]]` call `email.Validate()` first in `Start` (before `worker.Validate()`), returning its error
- [x] T030 [US1] Edit `templates/go/base/import-allowlist.txt.tmpl` line `[[- if and (has "otel") (has "sqs" "rabbitmq")]]` → `(has "sqs" "rabbitmq" "email")`

### Generated tests (Tests block skills)

- [x] T031 [US1] Create `templates/go/options/email-provider/smtp/test/integration/mock/email.go.tmpl`: `EmailClient` implementing `smtp.Api`, parsing the MIME bytes (`net/mail`, `mime/multipart`, `mime.WordDecoder`) into `SentEmail{From, To, ReplyTo, Subject, Text, Html, Tags map[string]string}`; `Sent()`, `Fail(err)`, `Reset()`; mutex-guarded
- [x] T032 [US1] Create `templates/go/base/test/integration/steps/given_start_steps_test.go.tmpl` rendered only `[[if has "worker" "email"]]` holding `registerGivenStartSteps` with the step `^starting the application with "([^"]*)" set to "([^"]*)" should fail with "([^"]*)"$` and its function moved verbatim from `templates/go/blocks/worker/test/integration/steps/given_worker_steps_test.go.tmpl` (remove it and its now-unused imports there)
- [x] T033 [US1] Create `templates/go/blocks/email/test/integration/steps/given_email_steps_test.go.tmpl` (`the email client is unavailable` → `test.email.Fail(errors.New("email client unavailable"))`) and `then_email_steps_test.go.tmpl` with the steps of `contracts/generated-email.md` (count; addressed to; field `subject|text|html|from|replyTo` containing; field `text|html` equal to the file under `test/integration/testdata/` after `t.expand`); keep each file under the step-file size limit
- [x] T034 [US1] Edit `templates/go/base/test/integration/steps/step_definitions_test.go.tmpl` under `[[if has "email"]]`: `email *mock.EmailClient` in `testUtils`, created once, `Reset()` per scenario, `emailDependency.SetEmailClient(test.email)`, env `EMAIL_FROM=no-reply@example.com`, `EMAIL_NOTIFY_TO=team@example.com`, `SMTP_HOST=localhost` (smtp) / `RESEND_API_KEY=re_test_key` (resend); register `registerGivenEmailSteps`/`registerThenEmailSteps`, and `registerGivenStartSteps` under `[[if has "worker" "email"]]` (replacing the worker-only registration of the moved step)
- [x] T035 [US1] Create `templates/go/blocks/email/test/integration/features/items/items_email.feature.tmpl` (`@all @items_email`, Background like `items_events.feature.tmpl` for jwt and http-client) with scenarios `@email_created`, `@email_golden` (names `Announced` and `<b>Bold</b>`), `@email_updated_deleted`, `@email_failure` (500 `EML-01500`, list length 1), `@email_required_config` (`EMAIL_NOTIFY_TO` set to `""` → fails with `EMAIL_NOTIFY_TO is required`); the provider credential check (`SMTP_HOST` / `RESEND_API_KEY is required`) lives in `options/email-provider/<v>/test/integration/features/items/email_client.feature`, so `items_email.feature` stays identical across providers
- [x] T036 [P] [US1] Create golden files `templates/go/blocks/email/test/integration/testdata/email/item_created.txt`, `item_created.html`, `item_created_escaped.html` matching T019's templates for `Announced` and `<b>Bold</b>` (escaped `&lt;b&gt;Bold&lt;/b&gt;`)

### Generated docs

- [x] T037 [US1] Edit `templates/go/base/.env.example.tmpl` and `templates/go/base/README.md.tmpl` under `[[if has "email"]]`: blocks-table row (`email` — item-created notification by email through SMTP or Resend; send failures return 500), property rows/lines for `EMAIL_FROM`, `EMAIL_NOTIFY_TO` and the chosen provider's properties with local placeholders only (R8); default render unchanged
- [x] T038 [US1] Edit `templates/go/claude/root/CLAUDE.md.tmpl`: pkg list (`smtp`/`resend` by option), Integration·Out paths `email/**` → `.claude/skills/email.md`, Packages `pkg-smtp.md`/`pkg-resend.md`, Tests `mock-email.md`, faked-boundaries sentence "the email client via an in-memory client"; all under `[[if has "email"]]`

### Build

- [x] T039 [US1] Run `make templates-gomod` (adds `templates/go/modules/api.*+email.email-provider-{smtp,resend}` and otel pair atoms; commit whatever it writes to `corrections.json`), then `make bdd TAG=@email` and the `--with email` gate row → green

**Checkpoint**: US1 complete — SMTP repos green on arrival.

---

## Phase 4: User Story 2 — Resend at generation time (P1)

**Goal**: `--email-provider resend` swaps only the provider pieces.

**Independent test**: gate row `--with email --email-provider resend`; `@email_resend`; identical feature file.

### Tests first (red)

- [x] T040 [US2] Add to `generate_email.feature` `@email_resend_files`: with resend, every `+`/`R` path of `contracts/generated-email.md` exists and every `S` path does not; `out/.env.example` contains `RESEND_API_KEY=` and not `SMTP_HOST`; plus `@email_same_feature`: the generated `test/integration/features/items/items_email.feature` of an smtp and a resend repo have the same content (existing "save the content"/"should have the saved content" steps)
- [x] T041 [US2] Add `| --with email --email-provider resend |` to `@gate`, and to `@gate_full`: `| --server gin --auth none --with email,otel --email-provider resend |`, `| --entrypoint api,worker --with email,rabbitmq,postgres --email-provider resend |`
- [x] T042 [US2] Add vendor rows: in `test/integration/testdata/vendor_terms.json` terms `Resend` and `resend` allowed by `email-provider=resend`; in `generate_vendor_neutrality.feature` examples `| --with email | server=fiber,auth=jwt,email |` and `| --with email --email-provider resend | server=fiber,auth=jwt,email,email-provider=resend |`; run `make bdd-fast TAG=@email_resend_files` → red

### Implementation

- [x] T043 [P] [US2] Create `templates/go/options/email-provider/resend/pkg/resend/resend.go.tmpl` per R4/R5: `Api` (`SendWithContext`), `Email`/`Tag`, `Helper` + `Resend(api Api, logger loggerAdapter) Helper` mapping to `resendSdk.SendEmailRequest` (`From`, `To`, `Subject`, `Text`, `Html`, `ReplyTo`, `Tags`); SDK imported as `resendSdk "github.com/resend/resend-go/v3"`
- [x] T044 [P] [US2] Create `templates/go/options/email-provider/resend/test/unit/pkg/resend_test.go.tmpl`: helper driven by an in-test `Api` (no network, `unit-testing.md` Rule 4); assert every `SendEmailRequest` field; a client error → returned unchanged
- [x] T045 [P] [US2] Create `templates/go/options/email-provider/resend/internal/integration/sender/resend_sender.go.tmpl` (`NewResendSender(helper resend.Helper, from string) adapter.EmailSender`, same validation, logging and `ErrSendFailed` mapping as T021)
- [x] T046 [US2] Create `templates/go/options/email-provider/resend/internal/infra/dependency/email/client.go.tmpl`: `GetEmailClient() resend.Api` — cloned transport, `resendSdk.NewCustomClient(&http.Client{Transport: transport, Timeout: 10 * time.Second}, props.Resend.ApiKey)`, `BaseURL` from `RESEND_BASE_URL` when set (panic on parse error), closer `lifecycle.GetRegistry().Register("email client", …CloseIdleConnections…)`, returns `client.Emails`; `SetEmailClient(client resend.Api)`
- [x] T047 [US2] Create `templates/go/options/email-provider/resend/test/integration/mock/email.go.tmpl`: `EmailClient` implementing `resend.Api`, recording `SentEmail` from the request (tags → map), same exported API as T031
- [x] T048 [US2] Run `make templates-gomod` if T039 ran before the resend imports existed, then `make bdd TAG=@email` and the resend gate row → green

**Checkpoint**: both providers green; feature files identical.

---

## Phase 5: User Story 3 — swap the client in one function (P2)

**Goal**: `replacing-a-client.md` documents the email getter; only the getter imports the provider package.

**Independent test**: `@email_replacing_a_client`.

- [x] T049 [US3] Add `@email_replacing_a_client` to `generate_email.feature`: with `--with email`, `out/.claude/skills/replacing-a-client.md` contains `## Email client`, `internal/infra/dependency/email/client.go`, `GetEmailClient() smtp.Api`, `SetEmailClient`; with resend it contains `GetEmailClient() resend.Api`; without email it does not contain `## Email client`; and no file under `out/internal/application` or `out/internal/domain` matches `pkg/smtp|pkg/resend|resend-go` (existing "no file under … should match" step) → red
- [x] T050 [US3] Edit `templates/go/claude/skills/core/replacing-a-client.md.tmpl`: `[[- if has "email"]]` section "Email client" (file, function, returned type per option, test hook `SetEmailClient`, closer: none for smtp / idle connections for resend) followed by "Swapping in a provider's HTTP API": implement the same `Api` method in the getter over the provider's SDK or `net/http` (or return a different `adapter.EmailSender` from `GetEmailSender`), keep `SetEmailClient`, prove with `make validate` + `make bdd`; the wording names no vendor (Resend appears only in the resend-variant lines, guarded by `[[if eq (option "email-provider") "resend"]]`); → green

---

## Phase 6: User Story 4 — shipped guidance and the logging rule (P2)

**Goal**: email skills ship per selection; the logging rule is stated and followed; otel traces sends.

**Independent test**: `@email_skills`, `@skill_drift`, otel gate row.

- [x] T051 [US4] Add `@email_skills` to `generate_email.feature`: `--with email` → `.claude/skills/email.md`, `mock-email.md`, `pkg-smtp.md` exist, `pkg-resend.md` does not; resend → the reverse for the two `pkg-*`; default → none of the four; `email.md` contains `never log message bodies, codes or full addresses`; and add `| options/email-provider/smtp |` to `@skill_drift_go` in `test/integration/features/workspace/skill_drift.feature` → red
- [x] T052 [P] [US4] Write `templates/go/claude/skills/blocks/email/email.md` (port, `internal/integration/email/` folder and file roles, template pattern + embedded files + golden BDD, item notifier and `EML-01500`, properties and required ones, otel span, the logging rule verbatim: "never log message bodies, codes or full addresses — log the template name and the recipient count")
- [x] T053 [P] [US4] Write `templates/go/claude/skills/blocks/email/mock-email.md` (fake per provider, `SentEmail`, `Fail`, `Reset`, steps)
- [x] T054 [P] [US4] Write `templates/go/claude/skills/options/email-provider/smtp/pkg-smtp.md` and `templates/go/claude/skills/options/email-provider/resend/pkg-resend.md` (package API, MIME/SDK mapping, getter, unit test, logging rule)
- [x] T055 [US4] Create `templates/go/blocks/otel/internal/integration/sender/traced.go.tmpl` (renders only `[[if has "email"]]`): `NewTracedSender(sender adapter.EmailSender) adapter.EmailSender`, span `send email`, `trace.SpanKindClient`, attributes `email.template`, `email.recipient.count`, error recording like `publisher/traced.go.tmpl`; add to `templates/go/blocks/otel/test/integration/features/telemetry/tracing.feature.tmpl` an `[[if has "email"]]` scenario: creating an item records `send email` in the same trace as `POST /v1/items`
- [x] T056 [US4] Edit `scripts/sync-skills.sh` to also copy `templates/go/claude/skills/options/email-provider/smtp/*.md`; run `make sync-skills` (adds `.claude/skills/email.md`, `mock-email.md`, `pkg-smtp.md`); `make bdd-fast TAG=@email_skills` and `TAG=@skill_drift` → green

---

## Phase 7: Polish & cross-cutting

- [x] T057 Update this repo's `CLAUDE.md` "Working on templates" bullet on lock atoms with one sentence: an integration block's own (non-instance) option is locked inside that block's atom (`api.server-gin+email.email-provider-resend`), not in the base
- [x] T058 Run `make sort-imports`, `make validate`, `make bdd` (incl. `@gate`, `@golden_output` with no fixture change, `@vendor_neutrality`) and `make gate-full`; all green
- [x] T059 Self-review per CLAUDE.md checklist (skills per block, minimal change, generic steps, step files < ~200 lines, setters only assign) and run `/refactor-diff` until clean

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 (T007 → T008 → T009/T010 → T011) → US1 → US2 → US3 / US4 (independent of each other) → Polish.
- US2 reuses every `+` file from US1 (port, templates, notifier, steps, feature); only `R` files are new.
- T039/T048 (`make templates-gomod`) must follow all import-changing template tasks of their story.
- T055 depends on T017 (port) and T027 (getter wraps the traced sender).

## Parallel Opportunities

- Phase 2 tests T002–T004 in parallel.
- US1: T015, T017, T018, T019, T023, T036 in parallel (different files); US2: T043–T045 in parallel; US4: T052–T054 in parallel.

## Implementation Strategy

MVP = Phases 1–3 (SMTP). Then US2 (Resend, the owner's explicit add-on), US3/US4 docs and tracing, Polish. The PR
covers all phases; it merges only with `make gate-full` green.

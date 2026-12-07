# Feature Specification: email block — vendor-neutral transactional email with an SMTP or Resend client

**Feature Branch**: `init-028`

**Created**: 2026-12-06

**Status**: Draft

**Input**: GitHub issue #52 (INIT-028 "Email block: neutral sender port, SMTP default, in-process fake") plus the task
owner's request in `/spec-task`: "can we also add pkg for resend as an option to build". Issue scope: "`--with email`.
The port is `Send(ctx, message)`: to, subject, text, HTML, reply-to, tags. One getter builds the client. The default
implementation is SMTP (works with any provider that offers SMTP); the `replacing-a-client` skill shows how to swap in
a provider's HTTP API. Templates: a small text and HTML template pattern in the integration layer, with golden-file
tests. In-memory fake that records sent messages; step definitions assert on recipient, subject and body content. A
logging rule in the skill: never log message bodies, codes or full addresses. Constraints: architecture unchanged,
golden test, neutral naming, BDD in-process only. Done when every allowed combination including `email` passes
`make validate` and its BDD suite."

## Clarifications

### Session 2026-12-06

Decided by the task owner before specification:

- Q: How is Resend offered next to the SMTP default? → A: as a **block option** of `email`:
  `--with email --email-provider smtp|resend` (default `smtp`), like `--server fiber|gin`. `smtp` ships a generated
  `pkg/smtp` built on the Go standard library; `resend` ships a generated `pkg/resend` built on the official Resend Go
  SDK. The neutral port, the fake and the BDD suite are identical for both; only the client package and the getter body
  differ.
- Q: What does the generated item example send? → A: creating an item sends **one** notification email (plain text +
  HTML, subject naming the item) to a configured recipient; update and delete send nothing.
- Q: What happens when the send fails during item creation? → A: mirror the sqs/rabbitmq publish failure: HTTP 500 with
  an email error code, and the item stays stored.

Settled from code during specification (no question needed):

- Block options already reach the CLI as flags declared in `internal/integration/entrypoint/route/generate.go`
  (`--db-schema`, `--server`, `--auth`), are validated as "not offered by the selected blocks" when their block is
  absent (`internal/domain/entity/generation_request.go`), and get overlay directories
  `templates/go/options/<option>/<value>/` and `templates/go/claude/skills/options/<option>/<value>/`
  (`internal/integration/renderer/source.go`). Because option overlay directories are keyed by option name only, the
  option is named `email-provider` (a bare `provider` would collide with future blocks).
- The lockfile script (`scripts/lockfiles/main.go`, `optionAssignments` for integration blocks) already locks an
  integration block's options inside the integration atom (`<base>+email.email-provider-smtp`), but the renderer's
  `lockBase()` (`internal/integration/renderer/render_context.go`) folds every non-instance option into the entrypoint
  base. The renderer must therefore scope an integration block's options to that block's atom; otherwise a selection
  with `email` would ask for a base atom (`api.auth-jwt.email-provider-smtp.server-fiber`) that is never locked.
- The publish failure contract to mirror is `errs.InternalServerError(err, "PUB-01500", …)` in
  `templates/go/blocks/messaging/internal/integration/publisher/item_event.go.tmpl`, asserted by `@events_failure` in
  `templates/go/blocks/sqs/test/integration/features/items/items_events.feature.tmpl`.
- Vendor neutrality is enforced by `test/integration/testdata/vendor_terms.json` +
  `generate_vendor_neutrality.feature`; "SMTP" is a protocol, not a vendor, and is not a vendor term.
- Resend Go SDK verified at `github.com/resend/resend-go/v3` v3.17.0 (latest): `resend.NewCustomClient(httpClient,
  apiKey)`, `Client.BaseURL *url.URL`, `Client.Emails.SendWithContext(ctx, *SendEmailRequest)` with `From`, `To`,
  `Subject`, `Html`, `Text`, `ReplyTo`, `Tags []Tag{Name, Value}`; it depends only on the standard library at runtime.
- The generated coverage gate measures `./internal/...` only (`templates/go/base/Makefile.tmpl`, `tests` target), so
  `pkg/smtp` and `pkg/resend` are verified by the generated unit suite, not by coverage.

### Session 2026-12-06 (speckit-clarify)

- Q: With `--with email,otel`, is sending email traced? → A: yes, with a **neutral span**: a tracing decorator around
  the sender port, applied in the email getter (like `publisher/traced.go` for publishers), records one span
  `send email` per `Send` with only the template name and recipient count as attributes (no addresses, subject or
  body); identical for `smtp` and `resend`; it uses only the OpenTelemetry API already in the `otel` atom, so no pair
  atom and no HTTP instrumentation of the Resend SDK.
- Q: What happens when no notification recipient is configured? → A: in practice a service never sends without a
  configured sender and recipient, so the email configuration is **required**: `EMAIL_FROM`, `EMAIL_NOTIFY_TO` and
  the provider's credential (`SMTP_HOST` for `smtp`, `RESEND_API_KEY` for `resend`) must be non-empty, and
  application start fails with an error naming the first missing property (same pattern as `worker.Validate()` →
  `application.Start`, `templates/go/blocks/worker/internal/infra/server/worker/worker.go.tmpl`).
- Settled from code (no question): a send failure inside the worker's `items.commands` consumer surfaces as
  `EML-01500`, a 5xx, which the consumer's `classify` (`templates/go/blocks/worker/internal/integration/entrypoint/
  consumer/item.go.tmpl`) already treats as retryable → retry, then dead-letter, exactly like `PUB-01500` today; no
  new consumer behaviour.

## User Scenarios & Testing *(mandatory)*

The "users" are developers and AI agents that generate a service with initializr and need it to send transactional
email, and teams that later replace how the email client is built with their own provider or platform library.

### User Story 1 - A generated service sends transactional email through SMTP (Priority: P1)

A developer generates a service with `--with email` (any server, any auth, any other blocks). The service exposes a
vendor-neutral way to send an email (recipients, subject, plain-text body, HTML body, reply-to, tags). The default
client speaks SMTP, so it works with any mail provider that offers SMTP credentials. The item example demonstrates it:
creating an item sends a notification email, rendered from a small text + HTML template, to the configured recipient.
The generated repository builds, passes its own quality gate and its own BDD suite, fully in-process.

**Why this priority**: It is the feature as written in the issue.

**Independent Test**: Generate with `--with email`; inside the generated repo `make setup`, `make validate`,
`make bdd` and `make unit` pass, `git status` stays clean after `make validate`, and `go mod tidy` changes nothing.
The generated BDD suite proves the item-created email (recipient, subject, text and HTML bodies) with an in-memory
fake that records sent messages.

**Acceptance Scenarios**:

1. **Given** a repo generated with `--with email`, **When** a scenario creates an item named "Announced", **Then** the
   fake has recorded exactly 1 email, sent to the configured recipient, whose subject contains "Announced" and whose
   text and HTML bodies both contain "Announced".
2. **Given** the same repo, **When** a scenario updates and then deletes that item, **Then** no further email is
   recorded (still exactly 1).
3. **Given** the same repo with the email client failing, **When** a scenario creates an item, **Then** the response is
   500 with error code `EML-01500`, and listing items afterwards shows the item stored.
4. **Given** the same repo, **When** its BDD suite creates items named "Announced" and `<b>Bold</b>`, **Then** the
   sent text and HTML bodies equal the golden files shipped with the suite (the HTML one escaped); **When** I run
   `make unit`, **Then** the client package's own in-process tests pass.
5. **Given** `initializr new go … --with email` with no `--email-provider`, **When** it generates, **Then** the result
   reports option `email-provider` = `smtp` and the repo contains `pkg/smtp` and no `pkg/resend`.

---

### User Story 2 - A team picks Resend at generation time (Priority: P1)

A developer whose team uses Resend generates with `--with email --email-provider resend`. The repo then contains a
`pkg/resend` client helper built on the official Resend SDK instead of the SMTP one; everything else — the neutral
sender port, the templates, the item example, the fake and the BDD scenarios — is identical to the SMTP variant.

**Why this priority**: Explicitly requested by the task owner ("add pkg for resend as an option to build").

**Independent Test**: Generate with `--with email --email-provider resend`; the same gate as story 1 passes; the repo
contains `pkg/resend`, no `pkg/smtp`; Resend is named only by files that exist or render differently because
`email-provider=resend` was chosen (the vendor-neutrality check allows the term only for that option value), and an
SMTP repo names Resend nowhere.

**Acceptance Scenarios**:

1. **Given** `--with email --email-provider resend`, **When** I generate, **Then** `pkg/resend` exists, `pkg/smtp`
   does not, and `go.mod` requires `github.com/resend/resend-go/v3`.
2. **Given** that repo, **When** its BDD suite runs, **Then** the same item-email scenarios as the SMTP variant pass
   unchanged (same feature file content).
3. **Given** `--email-provider resend` **without** `--with email`, **When** I generate, **Then** it fails with a field
   error on `email-provider` saying the option is not offered by the selected blocks, and nothing is written.
4. **Given** `--with email --email-provider sendgrid`, **When** I generate, **Then** it fails with a field error on
   `email-provider` listing `smtp, resend`, and nothing is written.

---

### User Story 3 - A team swaps the email client by editing one function (Priority: P2)

A team that wants another provider's HTTP API (or its own platform mail library) replaces the body of the single email
client getter. Nothing else changes: no edits in domain, application, integration, controllers, DTOs or BDD steps.

**Why this priority**: The repo-wide "one place per external client" rule and the issue's explicit
`replacing-a-client` requirement.

**Independent Test**: The email client is constructed only in its getter under `internal/infra/dependency/email/`;
no file under `internal/domain/` or `internal/application/` imports `pkg/smtp`, `pkg/resend` or the Resend SDK; the SDK
itself is imported only by `pkg/resend`, the client getter and test files; the generated `replacing-a-client.md` has an
"Email client" section naming the getter's file, function, returned type and test hook, and explaining how to swap in
another provider's HTTP API by editing only `internal/infra/dependency/**`.

**Acceptance Scenarios**:

1. **Given** a repo generated with `--with email`, **When** I read `.claude/skills/replacing-a-client.md`, **Then** it
   has an "Email client" section with the getter's file, function, returned type, test hook and a "swap in a provider's
   HTTP API" walkthrough; without `email` the section is absent.
2. **Given** either provider, **When** I search `internal/domain/` and `internal/application/` for imports of the
   provider package or the Resend SDK, **Then** there are none; the SDK appears only in `pkg/resend`, the client getter
   and test files.
3. **Given** either provider, **When** `make validate` runs (`check-imports`, `deadcode`), **Then** it passes with no
   allowlist change for the inner layers.

---

### User Story 4 - Shipped guidance keeps email safe to operate (Priority: P2)

A developer or agent working in a generated repo reads an `email.md` skill that explains the port, the message
template pattern and its golden tests, the fake and the steps, the properties, and a logging rule: never log message
bodies, codes (one-time codes, tokens, links carrying secrets) or full addresses — log the template name and the
recipient count only. A provider skill (`pkg-smtp.md` or `pkg-resend.md`) documents
the chosen client package, and `mock-email.md` documents the fake.

**Why this priority**: The issue requires the logging rule; the skills are how generated repos stay compliant.

**Independent Test**: Generated `.claude/skills/` contains `email.md`, `mock-email.md` and exactly one of
`pkg-smtp.md` / `pkg-resend.md` matching the option; the repo's own `.claude/skills/` copies match the template
sources (`@skill_drift`); the generated code itself never passes a message body, subject or full address to the
logger.

**Acceptance Scenarios**:

1. **Given** `--with email`, **When** I list `.claude/skills/`, **Then** `email.md`, `mock-email.md` and `pkg-smtp.md`
   exist and `pkg-resend.md` does not; with `--email-provider resend` it is the other way round for the two `pkg-*`
   files; without `email` none of the four exist.
2. **Given** `email.md`, **When** I read it, **Then** it contains the logging rule forbidding message bodies, codes and
   full addresses in logs.

---

### Edge Cases

- **`email` with `--auth none`, `--server gin`, `worker`, any database, redis, sqs, rabbitmq, http-client, otel**: the
  block composes with every other block; each such combination is generated, builds and passes its gate (every
  "allowed combination" the lockfile tooling enumerates).
- **`email` with `worker` + `rabbitmq`**: items created by the `items.commands` consumer go through the same create
  service, so they send the notification too; a send failure there follows the consumer's existing failure handling
  (retry, then dead-letter), with no new behaviour.
- **`email` with `sqs` or `rabbitmq`**: item creation publishes the event and sends the email; if the email fails the
  response is `EML-01500` even though the event was already published (the item and its event stay, matching the
  existing "failed publish keeps the item" contract — no compensation).
- **`email` with `otel`**: every send records one `send email` span (child of the request's server span) carrying the
  template name and recipient count only; the email block does not declare `pairs` (no cross-term module).
- **Missing configuration**: with `EMAIL_FROM`, `EMAIL_NOTIFY_TO` or the provider credential (`SMTP_HOST` /
  `RESEND_API_KEY`) empty, application start fails with an error naming that property (e.g.
  `EMAIL_NOTIFY_TO is required`); the BDD suite sets all of them.
- **Message validation**: a message with no recipient, no subject, or neither a text nor an HTML body is rejected by
  the sender adapter before reaching the client, with the same `EML-01500` mapping when it happens inside item creation.
- **Header injection**: an item name containing CR/LF or non-ASCII characters is RFC 2047-encoded into the Subject
  header (never a raw line break), so it cannot add headers; the Resend SDK carries the subject as a JSON string.
- **Template rendering**: values substituted into the HTML template are HTML-escaped (an item named
  `<b>x</b>` renders escaped in HTML and verbatim in text); the golden tests cover this.
- **Default output** (no `email`): byte-identical to today — the golden fixture `test/integration/testdata/golden/`
  does not change, and no default `.claude/skills/` file changes.

## Requirements *(mandatory)*

### Functional Requirements

**Catalog and CLI**

- **FR-001**: The Go catalog MUST list an available integration block `email` with option `email-provider` (values
  `smtp`, `resend`; default `smtp`) and the skills `email.md` and `mock-email.md`; the per-value skills `pkg-smtp.md`
  and `pkg-resend.md` MUST ship through the option skill overlay.
- **FR-002**: `initializr new go` (CLI and MCP) MUST accept `--with email` and `--email-provider <value>` (MCP: the
  `options` map key `email-provider`), report the resolved `email-provider` in the generation result, reject unknown
  values with a field error naming the allowed values, and reject the option when `email` is not selected (existing
  "not offered" rule).
- **FR-003**: The catalog listing (`initializr catalog`, MCP catalog) MUST show the `email` block, its description and
  its option.

**Generated repository — behaviour**

- **FR-004**: A repo generated with `email` MUST expose a vendor-neutral sender port with one operation
  `Send(ctx, message)`; the message carries recipients (one or more), subject, plain-text body, HTML body, reply-to
  (optional) and tags (optional name/value pairs).
- **FR-005**: The sender MUST reject a message without recipients, without subject, or without any body, before calling
  the client.
- **FR-006**: The integration layer MUST ship a template pattern: each email has a text template and an HTML template
  rendered from the same data; HTML values are escaped; the item example uses one such template ("item created").
- **FR-007**: Creating an item MUST send exactly one item-created email to the configured recipient; update and
  delete MUST NOT send email.
- **FR-007a**: `EMAIL_FROM`, `EMAIL_NOTIFY_TO` and the chosen provider's credential (`SMTP_HOST` for `smtp`,
  `RESEND_API_KEY` for `resend`) are required: application start MUST fail with an error naming the first missing one
  (`<NAME> is required`) before the server listens.
- **FR-007b**: With `otel` selected, every send MUST record one span named `send email` whose only attributes are the
  template name and the recipient count, built by a decorator applied in the email getter.
- **FR-008**: When sending the item-created email fails, item creation MUST respond HTTP 500 with error code
  `EML-01500`, and the item MUST remain stored.
- **FR-009**: Exactly one getter under `internal/infra/dependency/` MUST build the email client for the chosen
  provider, inside a `sync.Once`, with a `Set…` test hook that only assigns, and — when the client holds resources —
  register its closer in the lifecycle registry.
- **FR-010**: With `smtp`, the client MUST be built on the Go standard library only (no third-party module), send
  multipart/alternative (text + HTML) messages, and read host, port, username, password and sender address from
  properties.
- **FR-011**: With `resend`, the client MUST be built on `github.com/resend/resend-go/v3`, read the API key, sender
  address and (optional) base URL from properties, and map recipients, subject, bodies, reply-to and tags onto the
  SDK request.
- **FR-012**: Generated code MUST NOT log message bodies, subjects, codes or full email addresses; logs carry only
  the template name and the recipient count. Because `errs.InternalServerError` copies the cause's text into the HTTP
  error details (`pkg/errs/factories.go`), the provider senders MUST NOT pass a provider error through: they return the
  fixed error `email send failed` (no cause text, which may name an address), and message validation errors name the
  violated rule, never a value.
- **FR-012a**: Every send MUST be bounded in time: the SMTP client uses the context deadline or 10 seconds, whichever
  is sooner, for dial and the whole exchange; the Resend client uses a 10-second HTTP timeout.

**Generated repository — tests**

- **FR-013**: The generated BDD suite MUST run in-process: an in-memory fake replaces the email client through the
  getter's test hook, records every sent message, and can be switched to fail.
- **FR-014**: Generic step definitions MUST assert the number of emails sent, and an email's recipient, subject and
  text/HTML body content; a step MUST make the email client fail; a scenario MUST prove that start fails when
  `EMAIL_NOTIFY_TO` is empty (reusing the generic "starting the application with … set to … should fail with …" step,
  made available whenever `worker` or `email` is selected); with `otel`, a scenario MUST prove the `send email` span.
  The feature file is identical for both providers.
- **FR-015**: The item-created text and HTML templates MUST be locked by golden-file tests (including the HTML-escaping
  case) run by the generated BDD suite (constitution IV: unit tests only for domain and `pkg/`), comparing the bodies
  the fake recorded with golden files under `test/integration/testdata/`; the generated unit suite MUST include
  in-process tests of the chosen provider package (SMTP: against an in-process listener; Resend: against an in-process
  HTTP server via the SDK's base URL).

**Generated repository — guidance**

- **FR-016**: Generated skills MUST include `email.md` (port, template pattern, golden tests, properties, logging rule),
  `mock-email.md` (the fake and its steps), and the provider skill for the chosen option; `replacing-a-client.md` MUST
  gain an "Email client" section only when `email` is selected.
- **FR-017**: The README, CLAUDE.md and `.env.example` of a generated repo MUST describe/declare the email block and
  its properties only when `email` is selected; `docker-compose.yml` is unchanged (no new service: BDD is in-process
  and the SMTP server / Resend API are external).

**initializr repo — tooling and gates**

- **FR-018**: Lockfiles MUST exist for every atom involving `email` (`<base>+email.email-provider-smtp`,
  `<base>+email.email-provider-resend`, and pair atoms of `otel` with each), produced by `make templates-gomod`; the
  renderer MUST merge an integration block's option atom (`email.email-provider-<value>`) instead of folding the option
  into the entrypoint base.
- **FR-019**: initializr's own BDD suite MUST cover: generation with each provider (files present/absent, result
  option), the two option errors, the default output unchanged, the skills present per selection, the vendor-neutrality
  rule (Resend terms allowed only by `email-provider=resend`), and the generated-repo gate for `email` combinations
  (in `@gate` at least `--with email` and `--with email --email-provider resend`; in `@gate_full` email combined with
  gin, `--auth none`, worker+rabbitmq, sqs, a database, redis, http-client and otel).
- **FR-020**: The default output (no `email`) MUST stay byte-identical (golden fixture unchanged).
- **FR-021**: initializr's own `.claude/skills/` copies of the new block skills (`email.md`, `mock-email.md`) and of
  the default option variant (`pkg-smtp.md`) MUST match the template sources (`make sync-skills`, `@skill_drift`);
  `pkg-resend.md` is not synced, like the non-default `server=gin` variant.

### Key Entities

- **Email message**: recipients (≥1), subject, text body, HTML body, optional reply-to, optional tags (name/value).
- **Email template**: a named pair of text and HTML templates rendered from the same data into a message's bodies.
- **Email client**: the provider-specific transport (SMTP connection logic or the Resend SDK's email service) built by
  the single getter and wrapped by a provider sender behind the neutral port; replaceable as a unit.
- **Sent-message record** (test only): what the in-memory fake keeps for each send, for step assertions.
- **`email-provider` option**: the generation-time choice of client package (`smtp` default, `resend`).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of generated-repo gate combinations that include `email` (both providers) pass setup, validate,
  clean-tree, BDD, unit and tidy checks on first generation.
- **SC-002**: Switching provider changes only the provider's files — client package and its unit test, provider sender,
  client getter, test fake, properties, skill and module lines; the feature files and steps of the two variants are
  identical (0 differing lines).
- **SC-003**: Replacing the email client touches files in exactly one folder tree (`internal/infra/dependency/**`) of
  the generated repo (plus `go.mod`/`go.sum` for a new library).
- **SC-004**: 0 generated log statements include a message body, subject, code or full address.
- **SC-005**: The default output stays byte-identical (golden check passes with no fixture change).
- **SC-006**: A developer can go from `initializr new go --with email` to a passing email scenario in the generated
  repo with no network access and no extra services.

## Assumptions

- The neutral port, message and template live in the integration layer of the generated repo (like the messaging
  port), and the item-created notification is triggered from the create-item service through a use-case port; file
  placement is fixed in research R3.
- Properties: `EMAIL_FROM` and `EMAIL_NOTIFY_TO` for both providers; `SMTP_HOST`, `SMTP_PORT` (default `587`),
  `SMTP_USERNAME`, `SMTP_PASSWORD` (optional: relays without authentication leave them empty) for `smtp`;
  `RESEND_API_KEY` and `RESEND_BASE_URL` (optional, default the SDK's) for `resend`. Required ones are listed in
  FR-007a. Credentials are read from the environment and never written into fixtures, logs or commits.
- SMTP uses STARTTLS when the server offers it and plain auth only over TLS (standard library behaviour).
- No retry, queueing, scheduling, attachments, CC/BCC, inbound email, webhooks or HTTP-level instrumentation of the
  email client are in scope; teams add them in the getter or the client package.
- Email goes out after the item is stored; there is no transactional outbox.

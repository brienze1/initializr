# Research: INIT-028 email block

Every decision below is grounded in the repo at `origin/main` f89552a or in the verified upstream module.

## R1 — How the provider choice is expressed

- **Decision**: a non-instance block option `email-provider` (`smtp` default, `resend`) on the `email` integration
  block, exposed as CLI flag `--email-provider` / MCP `options["email-provider"]`.
- **Rationale**: task-owner decision (spec Clarifications). Block options already flow end to end:
  `route/generate.go` inputs (`Option: "db-schema"`), `GenerationRequest.ResolveOptions` (defaults per selected block),
  the "not offered by the selected blocks" field error (`generation_request.go:278`), and option overlays
  `templates/go/options/<option>/<value>/` + `templates/go/claude/skills/options/<option>/<value>/`
  (`renderer/source.go:21-25`). Overlay folders are keyed by option name only, hence `email-provider`, not `provider`.
- **Alternatives**: separate `resend` block in an `email` family (rejected by owner); runtime switch shipping both
  packages (violates constitution V).

## R2 — Lock atoms for an integration block's own option

- **Decision**: add `OptionOwners map[string]string` (option name → owning block id) to `entity.GenerationRequest`,
  filled by `ResolveOptions` for non-instance options. `renderContext.lockBase()` keeps only options owned by an
  entrypoint; `lockSuffixes()` emits `email.email-provider-<value>` for an integration whose options it owns (option
  names sorted, `<block>.<option>-<value>` joined like `instanceAtoms`). `pairings` entries for such a block use the
  same suffixed name.
- **Rationale**: `scripts/lockfiles/main.go` `catalogAtoms` already builds integration atoms through
  `optionAssignments(block)` → keys `email.email-provider-smtp`/`-resend`, while `render_context.go`
  `lockBase()` folds every non-instance option into the base — the two would disagree and the renderer would look for
  `api.auth-jwt.email-provider-smtp.server-fiber`, which is never locked. Today no integration block has a
  non-instance option, so the change has no effect on existing atoms (verified: postgres/mysql `db-schema` is
  `perInstance`, handled by `instanceAtoms`).
- **Alternatives**: put `email-provider` in the base (doubles every base atom ×2 for selections without email — wrong).

## R3 — Where the email code lives in a generated repo (layers)

Mirrors the messaging block exactly (usecase → integration adapter → integration implementation → infra getter):

| Concern | Generated path | Skill |
|---|---|---|
| Use case port | `internal/application/usecase/notify_item_created.go` (`NotifyItemCreated`) | usecases |
| Service call | `internal/application/service/create_item.go` (base template, `[[if has "email"]]`) | services |
| Integration adapters | `internal/integration/adapter/email_sender.go` (`EmailSender`), `item_notifier.go` (`ItemNotifier`) | adapters |
| Message, template, notifier, provider sender, traced sender | `internal/integration/email/` | email (new) |
| Email templates | `internal/integration/email/templates/item_created.txt`, `item_created.html` (embedded) | email |
| Client getter + start check | `internal/infra/dependency/email/client.go`, `validate.go` | dependency-injection, replacing-a-client |
| Sender / notifier getters | `internal/infra/dependency/integration/email_sender.go`, `item_notifier.go` | dependency-injection |
| Provider package | `pkg/smtp/` or `pkg/resend/` | pkg-generic + pkg-smtp / pkg-resend |

- **Decision**: `internal/integration/email/` is a new Integration·Out folder documented by the new block skill
  `email.md` (and the generated CLAUDE.md block table row). `architecture.md` is **not** edited: it is a plain core
  skill shipped in the default output, and the default must stay byte-identical (FR-020); the block skill owns its
  folder the way `publishers.md` owns `publisher/`.
- **Rationale**: an email is neither a webservice DTO nor a broker message; a dedicated folder keeps templates beside
  the code that renders them.

## R4 — The client boundary and the fake (constitution IV: fake only the outermost boundary)

- **Decision**: the getter returns the provider package's **raw transport interface**, like `GetSqs() aws.SqsApi`:
  - `smtp`: `smtp.Api` — `SendMail(ctx context.Context, from string, to []string, message []byte) error`, implemented
    by `smtp.Client(host, port, username, password)` on `net/smtp` (dial with `net.Dialer.DialContext`, deadline from
    the context, `STARTTLS` when offered, `PlainAuth` only when a username is set).
  - `resend`: `resend.Api` — `SendWithContext(ctx, *resendSdk.SendEmailRequest) (*resendSdk.SendEmailResponse, error)`,
    which `resendSdk.Client.Emails` satisfies.
  Each package also exposes a helper (`smtp.Smtp(api, logger) smtp.Helper` / `resend.Resend(api, logger)
  resend.Helper`) with `Send(ctx, smtp.Email|resend.Email) error`; the SMTP helper builds a `multipart/alternative`
  MIME message (text then HTML part, `Reply-To`, one `X-Tag-<Name>` header per tag); the Resend helper maps onto
  `SendEmailRequest` (`To`, `Subject`, `Text`, `Html`, `ReplyTo`, `Tags`).
- The BDD fake (`test/integration/mock/email.go`, one variant per option overlay) implements that raw interface and
  records a provider-neutral `mock.SentEmail{From, To, ReplyTo, Subject, Text, Html, Tags}` — the SMTP variant parses
  the MIME bytes with `net/mail` + `mime/multipart`; the Resend variant copies the request. Steps read only
  `SentEmail`, so step files and the feature file are identical across providers. `Fail(err)` arms a failure.
- **Rationale**: same boundary as sqs (`mock.SqsClient` implements `aws.SqsApi`); the integration sender, notifier
  and templates stay covered by BDD and count toward the `-coverpkg=./internal/...` threshold.
- **Alternatives**: faking `adapter.EmailSender` (rejected: fakes an integration adapter, leaves provider mapping
  untested); a real SMTP server/container (rejected: BDD in-process only).

## R5 — Resend SDK version and construction

- **Decision**: `github.com/resend/resend-go/v3` (latest v3.17.0, 2026-08-24; runtime deps: standard library only).
  Getter: `transport := http.DefaultTransport.(*http.Transport).Clone()`,
  `client := resendSdk.NewCustomClient(&http.Client{Transport: transport, Timeout: 10 * time.Second}, apiKey)`;
  when `RESEND_BASE_URL` is set, `client.BaseURL, err = url.Parse(baseUrl)` (panic on parse error like other getters);
  registers `transport.CloseIdleConnections` as closer `"email client"`; returns `client.Emails`.
- **Rationale**: verified in the module zip (`resend.go`: `NewCustomClient`, `BaseURL *url.URL`; `emails.go`:
  `SendWithContext`, `SendEmailRequest`, `Tag{Name, Value}`).
- **Unit test**: `test/unit/pkg/resend_test.go` drives the helper with an in-test `Api` and asserts every field of
  the `SendEmailRequest`, and that a client error is returned unchanged. No server: the generated `unit-testing.md`
  (Rule 4) forbids network I/O in unit tests.

## R6 — SMTP on the standard library

- **Decision**: `net/smtp` + `mime/multipart` + `net/textproto` + `mime.QEncoding` for the subject; no third-party
  module. `SMTP_PORT` default `587`.
- Timeout: dial and exchange bounded by the context deadline or 10 s, whichever is sooner (FR-012a); subject encoded
  with `mime.QEncoding.Encode("utf-8", subject)`, which encodes any CR/LF so no header can be injected.
- **Rationale**: FR-010; no new lockfile entries for `smtp` atoms beyond the base; `net/smtp` is frozen but supported.
- **Unit test**: `test/unit/pkg/smtp_test.go` drives the helper with an in-test `Api` and parses the composed message
  (envelope, both parts, `Reply-To`, `X-Tag-Type`, encoded subject with no injected `Bcc`), plus a client error
  returned unchanged. No listener: the generated `unit-testing.md` (Rule 4) forbids network I/O in unit tests.

## R7 — Failure mapping and worker behaviour

- **Decision**: the item notifier wraps any send/render/validation error as
  `errs.InternalServerError(err, "EML-01500", "failed to send the item created email")`, mirroring `PUB-01500`
  (`blocks/messaging/internal/integration/publisher/item_event.go.tmpl`). The create service calls the notifier after
  `createItem` and after the event publish, so the item (and its event) stay.
- Worker: `consumer.item.Create` → `classify` treats 5xx as retryable (verified), so no consumer change.

## R8 — Required configuration and start check

- **Decision**: properties gain `Email *email` (`From`, `NotifyTo` — comma-separated list split into `[]string`) and
  provider fields (`Smtp *smtp{Host, Port, Username, Password}` / `Resend *resend{ApiKey, BaseUrl}`).
  `internal/infra/dependency/email/validate.go` `Validate() error` returns `errors.New("<NAME> is required")` for the
  first empty of `EMAIL_FROM`, `EMAIL_NOTIFY_TO`, then `SMTP_HOST` / `RESEND_API_KEY`. `application.Start` calls it
  first (before telemetry and the server), like `worker.Validate()`.
- The step `starting the application with "X" set to "Y" should fail with "Z"` moves from the worker block's
  `given_worker_steps_test.go.tmpl` to a new `templates/go/base/test/integration/steps/given_start_steps_test.go.tmpl`
  rendered only `[[if has "worker" "email"]]` (registered from `step_definitions_test.go.tmpl` under the same
  condition); the default output does not render it.
- The BDD harness sets `EMAIL_FROM=no-reply@example.com`, `EMAIL_NOTIFY_TO=team@example.com` and
  `SMTP_HOST=localhost` / `RESEND_API_KEY=re_test_key` (a fake value, not a credential) in its env map, and injects the
  fake through `emailDependency.SetEmailClient(test.email)`.
- `.env.example` / README list the names with local placeholders only (`EMAIL_FROM=no-reply@example.com`,
  `EMAIL_NOTIFY_TO=team@example.com`, `SMTP_HOST=localhost`, `SMTP_PORT=587`, empty `SMTP_USERNAME`/`SMTP_PASSWORD`,
  empty `RESEND_API_KEY`) — constitution VI.

## R9 — Templates and golden tests

- **Decision**: `email.Template[T]` holds a `text/template` and an `html/template` parsed from
  `//go:embed templates/<name>.txt` / `.html`; `Render(data T) (email.Body, error)`. The item-created data is
  `{Name string}`; subject `Item created: <name>` built by the notifier.
- Golden files: `test/integration/testdata/email/item_created.txt`, `item_created.html`,
  `item_created_escaped.html` (`<b>Bold</b>` → `&lt;b&gt;Bold&lt;/b&gt;`). A generic step compares a recorded body with
  a testdata file after `{{var}}` expansion. Constitution IV keeps these in BDD, not unit tests.
- The template files are not `.tmpl` (initializr copies them verbatim; their `{{ }}` never meets the `[[ ]]`
  renderer).

## R10 — Tracing with otel

- **Decision**: `templates/go/blocks/otel/internal/integration/sender/traced.go.tmpl` (renders only `[[if has
  "email"]]`): `NewTracedSender(sender adapter.EmailSender) adapter.EmailSender`, span `send email`, kind client,
  attributes `email.template` and `email.recipient.count` only; errors recorded like `publisher/traced.go`. The message
  carries its template name (`Message.Template`) for this and for logging.
- `import-allowlist.txt.tmpl` line 12 condition becomes `(has "otel") (has "sqs" "rabbitmq" "email")`.
- `tracing.feature.tmpl` gains `[[if has "email"]]` scenario: creating an item records `send email` in the same trace
  as `POST /v1/items`.
- No `pairs` flag: the decorator uses `go.opentelemetry.io/otel` already in the `otel` atom.

## R11 — Logging rule and error text

- **Decision**: generated email code logs only `{"template": <name>, "recipients": <count>}` (Debug Started/Finished,
  Error on failure, without the provider error). Never the address, subject, body or tags.
- Provider senders return the package-level `email.ErrSendFailed = errors.New("email send failed")` for any client
  error, because `errs.InternalServerError(err, …)` copies `err.Error()` into the response's `errorDetails` and a
  provider message (SMTP `550 <addr>…`, Resend validation text) can contain an address. `Message.Validate` errors
  name the rule only (`email has no recipient`). `email.md` states the rule ("never log message bodies,
  codes or full addresses"); `pkg-smtp.md` / `pkg-resend.md` repeat it for the helpers.

## R12 — Skills, docs and sync

- New skills: `templates/go/claude/skills/blocks/email/email.md`, `.../blocks/email/mock-email.md`,
  `.../options/email-provider/smtp/pkg-smtp.md`, `.../options/email-provider/resend/pkg-resend.md`.
- `scripts/sync-skills.sh` adds the default variant glob `options/email-provider/smtp/*.md` (the documented rule: core,
  blocks and the default option variants); `test/integration/features/workspace/skill_drift.feature` `@skill_drift_go`
  gains the example row `options/email-provider/smtp` (`email.md` and `mock-email.md` are already covered by the
  `blocks` row). `pkg-resend.md` is not synced, exactly like `options/server/gin/rest-router.md`.
- Generated `CLAUDE.md.tmpl`: pkg list, Integration·Out row (`email/**` → `email.md`), Packages row (`pkg-smtp.md` /
  `pkg-resend.md`), Tests row (`mock-email.md`), the faked-boundaries sentence ("the email client via an in-memory
  client"). `README.md.tmpl`: blocks table row and property rows. `replacing-a-client.md.tmpl`: "Email client"
  section under `[[if has "email"]]`.
- `test/integration/testdata/vendor_terms.json`: `Resend`, `resend` allowed by `email-provider=resend`.

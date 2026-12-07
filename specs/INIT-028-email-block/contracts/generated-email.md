# Contract: what a repository generated with `email` contains and does

## Files (selection-gated; `+` both providers, `S` smtp only, `R` resend only)

| | Path |
|---|---|
| + | `internal/application/usecase/notify_item_created.go` |
| + | `internal/integration/adapter/email_sender.go`, `internal/integration/adapter/item_notifier.go` |
| + | `internal/integration/email/{message.go,template.go}`, `internal/integration/sender/item_notifier.go` + `templates/item_created.{txt,html}` |
| S | `internal/integration/sender/smtp_sender.go`, `pkg/smtp/smtp.go`, `test/unit/pkg/smtp_test.go`, `test/integration/features/items/email_client.feature` (`SMTP_HOST is required`), `.claude/skills/pkg-smtp.md` |
| R | `internal/integration/sender/resend_sender.go`, `pkg/resend/resend.go`, `test/unit/pkg/resend_test.go`, `test/integration/features/items/email_client.feature` (`RESEND_API_KEY is required`), `.claude/skills/pkg-resend.md` |
| + | `internal/infra/dependency/email/{client.go,validate.go}` (client.go differs per provider) |
| + | `internal/infra/dependency/integration/{email_sender.go,item_notifier.go}` |
| + | `test/integration/mock/email.go` (per provider, same exported API) |
| + | `test/integration/steps/{given_email_steps_test.go,then_email_steps_test.go,given_start_steps_test.go}` |
| + | `test/integration/features/items/items_email.feature` (identical for both providers) |
| + | `test/integration/testdata/email/{item_created.txt,item_created.html,item_created_escaped.html}` |
| + | `.claude/skills/{email.md,mock-email.md}`; `replacing-a-client.md` "Email client" section |
| otel | `internal/integration/sender/traced.go`; `tracing.feature` `send email` scenario |

Without `email` none of these exist, and every shared template renders byte-identically to today.

## Runtime behaviour

- `POST /v1/items` → item stored → (events published) → one email: To = `EMAIL_NOTIFY_TO` list, From = `EMAIL_FROM`,
  Subject `Item created: <name>`, text and HTML from the `item_created` templates, tag `type=item-created`.
- `PUT`/`DELETE` → no email.
- Send failure → `500 {"error": {"code": "EML-01500", …}}`; item stays.
- Missing `EMAIL_FROM` / `EMAIL_NOTIFY_TO` / `SMTP_HOST` (smtp) / `RESEND_API_KEY` (resend) → `application.Start`
  returns `<NAME> is required` before listening.
- With otel: span `send email` (client kind) per send; attributes `email.template`, `email.recipient.count`.
- Logs: `{"template": "item_created", "recipients": N}` only.

## Generated BDD steps (generic, in `then_email_steps_test.go` / `given_email_steps_test.go`)

| Step | Kind |
|---|---|
| `the email client is unavailable` | Given |
| `{n} emails should have been sent` | Then |
| `the {i} email sent should be addressed to "{address}"` | Then |
| `the {i} email sent should have the field "{subject|text|html|from|replyTo}" containing "{text}"` | Then |
| `the {i} email sent should have the field "{text|html}" equal to the file "{testdata path}"` | Then |
| `starting the application with "{NAME}" set to "{value}" should fail with "{text}"` | Then (moved, shared with worker) |

## Generated feature `items_email.feature` scenarios (tags)

`@email_created` (1 email, recipient, subject/text/html contain name), `@email_golden` (text + HTML equal golden;
`<b>Bold</b>` equals escaped golden), `@email_updated_deleted` (still 1), `@email_failure` (500 `EML-01500`, item
listed), `@email_required_config` (`EMAIL_NOTIFY_TO` empty → start fails with `EMAIL_NOTIFY_TO is required`).

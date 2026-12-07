# Data Model: INIT-028 email block

## initializr (this repo)

### Catalog block `email` (`templates/go/catalog.json`)

```json
{
  "id": "email",
  "kind": "integration",
  "status": "available",
  "description": "Transactional email behind a vendor-neutral sender port; SMTP (default) or Resend client; item-created notification (in-memory client in BDD)",
  "options": [
    {
      "name": "email-provider",
      "description": "Email client package: smtp (any provider offering SMTP, standard library) or resend (Resend SDK)",
      "default": "smtp",
      "values": ["smtp", "resend"]
    }
  ],
  "skills": ["email.md", "mock-email.md"]
}
```

Placed after `otel` and before the first `planned` block. No `family`, no `requires`, no `instances`, no `pairs`.

### `entity.GenerationRequest` (domain)

| Field | Change | Rule |
|---|---|---|
| `OptionOwners map[string]string` | new | filled by `ResolveOptions` for every non-`perInstance` option of a selected block: option name → block id |

### `renderContext` (integration/renderer)

| Member | Change |
|---|---|
| `optionOwners map[string]string` | new, cloned from the request |
| `lockBase()` | appends only options whose owner is an entrypoint (or has no owner recorded) |
| `lockSuffixes()` / pairings | an integration that owns options becomes `<id>.<option>-<value>` (options sorted) |
| `optionNames()` | unchanged — overlays still apply for every option, including `email-provider` |

### Route input (`internal/integration/entrypoint/route/generate.go`)

`{Name: "emailProvider", Flag: "email-provider", Option: "email-provider", Kind: inputkind.Text, Help: "email client
of the email block: smtp or resend (default smtp)"}` — inserted keeping the existing alphabetical order of option
inputs (`auth`, `dbSchema`, `emailProvider`, `server`).

## Generated repository

### `email.Message` (`internal/integration/email/message.go`)

| Field | Type | Rule |
|---|---|---|
| `Template` | `string` | template name, used for logs and spans only |
| `To` | `[]string` | ≥ 1, each non-empty |
| `Subject` | `string` | non-empty |
| `Text` | `string` | `Text` or `Html` non-empty |
| `Html` | `string` | |
| `ReplyTo` | `string` | optional |
| `Tags` | `[]email.Tag{Name, Value string}` | optional |

`Validate() error` returns the first violated rule (plain error naming the rule, never a value; the notifier maps it
to `EML-01500`). `ErrSendFailed = errors.New("email send failed")` is what provider senders return for any client
error (research R11). `LogMetadata()` returns `{"template", "recipients"}` (name and count only), the one log
payload notifiers and senders use.

### `email.Template[T]` / `email.Body`

`Body{Text, Html string}`; `NewTemplate[T](name string) Template[T]` parses the embedded `templates/<name>.txt`
(`text/template`) and `templates/<name>.html` (`html/template`), panicking on a parse error at construction (built in a
getter); `Render(data T) (Body, error)`.

### `itemCreatedData` — `{Name string}`; subject `"Item created: " + item.Name`.

### Ports

| Port | Location | Method |
|---|---|---|
| `usecase.NotifyItemCreated` | application/usecase | `Notify(ctx, item entity.Item) error` |
| `adapter.ItemNotifier` | integration/adapter | embeds `usecase.NotifyItemCreated` |
| `adapter.EmailSender` | integration/adapter | `Send(ctx, msg email.Message) error` |

### Implementations (`internal/integration/sender/`)

They live beside, not inside, `email/`: `adapter.EmailSender` imports `email.Message`, so code that implements the
port cannot sit in package `email` (same split as `message/` and `publisher/`).

| Type | Constructor | Behaviour |
|---|---|---|
| `itemNotifier` | `NewItemNotifier(sender adapter.EmailSender, to []string) adapter.ItemNotifier` | renders `item_created`, builds the message, sends; any error → `EML-01500` |
| `smtpSender` (smtp overlay) | `NewSmtpSender(helper smtp.Helper, from string) adapter.EmailSender` | validates, logs `{template, recipients}`, maps to `smtp.Email` |
| `resendSender` (resend overlay) | `NewResendSender(helper resend.Helper, from string) adapter.EmailSender` | same, maps to `resend.Email` |
| `tracedSender` (otel overlay) | `NewTracedSender(sender adapter.EmailSender) adapter.EmailSender` | span `send email` |

### Provider packages

| | `pkg/smtp` | `pkg/resend` |
|---|---|---|
| Raw boundary | `Api.SendMail(ctx, from string, to []string, message []byte) error` | `Api.SendWithContext(ctx, *resendSdk.SendEmailRequest) (*resendSdk.SendEmailResponse, error)` |
| Constructor of the real client | `Client(host, port, username, password string) Api` | (getter uses the SDK; `client.Emails` is the `Api`) |
| Helper | `Smtp(api Api, logger loggerAdapter) Helper` | `Resend(api Api, logger loggerAdapter) Helper` |
| Message | `Email{From, To, ReplyTo, Subject, Text, Html, Tags []Tag{Name, Value}}` | same shape |

### Properties (`internal/infra/properties/properties.go`)

| Env | Field | Default | Required |
|---|---|---|---|
| `EMAIL_FROM` | `Email.From` | `""` | yes |
| `EMAIL_NOTIFY_TO` | `Email.NotifyTo []string` (comma-separated, trimmed) | `""` | yes |
| `SMTP_HOST` | `Smtp.Host` | `""` | yes (smtp) |
| `SMTP_PORT` | `Smtp.Port` | `587` | no |
| `SMTP_USERNAME` / `SMTP_PASSWORD` | `Smtp.Username` / `Smtp.Password` | `""` | no |
| `RESEND_API_KEY` | `Resend.ApiKey` | `""` | yes (resend) |
| `RESEND_BASE_URL` | `Resend.BaseUrl` | `""` (SDK default) | no |

### Test-only

`mock.EmailClient` (implements the option's `Api`): `Sent() []mock.SentEmail`, `Fail(err error)`, `Reset()`;
`mock.SentEmail{From, To []string, ReplyTo, Subject, Text, Html string, Tags map[string]string}`.

### Error codes

| Code | Status | When |
|---|---|---|
| `EML-01500` | 500 | the item-created email could not be rendered, validated or sent |

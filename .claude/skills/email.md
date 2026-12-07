---
name: Email (transactional email)
description: This skill should be used when the user asks to "send an email", "add an email template", "notify by email", "change the email provider", or mentions anything about internal/integration/email/, internal/integration/sender/, the EmailSender port, EMAIL_* properties or EML- error codes.
version: 1.0.0
---

# Email — Transactional Email Behind a Neutral Port

The service sends email through one vendor-neutral port, `adapter.EmailSender`. Messages are rendered from a text and
an HTML template, sent by a provider sender, and the client underneath is built in **one** getter. Changing provider
means editing that getter (see `replacing-a-client.md`), never the code that sends.

## The Logging Rule (MANDATORY)

**Rule: never log message bodies, codes or full addresses** — no subject, no text or HTML body, no one-time code, token or
link, no recipient or sender address, no tag value that carries user data. Log the template name and the recipient
count only (`msg.LogMetadata()`).

The same applies to error text: `errs.InternalServerError(err, …)` copies `err.Error()` into the HTTP response, and a
provider's error message can name an address. Provider senders therefore return `email.ErrSendFailed` and log that,
never the provider's error. Validation errors name the broken rule (`email has no recipient`), never a value.

## Where Things Live

| Concern | Location |
|---|---|
| Use case port (application) | `internal/application/usecase/notify_item_created.go` — `NotifyItemCreated` |
| Integration adapters | `internal/integration/adapter/email_sender.go` (`EmailSender`), `item_notifier.go` (`ItemNotifier`) |
| Message, tags, validation, `ErrSendFailed` | `internal/integration/email/message.go` |
| Template pattern | `internal/integration/email/template.go` + `internal/integration/email/templates/<name>.{txt,html}` |
| Notifiers and provider senders | `internal/integration/sender/` (`item_notifier.go`, `<provider>_sender.go`) |
| Client getter, start check | `internal/infra/dependency/email/client.go`, `validate.go` |
| Sender and notifier getters | `internal/infra/dependency/integration/email_sender.go`, `item_notifier.go` |
| Client package | `pkg/<provider>/` (see `pkg-<provider>.md`) |

`internal/integration/email/` holds the data and the templates (like `message/` for messaging); the code that sends
lives in `internal/integration/sender/` (like `publisher/`), because the adapter package imports `email.Message`.

## The Message

`email.Message` carries `Template` (name, for logs and spans), `To` (one or more), `Subject`, `Text`, `Html`,
optional `ReplyTo` and `Tags` (name/value). The sender address is configuration (`EMAIL_FROM`), set by the provider
sender. `Validate()` rejects a message without recipients, with an empty recipient, without subject, or without any
body — provider senders call it before touching the client.

## Adding an Email

1. Add `templates/<name>.txt` and `templates/<name>.html` under `internal/integration/email/`. The HTML template is
   `html/template`: every value is escaped. The text template is `text/template`.
2. In a sender-package notifier, build `email.NewTemplate[<data>]("<name>")` once in the constructor, `Render` the
   data, fill the message and call the `EmailSender`. Wrap every failure in an `errs.InternalServerError` with a
   service-specific `EML-` code.
3. Expose the notifier through a use case interface in `internal/application/usecase/` and an aggregating adapter in
   `internal/integration/adapter/`; call it from the service, never from a use case or controller.
4. Lock the bodies with golden files under `test/integration/testdata/email/` and the step
   `the <n> email sent should have the field "text|html" equal to the file "<path>"` — including a value that needs
   HTML escaping.

## The Item Example

Creating an item sends one `item_created` email (subject `Item created: <name>`, tag `type=item-created`) to every
address in `EMAIL_NOTIFY_TO`. Updates and deletes send nothing. A failed send returns `500` with `EML-01500`; the item
(and any event already published) stays — there is no compensation or outbox.

## Properties

`EMAIL_FROM`, `EMAIL_NOTIFY_TO` (comma-separated) and the client's credential are **required**:
`internal/infra/dependency/email/validate.go` runs first in `application.Start` and fails with `<NAME> is required`.
The client's own properties are listed in `pkg-<provider>.md` and the README.

## Tracing

With the telemetry block, `GetEmailSender` wraps the provider sender in `sender.NewTracedSender`: one `send email`
span per send, with only `email.template` and `email.recipient.count` as attributes.

## Testing

BDD replaces the client through `SetEmailClient` with the in-memory client of `mock-email.md`; the feature
`test/integration/features/items/items_email.feature` covers the sent email, the golden bodies, update/delete sending
nothing, the failure (`EML-01500`) and the required properties. The client package has unit tests in
`test/unit/pkg/`.

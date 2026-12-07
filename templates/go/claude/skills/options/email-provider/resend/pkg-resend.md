---
name: Package - resend (Resend email client)
description: This skill should be used when the user asks to "send email with Resend", "change the Resend settings", or mentions anything about the pkg/resend/ package or RESEND_* properties.
version: 1.0.0
---

# Package: resend — Resend Email Client

`pkg/resend` sends email through the Resend API with the official SDK, `github.com/resend/resend-go/v3`.

**Location:** `pkg/resend/resend.go` (copy-ready: no imports from `internal/` or other `pkg/` folders)

## API

```go
type Api interface {
    SendWithContext(ctx context.Context, params *resendSdk.SendEmailRequest) (*resendSdk.SendEmailResponse, error)
}

type Email struct {
    From, ReplyTo, Subject, Text, Html string
    To   []string
    Tags []Tag                                            // Tag{Name, Value}
}

type Helper interface {
    Send(ctx context.Context, email Email) error
}

func Resend(api Api, logger loggerAdapter) Helper         // maps the email onto the SDK request and calls the Api
```

The SDK client's `Emails` service satisfies `Api`. `GetEmailClient` (`internal/infra/dependency/email/client.go`)
builds it with `resendSdk.NewCustomClient` on a cloned transport with a 10-second timeout, applies `RESEND_BASE_URL`
when set, and registers the transport's idle-connection cleanup as the `email client` closer.

## Behaviour

- Maps `From`, `To`, `Subject`, `Text`, `Html`, `ReplyTo` and `Tags` one to one onto `SendEmailRequest`.
- Tag names and values may contain only ASCII letters, digits, `_` and `-` (a Resend rule) — use `item-created`, not
  `item.created`.
- **Logging**: `Started`/`Finished` with the recipient count only; errors are returned, never logged (see the logging
  rule in `email.md`).

## Properties

| Variable | Default | Notes |
|---|---|---|
| `RESEND_API_KEY` | — | required; never commit it |
| `RESEND_BASE_URL` | the SDK default | override for a proxy or a regional endpoint |

## Testing

`test/unit/pkg/resend_test.go` drives the helper with an in-test `Api`: every field mapped onto the request, and the
client error returned unchanged. The SDK client itself is replaced in BDD (`mock-email.md`).

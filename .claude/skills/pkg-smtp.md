---
name: Package - smtp (SMTP email client)
description: This skill should be used when the user asks to "send email over SMTP", "change the SMTP settings", "compose a MIME message", or mentions anything about the pkg/smtp/ package or SMTP_* properties.
version: 1.0.0
---

# Package: smtp — SMTP Email Client

`pkg/smtp` sends email over SMTP with the Go standard library only (`net/smtp`, `mime/multipart`,
`mime/quotedprintable`). It works with any mail provider that offers SMTP credentials.

**Location:** `pkg/smtp/smtp.go` (copy-ready: no imports from `internal/` or other `pkg/` folders)

## API

```go
type Api interface {
    SendMail(ctx context.Context, from string, to []string, message []byte) error
}

func Client(host, port, username, password string) Api   // the real client, built only in GetEmailClient

type Email struct {
    From, ReplyTo, Subject, Text, Html string
    To   []string
    Tags []Tag                                            // Tag{Name, Value}
}

type Helper interface {
    Send(ctx context.Context, email Email) error
}

func Smtp(api Api, logger loggerAdapter) Helper           // composes the MIME message and calls the Api
```

## Behaviour

- **Message**: `multipart/alternative` with a `text/plain` then a `text/html` part (UTF-8, quoted-printable),
  headers `From`, `To`, `Reply-To` (when set), `Subject` (RFC 2047 encoded, so line breaks in user data can never add
  a header), one `X-Tag-<Name>` header per tag, `MIME-Version`.
- **Client**: dials `host:port`, upgrades with STARTTLS when the server offers it (TLS 1.2+), authenticates with PLAIN
  only when a username is set (the standard library refuses PLAIN without TLS except on localhost), then
  MAIL/RCPT/DATA/QUIT. Dial and the whole exchange are bounded by the context deadline or 10 seconds, whichever is
  sooner. One connection per send, so there is no closer to register.
- **Logging**: the helper logs `Started`/`Finished` with the recipient count only; it returns errors without logging
  them (their text can name an address — see the logging rule in `email.md`).

## Properties

| Variable | Default | Notes |
|---|---|---|
| `SMTP_HOST` | — | required |
| `SMTP_PORT` | `587` | |
| `SMTP_USERNAME` / `SMTP_PASSWORD` | empty | leave empty for a relay without authentication; never commit them |

## Testing

`test/unit/pkg/smtp_test.go` drives the helper with an in-test `Api` and parses the composed message: envelope,
decoded subject, headers, both parts, the encoded line-break subject, and the client error returned unchanged. The
network client itself is replaced in BDD (`mock-email.md`).

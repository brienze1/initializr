---
name: Mock - Email client
description: Use when creating or referencing the in-memory email client for BDD tests, or the email steps.
version: 1.0.0
---

# Mock: Email Client

In-memory replacement of the email client (`pkg/<provider>.Api`), injected once with
`emailDependency.SetEmailClient(test.email)`. It records every send as a provider-neutral `mock.SentEmail`, so the
steps and the feature files never depend on the provider.

**Location:** `test/integration/mock/email.go`

```go
type SentEmail struct {
    Tags    map[string]string
    From    string
    ReplyTo string
    Subject string
    Text    string
    Html    string
    To      []string
}

func NewEmailClient() *EmailClient
func (e *EmailClient) Sent() []SentEmail   // a copy, in send order
func (e *EmailClient) Fail(err error)      // every next send returns err
func (e *EmailClient) Reset()              // clears sends and the failure; called in before()
```

The client implements the provider package's `Api`: for an SMTP client it parses the composed MIME message (decoded
subject, text and HTML parts, `X-Tag-<Name>` headers as tags); for an HTTP API client it copies the request. Either
way the fields are the decoded values the recipient sees.

## Steps

| Step | File |
|---|---|
| `the email client is unavailable` | `given_email_steps_test.go` |
| `<n> email(s) should have been sent` | `then_email_steps_test.go` |
| `the <i> email sent should be addressed to "<address>"` | `then_email_steps_test.go` |
| `the <i> email sent should have the field "<from|replyTo|subject|text|html|tags.<name>>" containing "<text>"` | `then_email_steps_test.go` |
| `the <i> email sent should have the field "<field>" equal to the file "<path under test/integration/testdata>"` | `then_email_steps_test.go` |
| `starting the application with "<NAME>" set to "<value>" should fail with "<text>"` | `given_start_steps_test.go` |

The file comparison ignores CRLF vs LF and trailing newlines, and expands `{{variables}}` saved by earlier steps.

## Rules

- Inject once, `Reset()` per scenario (`mock-generic.md` Rules 4–6); never re-inject.
- Assert outcomes on the recorded emails, never on the sender or notifier.
- The same feature file must pass whatever client package the repository uses.

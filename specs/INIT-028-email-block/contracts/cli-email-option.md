# Contract: `--with email` and `--email-provider` (CLI + MCP)

## Input

| Surface | Form |
|---|---|
| CLI | `initializr new go --name <n> --module <m> --with email[,…] [--email-provider smtp|resend]` |
| MCP `generate` | `{"with": ["email"], "options": {"email-provider": "resend"}}` |
| `generate --help` | new row `email-provider  string  email client of the email block: smtp or resend (default smtp)` between `db-schema` and `server` (`generate_help.feature` table gains it) |

## Result (JSON, `-o json`)

`result.options.email-provider` = resolved value (`smtp` when omitted) — present only when `email` is selected.

## Errors (existing error classes, nothing written)

| Case | Field | Message contains | Exit code |
|---|---|---|---|
| `--with email --email-provider sendgrid` | `email-provider` | `use one of smtp, resend` | validation (existing) |
| `--email-provider resend` without `email` | `email-provider` | `not offered` | validation (existing) |

## Catalog

`initializr catalog go -o json` / MCP catalog: block `email`, kind `integration`, status `available`, option
`email-provider` with default `smtp` and values `[smtp, resend]`, skills `[email.md, mock-email.md]`.

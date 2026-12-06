# Quickstart: validating INIT-028

Prerequisites: Go toolchain per `go.mod`, a built initializr (`make build`), no network needed for generation.

1. Catalog: `./initializr catalog go -o json | jq '.result.languages[0].blocks[] | select(.id=="email")'` → block with
   option `email-provider` (default `smtp`, values `smtp`, `resend`). See `contracts/cli-email-option.md`.
2. Default stays identical: `make bdd TAG=@golden_output` passes with no fixture change.
3. SMTP repo:
   ```bash
   ./initializr new go --name orders --module github.com/acme/orders --with email --dir /tmp/q-smtp -o json
   cd /tmp/q-smtp && make setup && make validate && git status --porcelain && make bdd && make unit && go mod tidy
   ```
   Expect: all green, empty porcelain, `go.mod` unchanged by tidy; `pkg/smtp` exists, `pkg/resend` does not.
4. Resend repo: same with `--email-provider resend` → same results; `go.mod` requires `github.com/resend/resend-go/v3`;
   `diff /tmp/q-smtp/test/integration/features/items/items_email.feature /tmp/q-resend/…` is empty.
5. Errors: `--email-provider resend` without `--with email` and `--with email --email-provider sendgrid` fail with a
   field error on `email-provider`, nothing written.
6. initializr suite: `make bdd TAG=@email`, `make bdd` (`@gate` includes both email rows), `make gate-full`.
7. Vendor neutrality: `make bdd TAG=@vendor_neutrality` (Resend only allowed by `email-provider=resend`).

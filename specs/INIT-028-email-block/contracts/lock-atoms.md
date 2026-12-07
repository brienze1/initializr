# Contract: lock atoms for an integration block's own option

- Integration option atoms: `<base>+email.email-provider-smtp`, `<base>+email.email-provider-resend` for every
  entrypoint base (`api.auth-<a>.server-<s>`) — produced by `scripts/lockfiles/main.go` as today
  (`optionAssignments`).
- Pair atoms with otel: `<base>+email.email-provider-<v>+otel` (sorted suffixes), via otel's `pairs: true`.
- Renderer (`lockAtoms()`): for `--with email --email-provider resend --server gin`, base is
  `api.auth-jwt.server-gin` (no `email-provider` in it) and the integration suffix is `email.email-provider-resend`.
- Existing atoms (no integration with a non-instance option) are computed exactly as before; `modules/` keeps every
  existing directory unchanged except where `make templates-gomod` re-resolves shared versions.
- Combination check (`combinations()`): a subset never holds two atoms of the same non-instance block (no
  `email.email-provider-resend+email.email-provider-smtp`) — such a selection cannot be generated, so it is neither
  tidied nor recorded in `modules/corrections.json`.

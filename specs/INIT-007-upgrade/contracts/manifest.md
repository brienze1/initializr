# Contract: `.initializr.json` (manifest schemaVersion "1")

Written by `initializr new` and rewritten by `initializr upgrade` at the repository root. Commit it.

```json
{
  "schemaVersion": "1",
  "initializrVersion": "0.4.0",
  "name": "orders",
  "module": "github.com/acme/orders",
  "language": "go",
  "entrypoint": "api",
  "integrations": ["postgres", "redis"],
  "options": {
    "auth": "jwt",
    "server": "fiber"
  },
  "managed": {
    ".claude/commands/create-tests.md": "1fdc2696…",
    ".specify/scripts/bash/common.sh": "…",
    "CLAUDE.md": "…"
  }
}
```

- Encoding: UTF-8 JSON, 2-space indent, top-level keys in a fixed order (the order of the encoder's model, which may
  differ from the example above), keys of `options` and `managed` sorted, trailing newline. Byte-stable for the same
  input. Readers must not depend on key order.
- `integrations` is `[]` when empty, never `null`. Ids are recorded verbatim (`mysql:orders`-style instance ids
  round-trip unchanged).
- `managed` keys are repository-relative slash paths. Values are lowercase sha256 hex of the managed content (the
  whole file; for `CLAUDE.md` the managed block only, markers included).
- Readers accept only `schemaVersion` `"1"`. Unknown extra fields are ignored. Adding fields does not change the
  version.

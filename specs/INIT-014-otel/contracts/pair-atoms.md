# Contract: pair atoms (catalog → renderer → lockfile script)

## catalog.json

```json
{ "id": "otel", "kind": "integration", "status": "available", "pairs": true,
  "description": "OpenTelemetry tracing exported over OTLP HTTP, with the global provider used by every instrumented client (in-memory span recorder in BDD)",
  "options": [], "skills": ["telemetry.md"] }
```

Placed after `worker` so existing catalog indices (0–7) do not move.

## Renderer (`renderContext.lockAtoms`)

```
atoms = [base] + [base+"+"+s for s in suffixes]
for p in pairings:                      # selected blocks with pairs=true
    for s in suffixes where s != p:
        atoms += base + "+" + join(sorted([p, s]), "+")
```

Missing atom directories keep today's behaviour (no lock applied); after `make templates-gomod` every pair atom exists.

## Script (`scripts/lockfiles`)

- `block.Pairs` read from the catalog.
- For every base: pair atoms `withIntegrations(base, [pairing, x])` for every other add-on `x` (integration atoms incl.
  per-option variants, and add-on entrypoints such as `worker`).
- Pair atoms are generated, tidied, raised into the shared version universe and written to
  `templates/go/modules/<key>/{go.mod.lock,go.sum}` exactly like single atoms.
- `combinations()` is unchanged: it enumerates every subset of single add-ons (now including `otel`) and records any
  remaining union error in `corrections.json`.

## Guarantee

After `make templates-gomod`, `corrections.json` contains no entry introducing `github.com/uptrace/opentelemetry-go-extra/otelgorm`,
`github.com/redis/go-redis/extra/redisotel/v9` or `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp`
(SC-005), and the gate's `go mod tidy` no-op holds for every otel row.

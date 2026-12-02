# Contract: text catalog

```
Go (go)
ID              KIND         STATUS     REQUIRES  DESCRIPTION
api             entrypoint   available  -         REST API with …
…
worker          entrypoint   available  api       Message consumers and scheduled jobs …
```

- Column order: ID, KIND, STATUS, REQUIRES, DESCRIPTION (tab-aligned as today, no colours).
- REQUIRES: block ids joined by `,`; `-` when empty.
- The options table below it is unchanged. `catalog -o json` is unchanged.

# Contract: origin-secret check (generated service)

| `ORIGIN_SECRET` | Request header `ORIGIN_SECRET_HEADER` (default `X-Origin-Secret`) | Result |
|---|---|---|
| empty (default) | any / absent | request proceeds unchanged |
| set | absent | `403`, error contract `{"code":"AUT-06403","message":"invalid origin",…}` |
| set | different value | `403`, `AUT-06403` |
| set | equal (constant-time compare) | request proceeds |

- Runs before CORS and before every route group, including `/health` (installed with `app.Use` in the router).
- Same behaviour for `fiber` and `gin`.
- Generated files: `internal/integration/entrypoint/middleware/origin_secret.go`
  (`NewOriginSecretMiddleware(settings func() (header, secret string)) adapter.Middleware` — the settings are read on
  every request, because the generated BDD suite starts the app once and changes the environment per scenario),
  `internal/infra/dependency/entrypoint/origin_secret.go` (`GetOriginSecret() adapter.Middleware` returning the
  middleware with a settings function that reads `properties.Properties().OriginSecret`, plus `SetOriginSecret`),
  properties `OriginSecret{Header, Value}`.
- Generated suite: `resetEnv` (`test/integration/steps/step_definitions_test.go.tmpl`) sets `ORIGIN_SECRET` to `""` and
  `ORIGIN_SECRET_HEADER` to `X-Origin-Secret` before every scenario (only with the option), so every other scenario
  runs with the check disabled.
- Generated BDD: `test/integration/features/origin/origin_secret.feature` — rows above, using the generated steps
  `the "ORIGIN_SECRET" env var is set to "…"` and `the header contains the key "X-Origin-Secret" with "…"`.
- Template: parameters `OriginSecretHeader` (default `X-Origin-Secret`) and `OriginSecret` (`NoEcho`, default `""`)
  → env `ORIGIN_SECRET_HEADER`, `ORIGIN_SECRET`.

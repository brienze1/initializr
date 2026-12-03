# Data model — INIT-017

No persisted data changes. The feature introduces in-memory construction values only.

| Entity | Where | Fields | Rules |
|---|---|---|---|
| `router.NativeHttp` | `internal/infra/server/router/native_http.go` (per server) | `Engine`, `Global`, `Authenticated`, `Internal`, `Route` (see [contract](contracts/native-http.md)) | framework types only in `internal/infra/server/**` and `internal/infra/dependency/server/**`; nil `Engine`/`Route` = absent |
| `dto.RouteRequirement` (existing) | `internal/integration/entrypoint/dto/route_requirement.go` | `Scope string`, `Tags []string` | unchanged; plain values a native handler can read |
| locals key | `internal/integration/entrypoint/middleware/context_from_locals.go` | unexported `localsKey string` type | used as the `context.Context` key so string keys never collide with other packages |
| `adapter.MiddlewareContext.Written()` | `internal/integration/adapter/middleware_context.go` | `bool` | true once the response is written; the error-handler middleware never writes when it is true |

Lifecycle: `GetNativeHttp()` builds the value once (`sync.Once`); `SetNativeHttp` replaces it before `GetApp()` runs
(BDD). The router reads it once when it builds the engine.

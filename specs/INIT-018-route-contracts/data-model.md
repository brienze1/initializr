# Data Model: Entrypoint contracts (INIT-018)

No persisted data. The "entities" are in-memory declarations in the integration entrypoint layer.

## Generated API (`templates/go/blocks/api/internal/integration/entrypoint/`)

| Type | File | Fields / values | Rules |
|---|---|---|---|
| `enums.RouteGroup` | `enums/route_group.go.tmpl` | `string` | 2-file enum pattern |
| `routegroup.*` | `enums/routegroup/value.go.tmpl` | `Public="public"`, `Authenticated="authenticated"`, `Internal="internal"` | mounts `""`, `/v1`, `/internal/v1` |
| `route.Handler` | `route/route.go.tmpl` | `func(adapter.MiddlewareContext) error` + `Handle` method | implements `adapter.Middleware` |
| `route.Route` | `route/route.go.tmpl` | `Method`, `Group`, `Path`, `Requirement *dto.RouteRequirement`, `Validations []adapter.Middleware`, `Handle adapter.Middleware` | `Path` full within group; nil `Requirement` = unsecured |
| `route.Item(...)` | `route/item.go.tmpl` | 6 routes (5 authenticated, 1 internal) | values in [contracts/http-routes.md](contracts/http-routes.md) |
| `route.Health(...)` | `route/health.go.tmpl` | 1 public route | 3 template variants (db / worker / plain) |

Relationships: `Route.Requirement` → existing `dto.RouteRequirement`; `Validations` built from existing
`adapter.PayloadValidator` / `adapter.PathValidator`; `Handle` calls existing `adapter.ItemController` /
`adapter.HealthController`. Unchanged types: controllers, `MiddlewareContext`, validators, DTOs.

## initializr (`internal/integration/entrypoint/`)

| Type | File | Fields / values |
|---|---|---|
| `enums.InputKind` | `enums/input_kind.go` | `string` |
| `inputkind.*` | `enums/inputkind/value.go` | `Text="text"`, `Flag="flag"`, `List="list"`, `Map="map"` |
| `route.CommandHandler` | `route/command.go` | `func(context.Context, json.RawMessage) (any, error)` |
| `route.Input` | `route/command.go` | `Name`, `Flag`, `Positional`, `Option`, `Kind`, `Help`, `AgentNote` |
| `route.Command` | `route/command.go` | `Name`, `Description`, `AgentNote`, `ReadOnly`, `Inputs`, `Handle` (the payload error code is a constant the handler passes to the decoder) |
| `route.Catalog(...)` / `route.Generate(...)` | `route/catalog.go`, `route/generate.go` | values in [contracts/cli-contract.md](contracts/cli-contract.md) |
| argument decoding | `route/arguments.go` | strict decode + option-input merge + conflict rule |

Validation rules: unknown argument → `INIT-05400`; option input conflicting with `options[<option>]` → `INIT-05400`
naming the input; request field validation stays in the controller (`INIT-02400`).

Removed: `dto.NewGenerateRequest`, `dto.NewPublicationRequest` (no caller left).

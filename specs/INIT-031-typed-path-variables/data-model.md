# Data Model: Typed path variables (INIT-031)

No persisted data changes. The "entities" are two generated packages, both shipped with the api block:

- `pkg/varkind` (template `templates/go/blocks/api/pkg/varkind/kind.go.tmpl`) — framework-free kinds.
- `internal/integration/entrypoint/pathvar` (template
  `templates/go/blocks/api/internal/integration/entrypoint/pathvar/var.go.tmpl`) — path variables and middleware.

## varkind.Kind[T] (exported interface) / kind[T] (unexported implementation)

```go
type Kind[T any] interface {
	Parse(value string) (T, error)
	Rule() string
}
```

| `kind[T]` field | Type | Meaning |
|---|---|---|
| `parse` | `func(string) (T, error)` | Text → typed value; an error means the value breaks the rule |
| `rule` | `string` | One-line rule shown in the detailed 400 `messages` |

Shipped values:

| Value | T | Accepts | Refuses | `Rule()` |
|---|---|---|---|---|
| `PositiveInt` | `uint64` | `1`…`18446744073709551615`, leading zeros | `0`, `-1`, `abc`, ` 5`, `+5`, overflow, empty | `must be a positive integer` |
| `Uint` | `uint64` | `0`…`18446744073709551615`, leading zeros | `-1`, `abc`, ` 5`, `+5`, overflow, empty | `must be a non-negative integer` |
| `UUID` | `uuid.UUID` | whatever `uuid.Parse` accepts | everything else (incl. empty) | `must be a valid UUID` |
| `Text` | `string` | any non-empty value (whitespace-only included) | empty | `must not be empty` |

A new kind is one more value in this package (`kind[T]{parse: …, rule: …}`). Imports: `errors`, `strconv`,
`github.com/google/uuid` — nothing from `internal/` or other `pkg/` packages.

## pathvar.Var[T]

| Field | Type | Meaning |
|---|---|---|
| `kind` | `varkind.Kind[T]` | How the value is parsed and the rule text |
| `name` | `string` | Path parameter name (`:id` → `"id"`), also the 400 `attribute` and the panic subject |

Created by `New[T any](kind varkind.Kind[T], name string) Var[T]`. Immutable; declared once per variable at package
level in the route package (`var itemId = pathvar.New(varkind.UUID, "id")` in `route/item.go`).

## pathvar.validation[T] (unexported middleware)

| Field | Type | Meaning |
|---|---|---|
| `refusal` | `error` | Returned when parse fails (detailed 400 or the route's own error) |
| `variable` | `Var[T]` | The declaration being validated |

`Handle(ctx)`: `variable.kind.Parse(ctx.PathParam(name))` → on error `return refusal`; else
`ctx.Locals(key(name), value)` and `return ctx.Next()`. Field order follows betteralign.

## pathvar.key

`type key string` — unexported Locals key; the stored value is only readable through `Var.Get`.

## Lifecycle per request

```
route middlewares run → validation.Handle parses PathParam(name) with the kind
   ├─ parse error → return refusal (400 or route error); chain stops
   └─ ok → Locals(key(name), T) → Next() → handler → Var.Get(ctx) returns T
ValidateWith(nil) → panic("path variable \"<name>\" needs a non-nil refusal") at route registration
Var.Get without validation on the route → panic("path variable \"<name>\" read without Validate") → server recover → 500
```

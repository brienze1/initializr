# Contract: generated `pathvar` package and the route/controller surface (INIT-031)

## Kinds API (`pkg/varkind`)

```go
type Kind[T any] interface {
	Parse(value string) (T, error)
	Rule() string
}

var (
	PositiveInt Kind[uint64]    // Rule() "must be a positive integer"
	Uint        Kind[uint64]    // Rule() "must be a non-negative integer"
	UUID        Kind[uuid.UUID] // Rule() "must be a valid UUID"
	Text        Kind[string]    // Rule() "must not be empty"
)
```

Imports: `errors`, `strconv`, `github.com/google/uuid` only (pkg Rules 2–3).

## Path-variable API (`internal/integration/entrypoint/pathvar`)

```go
type Var[T any] struct { /* kind varkind.Kind[T]; name string — unexported */ }

func New[T any](kind varkind.Kind[T], name string) Var[T]

// Detailed refusal: errs.BadRequestError("invalid path variable "+name, errorCode,
//     errs.ErrorDetails{Attribute: name, Messages: []string{kind.Rule()}})
func (v Var[T]) Validate(errorCode string) adapter.Middleware

// Route-specific refusal: returns exactly `refusal` when the value breaks the rule.
// A nil refusal panics here (route registration): `path variable "<name>" needs a non-nil refusal`.
func (v Var[T]) ValidateWith(refusal error) adapter.Middleware

// Typed read; panics with `path variable "<name>" read without Validate` when the route did not validate it.
func (v Var[T]) Get(ctx adapter.MiddlewareContext) T
```

Imports: `fmt`, `<module>/internal/integration/adapter`, `<module>/pkg/errs`, `<module>/pkg/varkind`. No
dependency getter.

## HTTP behaviour (unchanged)

| Route | Code on invalid id | Body |
|---|---|---|
| `GET /v1/items/:id` | `ITM-02400` | 400, description `invalid path variable id`, details `[{attribute: id, messages: [must be a valid UUID]}]` |
| `PUT /v1/items/:id` | `ITM-03400` | same shape |
| `DELETE /v1/items/:id` | `ITM-05400` | same shape |
| `GET /internal/v1/items/:id` | `ITM-06400` | same shape |
| `POST /v1/items/:id/attachment/upload-url` (s3) | `ATT-05400` | same shape |
| `POST /v1/items/:id/attachment` (s3) | `ATT-07400` | same shape |
| `GET /v1/items/:id/attachment/download-url` (s3) | `ATT-09400` | same shape |

## Route shape (generated `route/item.go`)

```go
var itemId = pathvar.New(varkind.UUID, "id")

items.Get("/:id").
	WithMiddlewares(i.scope.Validate(scopeItemsRead), itemId.Validate("ITM-02400")).
	Handle(func(ctx adapter.MiddlewareContext) error {
		return getItem(ctx, i.controller)
	})
...
func getItem(ctx adapter.MiddlewareContext, controller adapter.ItemController) error {
	response, err := controller.Get(ctx.Context(), itemId.Get(ctx))
	...
}
```

- `item` struct: `controller`, `scope`, `payload` (no `path`); `Item(controller, scope, payload) Routes`.
- `itemInternal` struct: `controller` only; `ItemInternal(controller) Routes`.
- s3 `itemAttachment` struct: `controller`, `scope`, `payload`; `ItemAttachment(controller, scope, payload) Routes`.
- Server wiring (fiber + gin `internal/infra/dependency/server/router.go`) drops every `entrypoint.GetPathValidator()`
  argument.

## Controller adapters

```go
// adapter.ItemController
Get(ctx context.Context, id uuid.UUID) (*dto.Item, error)
Update(ctx context.Context, id uuid.UUID, request dto.UpdateItem) (*dto.Item, error)
Delete(ctx context.Context, id uuid.UUID) error

// adapter.ItemAttachmentController (s3)
RequestUpload(ctx context.Context, id uuid.UUID, request dto.CreateAttachmentUpload) (*dto.AttachmentUpload, error)
Confirm(ctx context.Context, id uuid.UUID, request dto.ConfirmAttachment) (*dto.Item, error)
Download(ctx context.Context, id uuid.UUID) (*dto.AttachmentDownload, error)
```

Implementations pass `id.String()` to the application services and log `map[string]any{"id": id.String()}`.

## Skill-only extensions (documented in rest-router.md, never generated)

```go
// internal/integration/entrypoint/queryvar — missing or empty value → fallback; present → parse or refuse
func New[T any](kind varkind.Kind[T], name string, fallback T) Var[T]
// internal/integration/entrypoint/formvar — same shape for form fields
func New[T any](kind varkind.Kind[T], name string, fallback T) Var[T]
// each Var: Validate(errorCode string) / ValidateWith(refusal error) adapter.Middleware; Get(ctx) T
```

Extra kinds shown as "a new kind is one value in `pkg/varkind`" examples: `Bool`, `Float`, `Date`, `CommaList`.

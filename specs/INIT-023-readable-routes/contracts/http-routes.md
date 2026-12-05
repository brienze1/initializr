# Contract: generated HTTP routes (unchanged behaviour, new declaration shape)

## Integration router (`route/router.go`, identical for fiber and gin)

```go
func (r *router) Register(app adapter.Router) {
    r.health.Register(app)

    v1 := app.Group("/v1", r.trace, r.errorHandler, r.nativeAuthenticated, r.authentication)
    r.item.Register(v1)

    internal := app.Group("/internal/v1", r.trace, r.errorHandler, r.nativeInternal, r.apiKey)
    r.itemInternal.Register(internal)
}
```

## Controller declarations

```go
func (i *item) Register(v1 adapter.Router) {
    items := v1.Group("/items")

    items.Post("").
        WithMiddlewares(i.scope.Validate(scopeItemsWrite), i.payload.Validate("ITM-01400", dto.CreateItem{})).
        Handle(i.create)
    items.Get("").
        WithMiddlewares(i.scope.Validate(scopeItemsRead)).
        Handle(i.list)
    items.Get("/:id").
        WithMiddlewares(i.scope.Validate(scopeItemsRead), i.path.Validate("ITM-02400", vartype.UUID, "id")).
        Handle(i.get)
    items.Put("/:id").
        WithMiddlewares(
            i.scope.Validate(scopeItemsWrite),
            i.path.Validate("ITM-03400", vartype.UUID, "id"),
            i.payload.Validate("ITM-04400", dto.UpdateItem{}),
        ).
        Handle(i.update)
    items.Delete("/:id").
        WithMiddlewares(i.scope.Validate(scopeItemsWrite, "step-up"), i.path.Validate("ITM-05400", vartype.UUID, "id")).
        Handle(i.delete)
}

func (i *itemInternal) Register(internal adapter.Router) {
    items := internal.Group("/items")

    items.Get("/:id").
        WithMiddlewares(i.path.Validate("ITM-06400", vartype.UUID, "id")).
        Handle(i.get)
}
```

Health: `app.Get("/health").Handle(h.check)`.

## Served routes (must not change)

| Method | URL | Chain (in order) | Success |
|---|---|---|---|
| GET | `/health` | global → handler | 200/503 |
| POST | `/v1/items` | global → v1 (trace, error handler, native authenticated, authentication) → native route → scope `items:write` → payload `ITM-01400` → handler | 201 |
| GET | `/v1/items` | … → native route → scope `items:read` → handler | 200 |
| GET | `/v1/items/:id` | … → native route → scope `items:read` → path `ITM-02400` → handler | 200 |
| PUT | `/v1/items/:id` | … → native route → scope `items:write` → path `ITM-03400` → payload `ITM-04400` → handler | 200 |
| DELETE | `/v1/items/:id` | … → native route (`step-up`) → scope `items:write` + `step-up` → path `ITM-05400` → handler | 204 |
| GET | `/internal/v1/items/:id` | global → internal (trace, error handler, native internal, API key) → path `ITM-06400` → handler | 200 |

Error codes are unchanged: `AUT-01401` (no token), `AUT-02401` (invalid token), `AUT-04503` (key set) come from
authentication; `AUT-03403` (missing scope) comes from the scope validator; `AUT-05401` comes from the API key.

Worker-only mode: `/health` is served, and every other path answers `404` `RTE-01404`.

# Contract: generated HTTP routes (unchanged behaviour, new declaration shape)

## Declaration (identical for fiber and gin)

```go
func (i *item) Register(groups Groups) {
    items := groups.Authenticated.Group("/items")
    items.Post("", i.authorization.Validate(scopeItemsWrite), i.payload.Validate("ITM-01400", dto.CreateItem{}), <create>)
    items.Get("", i.authorization.Validate(scopeItemsRead), <list>)
    items.Get("/:id", i.authorization.Validate(scopeItemsRead), i.path.Validate("ITM-02400", vartype.UUID, "id"), i.getItem())
    items.Put("/:id", i.authorization.Validate(scopeItemsWrite), i.path.Validate("ITM-03400", vartype.UUID, "id"), i.payload.Validate("ITM-04400", dto.UpdateItem{}), <update>)
    items.Delete("/:id", i.authorization.Validate(scopeItemsWrite, "step-up"), i.path.Validate("ITM-05400", vartype.UUID, "id"), <delete>)

    internal := groups.Internal.Group("/items")
    internal.Get("/:id", i.path.Validate("ITM-06400", vartype.UUID, "id"), i.getItem())
}
```

Health: `groups.Public.Get("/health", <check>)`.

## Served routes (must not change)

| Method | URL | Chain (in order) | Success |
|---|---|---|---|
| GET | `/health` | global → handler | 200/503 |
| POST | `/v1/items` | global → group (trace, error handler, native authenticated) → native route → auth `items:write` → payload `ITM-01400` → handler | 201 |
| GET | `/v1/items` | … → native route → auth `items:read` → handler | 200 |
| GET | `/v1/items/:id` | … → native route → auth `items:read` → path `ITM-02400` → handler | 200 |
| PUT | `/v1/items/:id` | … → native route → auth `items:write` → path `ITM-03400` → payload `ITM-04400` → handler | 200 |
| DELETE | `/v1/items/:id` | … → native route (`step-up`) → auth `items:write` + `step-up` → path `ITM-05400` → handler | 204 |
| GET | `/internal/v1/items/:id` | global → group (trace, error handler, native internal, API key) → path `ITM-06400` → handler | 200 |

Worker-only mode: `/health` is served, and every other path answers `404` `RTE-01404`.

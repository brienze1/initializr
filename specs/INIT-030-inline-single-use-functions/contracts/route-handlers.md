# Contract: generated route handlers

Applies to `templates/go/blocks/api/internal/integration/entrypoint/route/{item,item_internal,health}.go.tmpl`,
identical for `--server fiber` and `--server gin`. Behaviour (status codes, bodies, middlewares and their order) is
unchanged; only the shape of the source changes.

## item.go

```go
func (i *item) Register(v1 adapter.Router) {
	items := v1.Group("/items")

	items.Post("").
		WithMiddlewares(i.scope.Validate(scopeItemsWrite), i.payload.Validate("ITM-01400", dto.CreateItem{})).
		Handle(func(ctx adapter.MiddlewareContext) error {
			response, err := i.controller.Create(ctx.Context(), *ctx.Locals("CreateItem").(*dto.CreateItem))
			if err != nil {
				return err
			}
			return ctx.Status(http.StatusCreated).JSON(response)
		})

	items.Get("").
		WithMiddlewares(i.scope.Validate(scopeItemsRead)).
		Handle(func(ctx adapter.MiddlewareContext) error {
			response, err := i.controller.List(ctx.Context())
			if err != nil {
				return err
			}
			return ctx.Status(http.StatusOK).JSON(response)
		})

	items.Get("/:id").
		WithMiddlewares(i.scope.Validate(scopeItemsRead), i.path.Validate("ITM-02400", vartype.UUID, "id")).
		Handle(func(ctx adapter.MiddlewareContext) error {
			return getItem(ctx, i.controller)
		})

	items.Put("/:id").
		WithMiddlewares(
			i.scope.Validate(scopeItemsWrite),
			i.path.Validate("ITM-03400", vartype.UUID, "id"),
			i.payload.Validate("ITM-04400", dto.UpdateItem{}),
		).
		Handle(func(ctx adapter.MiddlewareContext) error {
			response, err := i.controller.Update(ctx.Context(), ctx.Locals("id").(string), *ctx.Locals("UpdateItem").(*dto.UpdateItem))
			if err != nil {
				return err
			}
			return ctx.Status(http.StatusOK).JSON(response)
		})

	items.Delete("/:id").
		WithMiddlewares(i.scope.Validate(scopeItemsWrite, "step-up"), i.path.Validate("ITM-05400", vartype.UUID, "id")).
		Handle(func(ctx adapter.MiddlewareContext) error {
			if err := i.controller.Delete(ctx.Context(), ctx.Locals("id").(string)); err != nil {
				return err
			}
			return ctx.SendStatus(http.StatusNoContent)
		})
}

func getItem(ctx adapter.MiddlewareContext, controller adapter.ItemController) error { /* unchanged */ }
```

No `func (i *item) create|list|get|update|delete` methods remain. Lines stay within golines' 150 columns (the
`Update` call is wrapped one argument per line if it exceeds it).

## item_internal.go

```go
	items.Get("/:id").
		WithMiddlewares(i.path.Validate("ITM-06400", vartype.UUID, "id")).
		Handle(func(ctx adapter.MiddlewareContext) error {
			return getItem(ctx, i.controller)
		})
```

No `func (i *itemInternal) get` method remains.

## health.go

```go
func (h *health) Register(app adapter.Router) {
	app.Get("/health").Handle(func(ctx adapter.MiddlewareContext) error {
		// with databases or the worker:
		response := h.controller.Check(ctx.Context())
		return ctx.Status(response.StatusCode()).JSON(response)
		// otherwise:
		// return ctx.Status(http.StatusOK).JSON(h.controller.Check(ctx.Context()))
	})
}
```

(The comments above only mark the two template branches; the rendered file has no comments.) No
`func (h *health) check` method remains.

## Rule

A named handler exists only when two or more routes use it; today that is `getItem` alone.

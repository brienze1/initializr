#language: en
#utf-8

@all @generate_routes
Feature: Generated APIs declare readable routes once, outside framework code

  @generate_routes_declared
  Scenario Outline: A <server> API declares its routes framework-free, each file on the router it lives on
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/adapter/router.go" should contain "type Router interface"
    And the file "out/internal/integration/adapter/router.go" should contain "Group(prefix string, middlewares ...Middleware) Router"
    And the file "out/internal/integration/adapter/router.go" should contain "Post(path string) Route"
    And the file "out/internal/integration/adapter/router.go" should contain "Patch(path string) Route"
    And the file "out/internal/integration/adapter/router.go" should contain "type Route interface"
    And the file "out/internal/integration/adapter/router.go" should contain "WithMiddlewares(middlewares ...Middleware) Route"
    And the file "out/internal/integration/adapter/router.go" should contain "Handle(handler Handler)"
    And the file "out/internal/integration/adapter/router.go" should contain "type Handler func(ctx MiddlewareContext) error"
    And the file "out/internal/integration/adapter/scope_validator.go" should contain "Validate(scope string, tags ...string) Middleware"
    And the file "out/internal/integration/adapter/scope_validator.go" should contain "type ScopeMiddleware interface"
    And the file "out/internal/integration/adapter/scope_validator.go" should contain "Requirement() dto.RouteRequirement"
    And the file "out/internal/integration/entrypoint/route/route.go" should contain "Register(router adapter.Router)"
    And the file "out/internal/integration/entrypoint/route/route.go" should not contain "type Groups struct"
    And the file "out/internal/integration/entrypoint/route/route.go" should not contain "type Route struct"
    And the file "out/internal/integration/entrypoint/route/health.go" should contain "func Health(controller adapter.HealthController) Routes"
    And the file "out/internal/integration/entrypoint/route/item.go" should contain "func (i *item) Register(v1 adapter.Router)"
    And the file "out/internal/integration/entrypoint/route/item.go" should contain "scope adapter.ScopeValidator"
    And the file "out/internal/integration/entrypoint/route/item_internal.go" should contain "func (i *itemInternal) Register(internal adapter.Router)"
    And the file "out/internal/integration/entrypoint/route/router.go" should contain "func (r *router) Register(app adapter.Router)"
    And the path "out/internal/integration/adapter/authorization_validator.go" should not exist
    And the path "out/internal/integration/entrypoint/enums/route_group.go" should not exist
    And the path "out/internal/integration/entrypoint/enums/routegroup" should not exist
    And no file under "out/internal" should match "routegroup|RouteGroup|Requirement:|Validations:|route\.Groups|AuthorizationValidator|AuthorizationMiddleware"
    And no file under "out/internal/integration" should match "gin-gonic|gofiber"
    And the file "out/internal/infra/dependency/server/router.go" should contain "route.Router("
    And the file "out/internal/infra/dependency/server/router.go" should contain "route.Item("
    And the file "out/internal/infra/dependency/server/router.go" should contain "route.ItemInternal("
    And the file "out/internal/infra/dependency/server/router.go" should contain "entrypoint.GetAuthentication()"
    And the file "out/internal/infra/dependency/server/router.go" should contain "entrypoint.GetScopeValidator()"

    Examples:
      | server |
      | fiber  |
      | gin    |

  @generate_routes_contract
  Scenario: The integration router builds the groups and their middlewares in one place
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/entrypoint/route/router.go" should contain the text
    """
    r.health.Register(app)
    """
    And the file "out/internal/integration/entrypoint/route/router.go" should contain the text
    """
    v1 := app.Group("/v1", r.trace, r.errorHandler, r.authentication)
    	r.item.Register(v1)
    """
    And the file "out/internal/integration/entrypoint/route/router.go" should contain the text
    """
    internal := app.Group("/internal/v1", r.trace, r.errorHandler, r.apiKey)
    	r.itemInternal.Register(internal)
    """
    And the file "out/internal/integration/entrypoint/route/router.go" should not contain "native"

  @generate_routes_contract
  Scenario Outline: The <server> item declarations read verb, path, middlewares in run order, then the handler written inline
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    items := v1.Group("/items")
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    items.Post("").
    		WithMiddlewares(i.scope.Validate(scopeItemsWrite), i.payload.Validate("ITM-01400", dto.CreateItem{})).
    		Handle(func(ctx adapter.MiddlewareContext) error {
    			response, err := i.controller.Create(ctx.Context(), *ctx.Locals("CreateItem").(*dto.CreateItem))
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    items.Get("").
    		WithMiddlewares(i.scope.Validate(scopeItemsRead)).
    		Handle(func(ctx adapter.MiddlewareContext) error {
    			response, err := i.controller.List(ctx.Context())
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    items.Get("/:id").
    		WithMiddlewares(i.scope.Validate(scopeItemsRead), itemId.Validate("ITM-02400")).
    		Handle(func(ctx adapter.MiddlewareContext) error {
    			return getItem(ctx, i.controller)
    		})
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    items.Put("/:id").
    		WithMiddlewares(
    			i.scope.Validate(scopeItemsWrite),
    			itemId.Validate("ITM-03400"),
    			i.payload.Validate("ITM-04400", dto.UpdateItem{}),
    		).
    		Handle(func(ctx adapter.MiddlewareContext) error {
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    i.controller.Update(
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    items.Delete("/:id").
    		WithMiddlewares(i.scope.Validate(scopeItemsWrite, "step-up"), itemId.Validate("ITM-05400")).
    		Handle(func(ctx adapter.MiddlewareContext) error {
    			if err := i.controller.Delete(ctx.Context(), itemId.Get(ctx)); err != nil {
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain "func getItem(ctx adapter.MiddlewareContext, controller adapter.ItemController) error"
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    var itemId = pathvar.New(varkind.UUID, "id")
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain "controller.Get(ctx.Context(), itemId.Get(ctx))"
    And the file "out/internal/integration/entrypoint/route/item_internal.go" should contain the text
    """
    items := internal.Group("/items")
    """
    And the file "out/internal/integration/entrypoint/route/item_internal.go" should contain the text
    """
    items.Get("/:id").
    		WithMiddlewares(itemId.Validate("ITM-06400")).
    		Handle(func(ctx adapter.MiddlewareContext) error {
    			return getItem(ctx, i.controller)
    		})
    """
    And the file "out/internal/integration/entrypoint/route/health.go" should contain the text
    """
    app.Get("/health").Handle(func(ctx adapter.MiddlewareContext) error {
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should not contain "Handle(i."
    And the file "out/internal/integration/entrypoint/route/item_internal.go" should not contain "Handle(i."
    And the file "out/internal/integration/entrypoint/route/health.go" should not contain "Handle(h."
    And the file "out/internal/integration/entrypoint/route/item.go" should not contain "func (i *item) create("
    And the file "out/internal/integration/entrypoint/route/item.go" should not contain "func (i *item) list("
    And the file "out/internal/integration/entrypoint/route/item.go" should not contain "func (i *item) get("
    And the file "out/internal/integration/entrypoint/route/item.go" should not contain "func (i *item) update("
    And the file "out/internal/integration/entrypoint/route/item.go" should not contain "func (i *item) delete("
    And the file "out/internal/integration/entrypoint/route/item_internal.go" should not contain "func (i *itemInternal) get("
    And the file "out/internal/integration/entrypoint/route/health.go" should not contain "func (h *health) check("
    And no file under "out/internal/integration/entrypoint/route" should match "Handle\([a-z]+\.[a-z]+\)"

    Examples:
      | server |
      | fiber  |
      | gin    |

  @generate_routes_contract
  Scenario Outline: The item declarations keep the <value> contract value
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/entrypoint/route/<file>" should contain "<value>"

    Examples:
      | file             | value                 |
      | item.go          | items:read            |
      | item.go          | items:write           |
      | item.go          | step-up               |
      | item.go          | http.StatusCreated    |
      | item.go          | http.StatusNoContent  |
      | item_internal.go | ITM-06400             |

  @generate_routes_auth
  Scenario Outline: With --auth <auth> authentication is a group middleware and the scope a route middleware
    When I run initializr with args "new go --name orders --module github.com/acme/orders --auth <auth> --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/entrypoint/authentication.go" should contain "func GetAuthentication() adapter.Middleware"
    And the file "out/internal/infra/dependency/entrypoint/scope_validator.go" should contain "func GetScopeValidator() adapter.ScopeValidator"
    And the path "out/internal/infra/dependency/entrypoint/authorization_validator.go" should not exist
    And the file "out/internal/integration/entrypoint/middleware/<authentication>" should contain "<constructor>"

    Examples:
      | auth | authentication           | constructor                                                               |
      | jwt  | authentication.go        | func NewAuthenticationMiddleware(listJwk usecase.ListJwk) adapter.Middleware |
      | jwt  | scope_validator.go       | func ScopeValidator() adapter.ScopeValidator                              |
      | none | open_authentication.go   | func NewOpenAuthenticationMiddleware() adapter.Middleware                 |
      | none | open_scope_validator.go  | func OpenScopeValidator() adapter.ScopeValidator                          |

  @generate_routes_root_path
  Scenario: No route declaration registers a trailing-slash group root
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres,rabbitmq --entrypoint api,worker --dir out -o json"
    Then the exit code should be 0
    And no file under "out/internal/integration/entrypoint/route" should match "\.(Get|Post|Put|Patch|Delete)\(./.\)"

  @generate_routes_binding
  Scenario Outline: The <server> binding implements the neutral router and keeps the native hooks
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/server/router/<server>_routes.go" should contain "adapter.Router"
    And the file "out/internal/infra/server/router/<server>_routes.go" should contain "adapter.ScopeMiddleware"
    And the file "out/internal/infra/server/router/<server>_routes.go" should contain ".Requirement()"
    And the file "out/internal/infra/server/router/<server>_routes.go" should contain "func (r *<server>Route) Handle(handler adapter.Handler)"
    And the path "out/internal/infra/server/router/native.go" should not exist
    And the file "out/internal/infra/server/router/router.go" should contain "r.routes.Register(&<server>Routes{"
    And the file "out/internal/infra/server/router/router.go" should not contain "func (r *router) bind("
    And the file "out/internal/infra/server/router/router.go" should contain "r.native.Authenticated,"
    And the file "out/internal/infra/server/router/router.go" should contain "r.native.Internal,"
    And the file "out/internal/infra/dependency/server/router.go" should not contain "router.Native("
    And the file "out/internal/infra/server/router/native_http.go" should contain "Route         func(requirement dto.RouteRequirement) []<handler>"
    And the path "out/internal/infra/server/router/public_only_routes.go" should not exist

    Examples:
      | server | handler         |
      | fiber  | fiber.Handler   |
      | gin    | gin.HandlerFunc |

  @generate_routes_worker
  Scenario Outline: A <server> API with the worker entrypoint serves only public routes in worker mode
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --with rabbitmq --entrypoint api,worker --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/server/router/public_only_routes.go" should contain "adapter.Router"
    And the file "out/internal/infra/server/router/router.go" should contain "RTE-01404"
    And the path "out/internal/infra/server/router/discarded_routes.go" should not exist

    Examples:
      | server |
      | fiber  |
      | gin    |

  @generate_routes_removed
  Scenario Outline: A <server> API has no per-controller route files in the router
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the path "out/internal/infra/server/router/item_routes.go" should not exist
    And the path "out/internal/infra/server/router/internal_routes.go" should not exist
    And the path "out/internal/infra/server/router/health_routes.go" should not exist
    And the file "out/internal/infra/server/router/router.go" should not contain "registerItemRoutes"
    And the file "out/internal/infra/server/router/native_http.go" should contain "type NativeHttp struct"

    Examples:
      | server |
      | fiber  |
      | gin    |

  @generate_routes_identical
  Scenario: Both servers render the same route declarations
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres,rabbitmq --entrypoint api,worker --dir fiber -o json"
    And I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres,rabbitmq --entrypoint api,worker --server gin --dir gin -o json"
    Then the exit code should be 0
    And the file "fiber/internal/integration/entrypoint/route/item.go" should exist
    When I compare the files under "fiber/internal/integration/entrypoint/route" with the files of the same relative path under "gin/internal/integration/entrypoint/route"
    Then the comparison should report no differences
    When I compare the files under "gin/internal/integration/entrypoint/route" with the files of the same relative path under "fiber/internal/integration/entrypoint/route"
    Then the comparison should report no differences

  @generate_routes_skills
  Scenario Outline: The skills of a <server> API teach the integration router, the builder and inherited authentication
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/controllers.md" should contain "internal/integration/entrypoint/route/"
    And the file "out/.claude/skills/rest-router.md" should contain "internal/integration/entrypoint/route/"
    And the file "out/.claude/skills/rest-router.md" should contain "func (r *router) Register(app adapter.Router)"
    And the file "out/.claude/skills/rest-router.md" should contain "WithMiddlewares("
    And the file "out/.claude/skills/rest-router.md" should contain "Handle(func(ctx adapter.MiddlewareContext) error {"
    And the file "out/.claude/skills/rest-router.md" should not contain "Handle(i.create)"
    And the file "out/.claude/skills/rest-router.md" should contain "i.scope.Validate(scopeItemsWrite"
    And the file "out/.claude/skills/rest-router.md" should contain "adapter.ScopeMiddleware"
    And the file "out/.claude/skills/rest-router.md" should not contain "item_routes.go"
    And the file "out/.claude/skills/rest-router.md" should not contain "Requirement:"
    And the file "out/.claude/skills/rest-router.md" should not contain "routegroup"
    And the file "out/.claude/skills/architecture.md" should contain "internal/integration/entrypoint/route/"
    And the file "out/.claude/skills/architecture.md" should not contain "user_routes.go"
    And the file "out/.claude/skills/dependency-injection.md" should contain "route.Router("
    And no file under "out/.claude/skills" should match "routegroup|Validate\(dto\.RouteRequirement|Register\(groups Groups\)|AuthorizationValidator|AuthorizationMiddleware|groups\.Authenticated"

    Examples:
      | server |
      | fiber  |
      | gin    |

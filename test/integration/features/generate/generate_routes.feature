#language: en
#utf-8

@all @generate_routes
Feature: Generated APIs declare readable routes once, outside framework code

  @generate_routes_declared
  Scenario Outline: A <server> API declares its routes as groups, verbs and middlewares in the integration route package
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/adapter/router.go" should contain "type Router interface"
    And the file "out/internal/integration/adapter/router.go" should contain "Group(prefix string, middlewares ...Middleware) Router"
    And the file "out/internal/integration/adapter/router.go" should contain "Post(path string, middlewares ...Middleware)"
    And the file "out/internal/integration/adapter/router.go" should contain "Patch(path string, middlewares ...Middleware)"
    And the file "out/internal/integration/adapter/authorization_validator.go" should contain "Validate(scope string, tags ...string) Middleware"
    And the file "out/internal/integration/adapter/authorization_validator.go" should contain "type AuthorizationMiddleware interface"
    And the file "out/internal/integration/adapter/authorization_validator.go" should contain "Requirement() dto.RouteRequirement"
    And the file "out/internal/integration/entrypoint/route/route.go" should contain "type Groups struct"
    And the file "out/internal/integration/entrypoint/route/route.go" should contain "type Routes interface"
    And the file "out/internal/integration/entrypoint/route/route.go" should contain "Register(groups Groups)"
    And the file "out/internal/integration/entrypoint/route/route.go" should contain "type Handler func(ctx adapter.MiddlewareContext) error"
    And the file "out/internal/integration/entrypoint/route/route.go" should not contain "type Route struct"
    And the file "out/internal/integration/entrypoint/route/health.go" should contain "func Health(controller adapter.HealthController) Routes"
    And the file "out/internal/integration/entrypoint/route/item.go" should contain "func Item("
    And the file "out/internal/integration/entrypoint/route/item.go" should contain "authorization adapter.AuthorizationValidator"
    And the file "out/internal/integration/entrypoint/route/item.go" should contain ") Routes {"
    And the path "out/internal/integration/entrypoint/enums/route_group.go" should not exist
    And the path "out/internal/integration/entrypoint/enums/routegroup" should not exist
    And no file under "out/internal" should match "routegroup|RouteGroup|Requirement:|Validations:"
    And no file under "out/internal/integration" should match "gin-gonic|gofiber"
    And the file "out/internal/infra/dependency/server/router.go" should contain "route.Health("
    And the file "out/internal/infra/dependency/server/router.go" should contain "route.Item("
    And the file "out/internal/infra/dependency/server/router.go" should contain "[]route.Routes{"

    Examples:
      | server |
      | fiber  |
      | gin    |

  @generate_routes_contract
  Scenario: The item declaration reads group, verb, path, authorization, validations and handler in order
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    items := groups.Authenticated.Group("/items")
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    items.Post("",
    		i.authorization.Validate(scopeItemsWrite),
    		i.payload.Validate("ITM-01400", dto.CreateItem{}),
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    items.Get("", i.authorization.Validate(scopeItemsRead),
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    items.Get("/:id", i.authorization.Validate(scopeItemsRead), i.path.Validate("ITM-02400", vartype.UUID, "id"), i.getItem())
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    items.Put("/:id",
    		i.authorization.Validate(scopeItemsWrite),
    		i.path.Validate("ITM-03400", vartype.UUID, "id"),
    		i.payload.Validate("ITM-04400", dto.UpdateItem{}),
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    items.Delete("/:id",
    		i.authorization.Validate(scopeItemsWrite, "step-up"),
    		i.path.Validate("ITM-05400", vartype.UUID, "id"),
    """
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    internal := groups.Internal.Group("/items")
    	internal.Get("/:id", i.path.Validate("ITM-06400", vartype.UUID, "id"), i.getItem())
    """
    And the file "out/internal/integration/entrypoint/route/health.go" should contain the text
    """
    groups.Public.Get("/health",
    """

  @generate_routes_contract
  Scenario Outline: The item declaration keeps the <value> contract value
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/entrypoint/route/item.go" should contain "<value>"

    Examples:
      | value                 |
      | items:read            |
      | items:write           |
      | step-up               |
      | http.StatusCreated    |
      | http.StatusNoContent  |

  @generate_routes_root_path
  Scenario: No route declaration registers a trailing-slash group root
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres,rabbitmq --entrypoint api,worker --dir out -o json"
    Then the exit code should be 0
    And no file under "out/internal/integration/entrypoint/route" should match "\.(Get|Post|Put|Patch|Delete)\(./.,"

  @generate_routes_binding
  Scenario Outline: The <server> binding implements the neutral router and keeps the native per-route hook
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/server/router/<server>_routes.go" should contain "adapter.Router"
    And the file "out/internal/infra/server/router/<server>_routes.go" should contain "adapter.AuthorizationMiddleware"
    And the file "out/internal/infra/server/router/<server>_routes.go" should contain ".Requirement()"
    And the file "out/internal/infra/server/router/router.go" should contain "Register(groups)"
    And the file "out/internal/infra/server/router/router.go" should not contain "authorizationValidator"
    And the file "out/internal/infra/server/router/native_http.go" should contain "Route         func(requirement dto.RouteRequirement) []<handler>"
    And the path "out/internal/infra/server/router/discarded_routes.go" should not exist

    Examples:
      | server | handler         |
      | fiber  | fiber.Handler   |
      | gin    | gin.HandlerFunc |

  @generate_routes_worker
  Scenario Outline: A <server> API with the worker entrypoint hands unserved groups a router that registers nothing
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --with rabbitmq --entrypoint api,worker --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/server/router/discarded_routes.go" should contain "adapter.Router"
    And the file "out/internal/infra/server/router/router.go" should contain "RTE-01404"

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
  Scenario Outline: The skills of a <server> API teach groups, verbs and middlewares
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/controllers.md" should contain "internal/integration/entrypoint/route/"
    And the file "out/.claude/skills/rest-router.md" should contain "internal/integration/entrypoint/route/"
    And the file "out/.claude/skills/rest-router.md" should contain "Register(groups Groups)"
    And the file "out/.claude/skills/rest-router.md" should contain "i.authorization.Validate(scopeItemsWrite"
    And the file "out/.claude/skills/rest-router.md" should contain "adapter.AuthorizationMiddleware"
    And the file "out/.claude/skills/rest-router.md" should not contain "item_routes.go"
    And the file "out/.claude/skills/rest-router.md" should not contain "Requirement:"
    And the file "out/.claude/skills/rest-router.md" should not contain "routegroup"
    And the file "out/.claude/skills/architecture.md" should contain "internal/integration/entrypoint/route/"
    And the file "out/.claude/skills/architecture.md" should not contain "user_routes.go"
    And the file "out/.claude/skills/dependency-injection.md" should contain "route.Item("
    And the file "out/.claude/skills/dependency-injection.md" should contain "[]route.Routes{"
    And no file under "out/.claude/skills" should match "routegroup|Validate\(dto\.RouteRequirement"

    Examples:
      | server |
      | fiber  |
      | gin    |

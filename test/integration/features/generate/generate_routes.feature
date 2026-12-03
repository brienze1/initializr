#language: en
#utf-8

@all @generate_routes
Feature: Generated APIs declare their routes once, outside framework code

  @generate_routes_declared
  Scenario Outline: A <server> API declares its routes in the integration route package
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/entrypoint/route/route.go" should contain "type Route struct"
    And the file "out/internal/integration/entrypoint/route/route.go" should contain "Requirement *dto.RouteRequirement"
    And the file "out/internal/integration/entrypoint/route/route.go" should contain "type Handler func(ctx adapter.MiddlewareContext) error"
    And the file "out/internal/integration/entrypoint/enums/route_group.go" should contain "type RouteGroup string"
    And the file "out/internal/integration/entrypoint/enums/routegroup/value.go" should contain "Authenticated"
    And the file "out/internal/integration/entrypoint/route/health.go" should contain "func Health(controller adapter.HealthController) []Route"
    And the file "out/internal/integration/entrypoint/route/health.go" should contain "/health"
    And the file "out/internal/integration/entrypoint/route/item.go" should contain "func Item(controller adapter.ItemController, payload adapter.PayloadValidator, path adapter.PathValidator) []Route"
    And no file under "out/internal/integration" should match "gin-gonic|gofiber"
    And the file "out/internal/infra/server/router/router.go" should contain "route.Route"
    And the file "out/internal/infra/dependency/server/router.go" should contain "route.Health("
    And the file "out/internal/infra/dependency/server/router.go" should contain "route.Item("

    Examples:
      | server |
      | fiber  |
      | gin    |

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
      | ITM-01400             |
      | ITM-02400             |
      | ITM-03400             |
      | ITM-04400             |
      | ITM-05400             |
      | ITM-06400             |
      | routegroup.Internal   |
      | dto.CreateItem{}      |
      | dto.UpdateItem{}      |
      | http.StatusNoContent  |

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
  Scenario Outline: The skills of a <server> API teach the route package
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/controllers.md" should contain "internal/integration/entrypoint/route/"
    And the file "out/.claude/skills/rest-router.md" should contain "internal/integration/entrypoint/route/"
    And the file "out/.claude/skills/rest-router.md" should not contain "item_routes.go"
    And the file "out/.claude/skills/architecture.md" should contain "internal/integration/entrypoint/route/"
    And the file "out/.claude/skills/architecture.md" should not contain "user_routes.go"
    And the file "out/.claude/skills/dependency-injection.md" should contain "route.Item("

    Examples:
      | server |
      | fiber  |
      | gin    |

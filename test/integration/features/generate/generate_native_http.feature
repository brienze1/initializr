#language: en
#utf-8

@all @native_http
Feature: Generated APIs take framework-native middleware and engine setup from one dependency getter

  @native_http_seam
  Scenario Outline: A <server> API builds its native HTTP pieces in one getter consumed by the router
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/server/router/native_http.go" should contain "type NativeHttp struct"
    And the file "out/internal/infra/server/router/native_http.go" should contain "Engine        func(app <engine>)"
    And the file "out/internal/infra/server/router/native_http.go" should contain "Global        []<handler>"
    And the file "out/internal/infra/server/router/native_http.go" should contain "Authenticated []<handler>"
    And the file "out/internal/infra/server/router/native_http.go" should contain "Internal      []<handler>"
    And the file "out/internal/infra/server/router/native_http.go" should contain "Route         func(requirement dto.RouteRequirement) []<handler>"
    And the file "out/internal/infra/server/router/native_http.go" should not contain "<other>"
    And the file "out/internal/infra/dependency/server/http_native.go" should contain "func GetNativeHttp() router.NativeHttp"
    And the file "out/internal/infra/dependency/server/http_native.go" should contain "func SetNativeHttp(native router.NativeHttp)"
    And the file "out/internal/infra/dependency/server/http_native.go" should contain "sync.Once"
    And the file "out/internal/infra/dependency/server/http_native.go" should not contain "Telemetry"
    And the file "out/internal/infra/dependency/server/http_native.go" should not contain "<other>"
    And the file "out/internal/infra/dependency/server/router.go" should contain "GetNativeHttp()"
    And the file "out/internal/infra/server/router/router.go" should not contain "Telemetry"
    And the file "out/test/integration/features/native/native_http.feature" should exist
    And the file "out/test/integration/steps/native_http_example_test.go" should contain "func nativeHttpExample(base router.NativeHttp"
    And the file "out/test/integration/steps/step_definitions_test.go" should contain "SetNativeHttp(nativeHttpExample("
    And no file under "out/internal/infra/server/router" should match "reflect"
    And no file under "out/internal/infra/dependency/server" should match "reflect"

    Examples:
      | server | engine       | handler         | other   |
      | fiber  | *fiber.App   | fiber.Handler   | gin.    |
      | gin    | *gin.Engine  | gin.HandlerFunc | fiber.  |

  @native_http_inner_layers
  Scenario Outline: Native framework types stay out of the inner layers of a <server> API
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And no file under "out/internal/domain" should match "<framework>"
    And no file under "out/internal/application" should match "<framework>"
    And no file under "out/internal/integration" should match "<framework>"
    And the file "out/internal/integration/entrypoint/dto/route_requirement.go" should contain "Scope string"
    And the file "out/internal/integration/entrypoint/dto/route_requirement.go" should contain "Tags  []string"
    And the file "out/internal/integration/adapter/middleware_context.go" should contain "Written() bool"

    Examples:
      | server | framework                 |
      | fiber  | github.com/gofiber/fiber  |
      | gin    | github.com/gin-gonic/gin  |

  @native_http_locals
  Scenario: Every API ships a neutral way to move framework locals into the request context
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/entrypoint/middleware/context_from_locals.go" should contain "func NewContextFromLocalsMiddleware(keys ...string) adapter.Middleware"
    And the file "out/internal/integration/entrypoint/middleware/context_from_locals.go" should contain "func LocalFromContext(ctx context.Context, key string) any"

  @native_http_skill
  Scenario Outline: The <server> rest-router skill documents the native HTTP order and the locals path
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/rest-router.md" should contain "Native HTTP order"
    And the file "out/.claude/skills/rest-router.md" should contain "NewContextFromLocalsMiddleware"
    And the file "out/.claude/skills/rest-router.md" should contain "LocalFromContext"
    And the file "out/.claude/skills/rest-router.md" should contain "Written() bool"
    And the file "out/.claude/skills/dependency-injection.md" should contain "internal/infra/dependency/server/http_native.go"

    Examples:
      | server |
      | fiber  |
      | gin    |

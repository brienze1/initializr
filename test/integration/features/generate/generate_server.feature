#language: en
#utf-8

@all @server
Feature: Choose the HTTP server of a generated API

  @server_default
  Scenario: Without --server the API is built on Fiber
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.options.server" should be "fiber"
    And the file "out/internal/infra/server/context/fiber.go" should exist
    And the file "out/internal/infra/server/middleware/fiber_middleware.go" should exist
    And the path "out/internal/infra/server/context/gin.go" should not exist
    And the file "out/go.mod" should contain "github.com/gofiber/fiber/v2"
    And the file "out/go.mod" should not contain "github.com/gin-gonic/gin"
    And the file "out/.claude/skills/rest-router.md" should contain "fiber.Ctx"

  @server_gin
  Scenario: --server gin builds the API on gin and leaves no trace of Fiber
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server gin --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.options.server" should be "gin"
    And the file "out/internal/infra/server/context/gin.go" should exist
    And the file "out/internal/infra/server/middleware/gin_middleware.go" should exist
    And the path "out/internal/infra/server/context/fiber.go" should not exist
    And the path "out/internal/infra/server/middleware/fiber_middleware.go" should not exist
    And the file "out/go.mod" should contain "github.com/gin-gonic/gin"
    And the file "out/go.mod" should not contain "gofiber"
    And the file "out/go.sum" should not contain "gofiber"
    And no file under "out/internal" should match "gofiber"
    And no file under "out/test" should match "gofiber"
    And the file "out/.claude/skills/rest-router.md" should contain "gin.Context"
    And the file "out/.claude/skills/rest-router.md" should not contain "fiber.Ctx"
    And the file "out/README.md" should contain "REST API (Gin)"

  @server_same_contract
  Scenario: A gin API ships the same BDD contract as a Fiber API
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres,redis,sqs,http-client --dir fiber -o json"
    And I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres,redis,sqs,http-client --server gin --dir gin -o json"
    Then the exit code should be 0
    When I compare the files under "fiber/test/integration/features" with the files of the same relative path under "gin/test/integration/features"
    Then the comparison should report no differences

  @server_unknown
  Scenario: An unknown server is rejected with the allowed values and nothing is written
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server echo --dir out -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.field" should be "server"
    And the stderr should contain "unknown server"
    And the stderr should contain "use one of fiber, gin"
    And the path "out" should not exist

  @server_dry_run
  Scenario: A dry run with --server gin lists the gin files
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server gin --dir out --dry-run -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.created" should contain "internal/infra/server/context/gin.go"
    And the stdout JSON array "result.created" should not contain "internal/infra/server/context/fiber.go"
    And the path "out" should not exist

#language: en
#utf-8

@all @agent @replacing_a_client
Feature: Generated repositories explain how to replace each external client

  @replacing_a_client_rule
  Scenario: Every repository ships the skill with the import rule and the allowlist as the extension point
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/.claude/skills/replacing-a-client.md" should exist
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "Nothing outside `internal/infra/dependency`, `internal/infra/server` and `cmd/` may import the replacement library"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "import-allowlist.txt"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "make check-imports"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "lifecycle.GetRegistry().Register"
    And the file "repo/CLAUDE.md" should contain ".claude/skills/replacing-a-client.md"

  @replacing_a_client_default
  Scenario: The default repository lists only the middleware, token validation and HTTP client seams
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "## Authenticated route group middleware"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "internal/infra/dependency/server/router.go"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "## Token validation"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "GetAuthentication() adapter.Middleware"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "## Outbound HTTP client"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "GetHttpClient() httpClient.Client"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "SetHttpClient"
    And the file "repo/.claude/skills/replacing-a-client.md" should not contain "## Database"
    And the file "repo/.claude/skills/replacing-a-client.md" should not contain "## Cache"
    And the file "repo/.claude/skills/replacing-a-client.md" should not contain "## Queue client"
    And the file "repo/.claude/skills/replacing-a-client.md" should not contain "## Broker"
    And the file "repo/.claude/skills/replacing-a-client.md" should not contain "## Tracer provider"

  @replacing_a_client_auth_none
  Scenario: Without authentication there is no token validation section but the middleware seam stays
    When I run initializr with args "new go --name orders --module github.com/acme/orders --auth none --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "## Authenticated route group middleware"
    And the file "repo/.claude/skills/replacing-a-client.md" should not contain "## Token validation"

  @replacing_a_client_native
  Scenario Outline: With --auth <auth> the skill explains the framework-native seam and how to bring your own authentication
    When I run initializr with args "new go --name orders --module github.com/acme/orders --auth <auth> --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "## Framework-native middleware and engine setup"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "internal/infra/dependency/server/http_native.go"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "GetNativeHttp() router.NativeHttp"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "SetNativeHttp"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "--auth none"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "GetScopeValidator"
    And the file "repo/.claude/skills/replacing-a-client.md" should not contain "Add your platform's middleware"

    Examples:
      | auth |
      | jwt  |
      | none |

  @replacing_a_client_kinds
  Scenario Outline: Selecting <with> adds the <section> section naming <symbol>
    When I run initializr with args "new go --name orders --module github.com/acme/orders <with> --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "<section>"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "<file>"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "<symbol>"
    And the file "repo/.claude/skills/replacing-a-client.md" should contain "<hook>"

    Examples:
      | with                                      | section                | file                                                    | symbol                                   | hook                            |
      | --with mysql:orders,mysql:catalog         | ## Database — orders   | internal/infra/dependency/database/orders_db.go         | GetOrdersDb() *gorm.DB                   | SetOrdersDb                     |
      | --with mysql:orders,mysql:catalog         | ## Database — catalog  | internal/infra/dependency/database/catalog_db.go        | GetCatalogDb() *gorm.DB                  | SetCatalogDb                    |
      | --with postgres                           | ## Database — main     | internal/infra/dependency/database/main_db.go           | GetMainDb() *gorm.DB                     | SetMainDb                       |
      | --with redis                              | ## Cache               | internal/infra/dependency/database/redis.go             | GetRedis() redis.UniversalClient         | SetRedis                        |
      | --with sqs                                | ## Queue client        | internal/infra/dependency/database/sqs.go               | GetSqs() aws.SqsApi                      | SetSqs                          |
      | --with rabbitmq                           | ## Broker              | internal/infra/dependency/database/rabbitmq.go          | GetRabbitmq() rabbitmq.Connection        | SetRabbitmqItemEventsPublisher  |
      | --entrypoint api,worker --with rabbitmq   | ## Broker              | internal/infra/dependency/messaging/item_commands.go    | GetItemCommandsConsumer()                | SetItemCommandsConsumer         |
      | --with otel                               | ## Tracer provider     | internal/infra/dependency/telemetry/tracer_provider.go  | GetTracerProvider() trace.TracerProvider | SetTracerProvider               |
      | --with s3                                 | ## Object storage      | internal/infra/dependency/database/s3.go                | GetS3() aws.S3Clients                    | SetS3                           |

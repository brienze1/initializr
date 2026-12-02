#language: en
#utf-8

@all @lifecycle
Feature: Generated services shut down gracefully through one shutdown registry

  @lifecycle_default
  Scenario: The default API stops intake on a signal, waits within a timeout, then closes what it opened
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/pkg/lifecycle/lifecycle.go" should contain "func NewRegistry() Registry"
    And the file "out/pkg/lifecycle/lifecycle.go" should contain "Register(name string, closer Closer)"
    And the file "out/pkg/lifecycle/lifecycle.go" should contain "Shutdown(ctx context.Context) error"
    And the file "out/internal/infra/dependency/lifecycle/registry.go" should contain "func GetRegistry()"
    And the file "out/internal/infra/dependency/lifecycle/registry.go" should contain "NewRegistry()"
    And the file "out/internal/infra/dependency/lifecycle/registry.go" should not contain "func SetRegistry"
    And the file "out/cmd/server/main.go" should contain "signal.NotifyContext"
    And the file "out/cmd/server/main.go" should contain "syscall.SIGTERM"
    And the file "out/cmd/server/main.go" should contain "application.Start(ctx)"
    And the file "out/internal/infra/application.go" should contain "func Start(ctx context.Context) error"
    And the file "out/internal/infra/application.go" should contain "app.ShutdownWithContext)"
    And the file "out/internal/infra/application.go" should contain "GetRegistry().Shutdown("
    And the file "out/internal/infra/application.go" should contain "ShutdownTimeout"
    And the file "out/internal/infra/properties/properties.go" should contain "SHUTDOWN_TIMEOUT"
    And the file "out/internal/infra/properties/properties.go" should contain "ShutdownTimeout"
    And the file "out/.env.example" should contain "SHUTDOWN_TIMEOUT=10s"
    And the file "out/README.md" should contain "SHUTDOWN_TIMEOUT"
    And the file "out/internal/infra/dependency/http/client.go" should contain "GetRegistry().Register("
    And the file "out/internal/infra/dependency/http/client.go" should contain "http client"
    And the file "out/pkg/http/client.go" should contain "CloseIdleConnections()"
    And the file "out/test/unit/pkg/lifecycle_test.go" should exist
    And the file "out/test/integration/steps/step_definitions_test.go" should contain "application.Start(context.Background())"
    And the file "out/internal/infra/dependency/database/memory_store.go" should not contain "GetRegistry"

  @lifecycle_gin
  Scenario: A gin API stops its standard library server through the same registry
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server gin --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/application.go" should contain "func Start(ctx context.Context) error"
    And the file "out/internal/infra/application.go" should contain "httpServer.Shutdown)"
    And the file "out/internal/infra/application.go" should contain "http.ErrServerClosed"
    And the file "out/internal/infra/application.go" should contain "GetRegistry().Shutdown("
    And the file "out/internal/infra/application.go" should not contain "ShutdownWithContext"
    And the file "out/cmd/server/main.go" should contain "signal.NotifyContext"

  @lifecycle_named_dbs
  Scenario: Every named database instance registers the close of its own pool
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with mysql:orders,mysql:catalog --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/database/orders_db.go" should contain "GetRegistry().Register("
    And the file "out/internal/infra/dependency/database/orders_db.go" should contain "orders database"
    And the file "out/internal/infra/dependency/database/orders_db.go" should contain "sqlDb.Close()"
    And the file "out/internal/infra/dependency/database/catalog_db.go" should contain "GetRegistry().Register("
    And the file "out/internal/infra/dependency/database/catalog_db.go" should contain "catalog database"
    And the file "out/internal/infra/dependency/database/catalog_db.go" should not contain "orders database"

  @lifecycle_postgres
  Scenario: An unnamed postgres instance registers the close of the main pool
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/database/main_db.go" should contain "GetRegistry().Register("
    And the file "out/internal/infra/dependency/database/main_db.go" should contain "main database"
    And the file "out/internal/infra/dependency/database/main_db.go" should contain "sqlDb.Close()"

  @lifecycle_clients
  Scenario: The cache, queue and outbound HTTP getters register their closers where they build the client
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with redis,sqs,http-client --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/database/redis.go" should contain "GetRegistry().Register("
    And the file "out/internal/infra/dependency/database/redis.go" should contain "client.Close()"
    And the file "out/internal/infra/dependency/database/sqs.go" should contain "GetRegistry().Register("
    And the file "out/internal/infra/dependency/database/sqs.go" should contain "config.WithHTTPClient"
    And the file "out/internal/infra/dependency/database/sqs.go" should contain "transport.CloseIdleConnections()"
    And the file "out/internal/infra/dependency/http/client.go" should contain "GetRegistry().Register("
    And the file "out/internal/infra/dependency/http/client.go" should contain "client.CloseIdleConnections()"

  @lifecycle_auth_none
  Scenario: Without jwt or http-client there is no HTTP client to close, but the server still registers
    When I run initializr with args "new go --name orders --module github.com/acme/orders --auth none --dir out -o json"
    Then the exit code should be 0
    And the path "out/internal/infra/dependency/http/client.go" should not exist
    And the file "out/internal/infra/application.go" should contain "app.ShutdownWithContext)"
    And the file "out/pkg/lifecycle/lifecycle.go" should exist

  @lifecycle_skills
  Scenario: The skills tell a team replacing a getter to keep registering its closer
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/dependency-injection.md" should contain "GetRegistry().Register("
    And the file "out/.claude/skills/dependency-injection.md" should contain "Shutdown"
    And the file "out/.claude/skills/pkg-lifecycle.md" should contain "Shutdown(ctx context.Context) error"
    And the file "out/.claude/skills/pkg-lifecycle.md" should contain "GetRegistry()"
    And the file "out/.claude/skills/pkg-http.md" should contain "CloseIdleConnections"
    And the file "out/CLAUDE.md" should contain "pkg-lifecycle.md"
    And the file "{{repo}}/.claude/skills/pkg-lifecycle.md" should exist

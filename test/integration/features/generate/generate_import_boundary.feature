#language: en
#utf-8

@all @agent @import_boundary
Feature: Generated repositories enforce their import boundaries

  @import_boundary_allowlist
  Scenario: The default allowlist holds only what the default inner layers import
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/import-allowlist.txt" should contain "integration github.com/google/uuid"
    And the file "repo/import-allowlist.txt" should contain "integration github.com/go-playground/validator/v10"
    And the file "repo/import-allowlist.txt" should contain "integration github.com/lestrrat-go/jwx/v2"
    And the file "repo/import-allowlist.txt" should not contain "gorm.io/gorm"
    And the file "repo/import-allowlist.txt" should not contain "go.opentelemetry.io/otel"
    And the file "repo/import-allowlist.txt" should not contain "domain "
    And the file "repo/import-allowlist.txt" should not contain "application "
    And the file "repo/scripts/check-imports.awk" should exist
    And the file "repo/Makefile" should contain "check-imports:"
    And the file "repo/Makefile" should contain "$(MAKE) check-imports"

  @import_boundary_allowlist
  Scenario Outline: The allowlist follows the selection (<args>)
    When I run initializr with args "new go --name orders --module github.com/acme/orders <args> --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/import-allowlist.txt" <presence> "<line>"

    Examples:
      | args                   | presence           | line                                         |
      | --auth none            | should not contain | github.com/lestrrat-go/jwx                   |
      | --with postgres        | should contain     | integration gorm.io/gorm                     |
      | --with mysql:a,mysql:b | should contain     | integration gorm.io/gorm                     |
      | --with otel,sqs        | should contain     | integration go.opentelemetry.io/otel         |
      | --with otel,rabbitmq   | should contain     | integration go.opentelemetry.io/otel         |
      | --with otel            | should not contain | go.opentelemetry.io/otel                     |
      | --with redis           | should not contain | github.com/redis                             |

  @import_boundary_violation @gate_full
  Scenario Outline: make check-imports fails when <case>
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    When I run "make check-imports" in "repo"
    Then the exit code should be 0
    And the stdout should contain "Import boundaries respected."
    Given the file "repo/<file>" exists with content
      """
      package boundary

      <import>
      """
    When I run "make check-imports" in "repo"
    Then the exit code should be 2
    And the stdout should contain "<message>"
    And the stdout should contain "Import boundary violations found"

    Examples:
      | case | file | import | message |
      | domain imports a third-party module | internal/domain/boundary/boundary.go | import _ "github.com/google/uuid" | internal/domain/boundary imports github.com/google/uuid |
      | domain imports the application layer | internal/domain/boundary/boundary.go | import _ "github.com/acme/orders/internal/application/adapter" | internal/domain/boundary imports github.com/acme/orders/internal/application/adapter |
      | application imports a third-party module | internal/application/boundary/boundary.go | import _ "github.com/google/uuid" | internal/application/boundary imports github.com/google/uuid |
      | application imports the integration layer | internal/application/boundary/boundary.go | import _ "github.com/acme/orders/internal/integration/adapter" | internal/application/boundary imports github.com/acme/orders/internal/integration/adapter |
      | integration imports the infrastructure | internal/integration/boundary/boundary.go | import _ "github.com/acme/orders/internal/infra/dependency/lifecycle" | internal/integration/boundary imports github.com/acme/orders/internal/infra/dependency/lifecycle |
      | a helper package imports internal code | pkg/boundary/boundary.go | import _ "github.com/acme/orders/internal/domain/entity" | pkg/boundary imports github.com/acme/orders/internal/domain/entity |
      | a helper package imports another helper package | pkg/boundary/boundary.go | import _ "github.com/acme/orders/pkg/errs" | pkg/boundary imports github.com/acme/orders/pkg/errs |

  @import_boundary_extension @gate_full
  Scenario: Allowlisting a module for the integration layer is the conscious way to import it
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    Given the file "repo/internal/integration/boundary/boundary.go" exists with content
      """
      package boundary

      import _ "github.com/gofiber/fiber/v2"
      """
    When I run "make check-imports" in "repo"
    Then the exit code should be 2
    And the stdout should contain "internal/integration/boundary imports github.com/gofiber/fiber/v2"
    When I append "integration github.com/gofiber/fiber/v2" to the file "repo/import-allowlist.txt"
    And I run "make check-imports" in "repo"
    Then the exit code should be 0
    And the stdout should contain "Import boundaries respected."

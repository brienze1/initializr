#language: en
#utf-8

@all @agent @single_use
Feature: Generated repositories teach and ship the single-use function rule

  @single_use_check_shipped
  Scenario Outline: Every repository ships the single-use check unchanged from its template (<with>)
    When I run initializr with args "new go --name orders --module github.com/acme/orders <with> --dir out -o json"
    Then the exit code should be 0
    And the file "out/test/unit/architecture/single_use_test.go" should exist
    And the file "out/test/unit/architecture/single_use_test.go" should contain "package architecture_test"
    And the file "out/test/unit/architecture/single_use_test.go" should contain "func TestSingleUse(t *testing.T)"
    And the file "out/test/unit/architecture/single_use_test.go" should contain "func TestSingleUseDetector(t *testing.T)"
    And the file "out/test/unit/architecture/single_use_test.go" should contain "is called from one place; write it inline (architecture.md principle 12)"
    Given I save the content of the file "{{repo}}/templates/go/base/test/unit/architecture/single_use_test.go.tmpl" as "check"
    Then the file "out/test/unit/architecture/single_use_test.go" should have the saved content "check"

    Examples:
      | with                                                                   |
      | --entrypoint api                                                       |
      | --server gin --entrypoint api,worker --with otel,mysql,rabbitmq,email  |
      | --runtime lambda --entrypoint api,worker --with postgres,sqs           |

  @single_use_check_scope_guard
  Scenario: An api-only repository gets the check and nothing from the blocks it did not select
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api --auth none --dir out -o json"
    Then the exit code should be 0
    And the file "out/test/unit/architecture/single_use_test.go" should exist
    And the path "out/pkg/rabbitmq" should not exist
    And the path "out/internal/infra/server/lambda" should not exist
    And the path "out/internal/infra/server/worker" should not exist
    And the path "out/internal/integration/sender" should not exist

  @single_use_skills
  Scenario Outline: The skills of a <server> repository state the rule for functions and route handlers
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/architecture.md" should contain "A function or method called from exactly one place is written inline at its caller"
    And the file "out/.claude/skills/architecture.md" should contain "recover()"
    And the file "out/.claude/skills/architecture.md" should contain "registration list"
    And the file "out/.claude/skills/architecture.md" should contain "three or more levels"
    And the file "out/.claude/skills/architecture.md" should contain "test/unit/architecture/single_use_test.go"
    And the file "out/.claude/skills/rest-router.md" should contain "Route handlers are inline closures"
    And the file "out/.claude/skills/rest-router.md" should contain "architecture principle 12"
    And the file "out/.claude/skills/rest-router.md" should contain "getItem"
    And the file "out/.claude/skills/rest-router.md" should not contain "Handlers are named methods"
    And the file "out/.claude/skills/rest-router.md" should not contain "one named handler method per route"
    And no file under "out/.claude/skills" should match "Handle\([a-z]+\.[a-z]+\)|func \(i \*item\) (create|list|get|update|delete)\(|func \(h \*health\) check\("
    And the file "out/.claude/skills/controllers.md" should contain "called from exactly one place is written inline at its caller"
    And the file "out/.claude/skills/services.md" should contain "called from exactly one place is written inline at its caller"
    And the file "out/.claude/skills/webservices.md" should contain "called from exactly one place is written inline at its caller"
    And the file "out/.claude/skills/properties.md" should contain "called from exactly one place is written inline at its caller"

    Examples:
      | server |
      | fiber  |
      | gin    |

  @single_use_docs
  Scenario: The unit-testing docs, the CLAUDE.md and the refactor command name the shipped check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/unit-testing.md" should contain "test/unit/architecture/single_use_test.go"
    And the file "out/.claude/skills/bdd-testing.md" should contain "single-use check"
    And the file "out/CLAUDE.md" should contain "single-use check"
    And the file "out/.claude/commands/refactor-diff.md" should contain "called from exactly one place"
    And the file "out/.claude/commands/refactor-diff.md" should contain "single_use_test.go"

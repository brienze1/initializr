#language: en
#utf-8

@all @workspace @business_logic_rules
Feature: Shipped skills keep business logic out of persistence

  @business_logic_persistence_skill
  Scenario: The persistence skill names every shape of misplaced business logic and the generic alternative
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/persistence.md" should contain "Business logic hides in persistence in five shapes"
    And the file "out/.claude/skills/persistence.md" should contain "BAD 5"
    And the file "out/.claude/skills/persistence.md" should contain "The entity changes itself."
    And the file "out/.claude/skills/persistence.md" should contain "Atomic changes lock, then save."
    And the file "out/.claude/skills/persistence.md" should contain "UpdateAll"
    And the file "out/.claude/skills/persistence.md" should contain "No operation vocabulary below the domain."
    And the file "out/.claude/skills/persistence.md" should contain "never after the business event"
    And the file "out/.claude/skills/persistence.md" should contain "### Rule 13: Queries and Log Fields Are Written Inline"
    And the file "out/.claude/skills/persistence.md" should contain "not even when the same condition appears in several methods"
    And the file "out/.claude/skills/persistence.md" should contain "cache key prefixes"
    And the file "out/.claude/skills/persistence.md" should contain "Every write receives entities and stores them"
    And the file "out/.claude/skills/persistence.md" should not contain "Reusable conditions are builder scopes"
    And the file "out/.claude/skills/persistence.md" should not contain "Scopes("
    And the file "out/.claude/skills/persistence.md" should not contain "cacheKey :="

  @business_logic_models_skill
  Scenario: The SQL models skill drops scopes and documents transactions, locking reads and client-free timestamps
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres --dir sql -o json"
    Then the exit code should be 0
    And the file "sql/.claude/skills/models.md" should contain "autoUpdateTime:false"
    And the file "sql/.claude/skills/models.md" should contain "clause.Locking"
    And the file "sql/.claude/skills/models.md" should contain "InTransaction"
    And the file "sql/.claude/skills/models.md" should not contain "Scopes("
    And the file "sql/.claude/skills/models.md" should not contain "ActiveScope"
    And the file "sql/.claude/skills/models.md" should not contain "reusable query conditions"

  @business_logic_scope_guard
  Scenario: A repository without a database ships no client-specific transaction guidance
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the path "out/.claude/skills/models.md" should not exist
    And the file "out/.claude/skills/persistence.md" should not contain "clause.Locking"

  @business_logic_entities_skill
  Scenario: The entities skill makes entities own their changes, criteria and atomic decisions
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/entities.md" should contain "**State changes**"
    And the file "out/.claude/skills/entities.md" should contain "**Business criteria**"
    And the file "out/.claude/skills/entities.md" should contain "**Atomic decisions**"
    And the file "out/.claude/skills/entities.md" should contain "An entity is anemic when **any layer**"
    And the file "out/.claude/skills/entities.md" should contain "no layer ever transitions, classifies or filters"

  @business_logic_logger_skill
  Scenario: The logger skill forbids variables built only to be logged
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/pkg-logger.md" should contain "**Field maps are written inline in the call**"

  @business_logic_architecture_skill
  Scenario: The architecture skill states the inline-names and legacy-port principles
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/architecture.md" should contain "### 12. Every Line Earns Its Place — Inline Single-Use Names"
    And the file "out/.claude/skills/architecture.md" should contain "### 13. Port Behaviour, Never Copy Legacy Code"

  @business_logic_refactor_diff
  Scenario Outline: The shipped refactor-diff command runs the mandatory cross-layer check <check>
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/commands/refactor-diff.md" should contain "Cross-layer pass (mandatory"
    And the file "out/.claude/commands/refactor-diff.md" should contain "even when it finds nothing"
    And the file "out/.claude/commands/refactor-diff.md" should contain "<check>"

    Examples:
      | check                 |
      | **Writes**            |
      | **Criteria**          |
      | **Transactions**      |
      | **Thin entities**     |
      | **Inline**            |
      | **Legacy shapes**     |

  @business_logic_refactor_diff_repo
  Scenario Outline: initializr's own refactor-diff command runs the same cross-layer check <check>
    Then the file "{{repo}}/.claude/commands/refactor-diff.md" should contain "Cross-layer pass (mandatory"
    And the file "{{repo}}/.claude/commands/refactor-diff.md" should contain "even when it finds nothing"
    And the file "{{repo}}/.claude/commands/refactor-diff.md" should contain "<check>"

    Examples:
      | check                 |
      | **Writes**            |
      | **Criteria**          |
      | **Transactions**      |
      | **Thin entities**     |
      | **Inline**            |
      | **Legacy shapes**     |

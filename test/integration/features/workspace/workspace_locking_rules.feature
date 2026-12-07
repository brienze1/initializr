#language: en
#utf-8

@all @workspace @locking_rules
Feature: Shipped skills carry the row-locking rule

  @locking_persistence_skill
  Scenario: The persistence skill states one lock port, lock first and rows by primary key or exact index
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/persistence.md" should contain "### Rule 14: Locking"
    And the file "out/.claude/skills/persistence.md" should contain "**One lock port.**"
    And the file "out/.claude/skills/persistence.md" should contain "internal/integration/persistence/lock.go"
    And the file "out/.claude/skills/persistence.md" should contain "usecase.Lock"
    And the file "out/.claude/skills/persistence.md" should contain "**Lock first.**"
    And the file "out/.claude/skills/persistence.md" should contain "never a method value or named function"
    And the file "out/.claude/skills/persistence.md" should contain "**Rows known only by criteria.**"
    And the file "out/.claude/skills/persistence.md" should contain "**Lock only where a second writer can really race.**"
    And the file "out/.claude/skills/persistence.md" should contain "takes no lock and needs no transaction"
    And the file "out/.claude/skills/persistence.md" should contain "**Rows, never tables.**"
    And the file "out/.claude/skills/persistence.md" should contain "always exclusive, never a shared lock"
    And the file "out/.claude/skills/persistence.md" should contain "EXPLAIN"
    And the file "out/.claude/skills/persistence.md" should contain "**Locks never cross a service boundary.**"
    And the file "out/.claude/skills/persistence.md" should contain "**BDD cannot prove locks.**"
    And the file "out/.claude/skills/persistence.md" should contain "test/unit/application/lock_first_test.go"
    And the file "out/.claude/skills/persistence.md" should contain "is not a row lock"
    And the file "out/.claude/skills/persistence.md" should contain "s.lock.Orders(ctx, id)"
    And the file "out/.claude/skills/persistence.md" should contain "Every lock is in lock.go"
    And the file "out/.claude/skills/persistence.md" should contain "Atomic changes lock, then save."
    And the file "out/.claude/skills/persistence.md" should not contain "reads with"
    And the file "out/.claude/skills/persistence.md" should not contain "FindAll…ForUpdate"
    And the file "out/.claude/skills/persistence.md" should not contain "s.findOrder.FindByIdForUpdate"

  @locking_scope_guard
  Scenario: A repository without a database names no client locking clause
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the path "out/.claude/skills/models.md" should not exist
    And the file "out/.claude/skills/persistence.md" should not contain "clause.Locking"

  @locking_models_skill
  Scenario Outline: The <db> models skill builds the row lock in lock.go and points to the database's locking skill
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with <db> --dir <dir> -o json"
    Then the exit code should be 0
    And the file "<dir>/.claude/skills/models.md" should contain "### Transactions and row locks"
    And the file "<dir>/.claude/skills/models.md" should contain "**The row lock**"
    And the file "<dir>/.claude/skills/models.md" should contain "the only file that calls"
    And the file "<dir>/.claude/skills/models.md" should contain "clause.Locking"
    And the file "<dir>/.claude/skills/models.md" should contain "locking-<database>.md"
    And the file "<dir>/.claude/skills/models.md" should contain "InTransaction"
    And the file "<dir>/.claude/skills/models.md" should contain "func conn(ctx context.Context, db *gorm.DB) *gorm.DB"
    And the file "<dir>/.claude/skills/models.md" should contain the text
      """
      clause.Locking{Strength: "UPDATE"}
      """
    And the file "<dir>/.claude/skills/models.md" should not contain "ForUpdate"
    And the file "<dir>/.claude/skills/models.md" should not contain "### Transactions and locking reads"
    And the file "<dir>/.claude/skills/models.md" should not contain "reads with"

    Examples:
      | db       | dir |
      | postgres | pg  |
      | mysql    | my  |

  @locking_dialect_skill
  Scenario Outline: A <db> repository ships only its own locking skill with the missed-insert remedy
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with <db> --dir <dir> -o json"
    Then the exit code should be 0
    And the file "<dir>/.claude/skills/locking-<db>.md" should contain "<isolation>"
    And the file "<dir>/.claude/skills/locking-<db>.md" should contain "<remedy>"
    And the file "<dir>/.claude/skills/locking-<db>.md" should contain "Rule 14"
    And the path "<dir>/.claude/skills/locking-<other>.md" should not exist
    And the file "<dir>/CLAUDE.md" should contain ".claude/skills/locking-<db>.md"

    Examples:
      | db       | dir | other    | isolation       | remedy                    |
      | mysql    | my  | postgres | REPEATABLE READ | gap lock blocks           |
      | postgres | pg  | mysql    | READ COMMITTED  | lock a parent row         |

  @locking_dialect_scope_guard
  Scenario: A repository without a database ships no locking skill
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the path "out/.claude/skills/locking-mysql.md" should not exist
    And the path "out/.claude/skills/locking-postgres.md" should not exist

  @locking_entities_skill
  Scenario: The entities skill runs atomic decisions on rows locked through the Lock port
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/entities.md" should contain "rows it locked through the"
    And the file "out/.claude/skills/entities.md" should contain "**Atomic decisions**"
    And the file "out/.claude/skills/entities.md" should not contain "it loaded"

  @locking_comments_skill
  Scenario: The comments skill allows the Lock port method doc comment
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/comments.md" should contain "port method: one line naming its competing writer"

  @locking_unit_testing_skill
  Scenario: The unit-testing skill and the repository docs allow the shipped lock-first check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/unit-testing.md" should contain "### Rule 1: Scope — Domain, pkg/ and the Lock-First Check"
    And the file "out/.claude/skills/unit-testing.md" should contain "lock_first_test.go"
    And the file "out/.claude/skills/unit-testing.md" should contain "never add another test under"
    And the file "out/.claude/skills/bdd-testing.md" should contain "pkg/ helpers and the shipped lock-first check"
    And the file "out/CLAUDE.md" should contain "pkg/ helpers and the lock-first check"
    And the file "out/README.md" should contain "pkg/ helpers and the lock-first check"

  @locking_refactor_diff
  Scenario Outline: The shipped refactor-diff command checks locks across layers and keeps check <check>
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/commands/refactor-diff.md" should contain "<check>"
    And the file "out/.claude/commands/refactor-diff.md" should contain "**Locks**"
    And the file "out/.claude/commands/refactor-diff.md" should contain "locks through the"
    And the file "out/.claude/commands/refactor-diff.md" should contain "each of the eight Step 5 checks"
    And the file "out/.claude/commands/refactor-diff.md" should not contain "each of the six Step 5 checks"
    And the file "out/.claude/commands/refactor-diff.md" should not contain "service locks with"

    Examples:
      | check             |
      | **Writes**        |
      | **Criteria**      |
      | **Transactions**  |
      | **Thin entities** |
      | **Inline**        |
      | **Legacy shapes** |

  @locking_refactor_diff_repo
  Scenario Outline: initializr's own refactor-diff command checks locks across layers and keeps check <check>
    Then the file "{{repo}}/.claude/commands/refactor-diff.md" should contain "<check>"
    And the file "{{repo}}/.claude/commands/refactor-diff.md" should contain "**Locks**"
    And the file "{{repo}}/.claude/commands/refactor-diff.md" should contain "locks through the"
    And the file "{{repo}}/.claude/commands/refactor-diff.md" should contain "each of the eight Step 5 checks"
    And the file "{{repo}}/.claude/commands/refactor-diff.md" should not contain "each of the six Step 5 checks"
    And the file "{{repo}}/.claude/commands/refactor-diff.md" should not contain "service locks with"

    Examples:
      | check             |
      | **Writes**        |
      | **Criteria**      |
      | **Transactions**  |
      | **Thin entities** |
      | **Inline**        |
      | **Legacy shapes** |

  @locking_check_shipped
  Scenario Outline: A repository generated with <args> ships the vendor-neutral lock-first check
    When I run initializr with args "new go --name orders --module github.com/acme/orders <args> --dir out -o json"
    Then the exit code should be 0
    And the file "out/test/unit/application/lock_first_test.go" should exist
    And the file "out/test/unit/application/lock_first_test.go" should contain "package application_test"
    And the file "out/test/unit/application/lock_first_test.go" should contain "func TestLockFirstDetector("
    And the file "out/test/unit/application/lock_first_test.go" should not contain "gorm"
    And the file "out/test/unit/application/lock_first_test.go" should not contain "clause.Locking"

    Examples:
      | args                                     |
      | --entrypoint api                         |
      | --with postgres                          |
      | --entrypoint api,worker --with rabbitmq  |

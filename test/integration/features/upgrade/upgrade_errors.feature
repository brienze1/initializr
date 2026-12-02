#language: en
#utf-8

@all @upgrade_all @upgrade_errors
Feature: Upgrade fails with structured errors on repositories it cannot handle

  @upgrade_errors_no_manifest
  Scenario Outline: <case> has no initializr manifest
    Given an empty directory "empty"
    And the file "plain.txt" exists with content
      """
      not a repository
      """
    When I run initializr with args "upgrade --dir <dir> -o json"
    Then the exit code should be 2
    And the stdout should be empty
    And the stderr JSON field "schemaVersion" should be "1"
    And the stderr JSON field "command" should be "upgrade"
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.code" should be "INIT-21400"
    And the stderr JSON field "error.field" should be "dir"

    Examples:
      | case                | dir       |
      | an empty directory  | empty     |
      | a missing directory | missing   |
      | a file              | plain.txt |

  @upgrade_errors_invalid_manifest
  Scenario Outline: A manifest that is <case> is rejected
    Given the file "repo/.initializr.json" exists with content
      """
      <content>
      """
    When I run initializr with args "upgrade --dir repo -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.code" should be "<code>"
    And the stderr JSON field "error.field" should be "manifest"

    Examples:
      | case                         | content                                    | code       |
      | not JSON                     | {                                          | INIT-22400 |
      | of an unsupported schema     | {"schemaVersion": "9", "language": "go"}   | INIT-23400 |
      | missing its schema version   | {"language": "go"}                         | INIT-23400 |

  @upgrade_errors_selection
  Scenario Outline: A recorded selection the installed catalog rejects fails like new does (<case>)
    Given I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    And the exit code should be 0
    And I save the content of the file "out/.claude/skills/services.md" as "services"
    And I replace in the file "out/.initializr.json"
      | from   | to   |
      | <from> | <to> |
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 2
    And the stderr JSON field "command" should be "upgrade"
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.code" should be "INIT-01400"
    And the stderr JSON field "error.field" should be "<field>"
    And the file "out/.claude/skills/services.md" should have the saved content "services"

    Examples:
      | case                 | from                    | to                        | field      |
      | an unknown block     | "entrypoint": "api"     | "entrypoint": "nope"      | entrypoint |
      | a planned block      | "integrations": []      | "integrations": ["grpc"]  | with       |
      | an option value gone | "server": "fiber"       | "server": "tomcat"        | server     |
      | an invalid name      | "name": "orders"        | "name": "Orders"          | name       |
      | an invalid module    | "module": "github.com/acme/orders" | "module": "github.com//orders" | module |

  @upgrade_errors_text
  Scenario: Text mode prints the error code on stderr
    Given an empty directory "empty"
    When I run initializr with args "upgrade --dir empty"
    Then the exit code should be 2
    And the stdout should be empty
    And the stderr should contain "error [INIT-21400]"
    And the stderr should contain "(field: dir)"

  @upgrade_errors_write_failure
  Scenario: A managed file that cannot be written fails as a filesystem error
    Given I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    And the exit code should be 0
    And I delete the path "out/.claude/commands/spec-task.md"
    And the directory "out/.claude/commands" is read-only
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 4
    And the stderr JSON field "error.class" should be "filesystem"
    And the stderr JSON field "error.code" should be "INIT-03507"

  @upgrade_errors_remove_failure
  Scenario: A retired file that cannot be removed fails as a filesystem error naming it
    Given I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    And the exit code should be 0
    And the file "out/.claude/skills/retired/old.md" exists with content
      """
      retired
      """
    And I save the sha256 of the file "out/.claude/skills/retired/old.md" as "retired"
    And I replace in the file "out/.initializr.json"
      | from          | to                                                                |
      | "managed": {  | "managed": {".claude/skills/retired/old.md": "{{saved.retired}}", |
    And the directory "out/.claude/skills/retired" is read-only
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 4
    And the stderr JSON field "error.class" should be "filesystem"
    And the stderr JSON field "error.code" should be "INIT-23507"
    And the stderr JSON field "error.message" should exist
    And the file "out/.claude/skills/retired/old.md" should exist

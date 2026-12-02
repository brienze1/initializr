#language: en
#utf-8

@all @agent @mcp @mcp_errors
Feature: Invalid MCP tool calls return the CLI error contract

  @mcp_errors_missing
  Scenario: Every missing required field is reported at once
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "dir": "{{root}}/out"}
      """
    Then the response JSON field "result.isError" should be "true"
    And the response JSON field "result.structuredContent.schemaVersion" should be "1"
    And the response JSON field "result.structuredContent.command" should be "new"
    And the response JSON field "result.structuredContent.error.class" should be "invalid_input"
    And the response JSON field "result.structuredContent.error.code" should be "INIT-02400"
    And the response JSON array "result.structuredContent.error.details" should have 2 items
    And the response JSON array "result.structuredContent.error.details" should contain an item where "field" is "name" and "message" is "required"
    And the response JSON array "result.structuredContent.error.details" should contain an item where "field" is "module" and "message" is "required"
    And the response JSON field "result.content.0.text" should hold the JSON of the field "result.structuredContent"
    And the path "out" should not exist

  @mcp_errors_missing
  Scenario: A missing language is invalid input on the language field
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out"}
      """
    Then the response JSON field "result.isError" should be "true"
    And the response JSON field "result.structuredContent.error.field" should be "language"
    And the path "out" should not exist

  @mcp_errors_missing
  Scenario: A call without arguments reports every required field
    Given I start the MCP server
    When I call the MCP tool "new"
    Then the response JSON field "result.isError" should be "true"
    And the response JSON field "result.structuredContent.error.class" should be "invalid_input"
    And the response JSON array "result.structuredContent.error.details" should have 3 items

  @mcp_errors_invalid_input
  Scenario Outline: <case> is rejected exactly like the CLI rejects it
    Given I run initializr with args "new go --name orders --module github.com/acme/orders --dir out <flags> -o json"
    And I save the stderr JSON field "error.code" as "code"
    And I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out", <arguments>}
      """
    Then the response JSON field "result.isError" should be "true"
    And the response JSON field "result.structuredContent.error.class" should be "invalid_input"
    And the response JSON field "result.structuredContent.error.field" should be "<field>"
    And the response JSON field "result.structuredContent.error.code" should equal the saved "code"
    And the path "out" should not exist

    Examples:
      | case                         | flags                         | arguments                          | field      |
      | a planned block              | --with grpc                   | "with": ["grpc"]                   | with       |
      | an unknown block             | --with mongo                  | "with": ["mongo"]                  | with       |
      | an integration as entrypoint | --entrypoint redis            | "entrypoint": "redis"              | entrypoint |
      | an unknown server            | --server echo                 | "options": {"server": "echo"}      | server     |
      | an unknown auth              | --auth basic                  | "options": {"auth": "basic"}       | auth       |
      | a name ending in a dash      | --name orders-                | "name": "orders-"                  | name       |
      | a malformed module path      | --module github.com//orders   | "module": "github.com//orders"     | module     |

  @mcp_errors_conflict
  Scenario: A non-empty target without force is a target conflict
    Given the file "existing/notes.txt" exists with content
      """
      keep me
      """
    And I save the content of the file "existing/notes.txt" as "notes"
    And I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/existing"}
      """
    Then the response JSON field "result.isError" should be "true"
    And the response JSON field "result.structuredContent.error.class" should be "target_conflict"
    And the file "existing/notes.txt" should have the saved content "notes"
    And the path "existing/go.mod" should not exist

  @mcp_errors_unknown_argument
  Scenario Outline: <case> is invalid input with the unknown-flag code
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out", <arguments>}
      """
    Then the response JSON field "result.isError" should be "true"
    And the response JSON field "result.structuredContent.command" should be "new"
    And the response JSON field "result.structuredContent.error.class" should be "invalid_input"
    And the response JSON field "result.structuredContent.error.code" should be "INIT-05400"
    And the path "out" should not exist

    Examples:
      | case                  | arguments                |
      | an unknown argument   | "colour": "pink"         |
      | a mistyped with       | "with": "postgres"       |
      | a mistyped dryRun     | "dryRun": "yes"          |

  @mcp_errors_session_survives
  Scenario: The session stays usable after a failed call
    Given I start the MCP server
    And I call the MCP tool "new" with arguments:
      """
      {"language": "go"}
      """
    When I call the MCP tool "catalog"
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.command" should be "catalog"
    When I stop the MCP server
    Then the exit code should be 0

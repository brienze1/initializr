#language: en
#utf-8

@all @agent @mcp @mcp_server
Feature: Serve initializr to AI agents over MCP stdio

  @mcp_server_handshake
  Scenario: The server identifies itself with the build version
    Given I run initializr with args "version -o json"
    And I save the stdout JSON field "result.version" as "version"
    When I start the MCP server
    Then the response JSON field "result.serverInfo.name" should be "initializr"
    And the response JSON field "result.serverInfo.version" should equal the saved "version"
    And the response JSON field "result.capabilities.tools" should exist
    When I stop the MCP server
    Then the exit code should be 0
    And every line of the stdout should be valid JSON

  @mcp_server_tools
  Scenario: The tools mirror the CLI commands
    Given I start the MCP server
    When I list the MCP tools
    Then the response JSON array "result.tools" should have 3 items
    And the response JSON field "result.tools.0.name" should be "catalog"
    And the response JSON field "result.tools.0.description" should exist
    And the response JSON field "result.tools.0.annotations.readOnlyHint" should be "true"
    And the response JSON field "result.tools.0.inputSchema.type" should be "object"
    And the response JSON field "result.tools.1.name" should be "new"
    And the response JSON field "result.tools.1.description" should exist
    And the response JSON field "result.tools.1.inputSchema.type" should be "object"
    And the response JSON field "result.tools.1.inputSchema.required" should not exist
    And the response JSON field "result.tools.1.inputSchema.additionalProperties" should be "false"
    And the response JSON field "result.tools.2.name" should be "upgrade"
    And the response JSON field "result.tools.2.description" should exist
    And the response JSON field "result.tools.2.inputSchema.type" should be "object"
    And the response JSON field "result.tools.2.inputSchema.additionalProperties" should be "false"
    And the response JSON field "result.tools.2.inputSchema.properties.dir.description" should exist

  @mcp_server_tools
  Scenario Outline: The new tool declares the <property> input
    Given I start the MCP server
    When I list the MCP tools
    Then the response JSON field "result.tools.1.inputSchema.properties.<property>.description" should exist
    And the response JSON field "result.tools.1.inputSchema.properties.<property>.<path>" should be "<value>"

    Examples:
      | property   | path                      | value   |
      | language   | type                      | string  |
      | name       | type                      | string  |
      | module     | type                      | string  |
      | dir        | type                      | string  |
      | entrypoint | type                      | string  |
      | with       | items.type                | string  |
      | options    | additionalProperties.type | string  |
      | dryRun     | type                      | boolean |
      | force      | type                      | boolean |
      | git        | type                      | boolean |
      | github     | type                      | string  |
      | visibility | type                      | string  |

  @mcp_server_stdout
  Scenario: Logs go to stderr and stdout carries only protocol messages
    Given the "LOG_LEVEL" env var is set to "DEBUG"
    And I start the MCP server
    When I call the MCP tool "catalog"
    And I stop the MCP server
    Then the exit code should be 0
    And every line of the stdout should be valid JSON
    And the stderr should contain "Started"
    And the stdout should not contain "Started"

  @mcp_server_unknown_tool
  Scenario: An unknown tool is a protocol error and the session survives
    Given I start the MCP server
    When I call the MCP tool "deploy"
    Then the response JSON field "error.code" should exist
    And the response JSON field "result" should not exist
    When I call the MCP tool "catalog"
    Then the response JSON field "result.structuredContent.command" should be "catalog"

  @mcp_server_output_flag
  Scenario: The output flag does not change the protocol output
    Given I start the MCP server with args "-o json"
    When I list the MCP tools
    Then the response JSON array "result.tools" should have 3 items
    When I stop the MCP server
    Then the exit code should be 0
    And every line of the stdout should be valid JSON

  @mcp_server_args
  Scenario: The mcp command takes no positional arguments
    When I run initializr with args "mcp extra -o json"
    Then the exit code should be 2
    And the stdout should be empty
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "command" should be "mcp"
    And the stderr should match "extra.*initializr mcp"

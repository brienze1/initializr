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
    Then the response JSON array "result.tools" should have 2 items
    And the response JSON field "result.tools.0.name" should be "catalog"
    And the response JSON field "result.tools.0.description" should exist
    And the response JSON field "result.tools.0.annotations.readOnlyHint" should be "true"
    And the response JSON field "result.tools.0.inputSchema.type" should be "object"
    And the response JSON field "result.tools.1.name" should be "new"
    And the response JSON field "result.tools.1.description" should exist
    And the response JSON field "result.tools.1.inputSchema.type" should be "object"
    And the response JSON field "result.tools.1.inputSchema.required" should not exist
    And the response JSON field "result.tools.1.inputSchema.additionalProperties" should be "false"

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
      | auth       | type                      | string  |
      | server     | type                      | string  |
      | dbSchema   | type                      | string  |

  @mcp_server_tools @mcp_server_descriptions
  Scenario: The tool descriptions come from the command contracts
    Given I start the MCP server
    When I list the MCP tools
    Then the response JSON field "result.tools.0.description" should be "List the languages, blocks and block options that can be generated. Same result as `initializr catalog -o json`"
    And the response JSON field "result.tools.1.description" should be "Generate a new repository. Same as `initializr new`; errors carry the CLI error contract so the call can be corrected and retried"
    And the response JSON field "result.tools.0.inputSchema.properties" should not exist

  @mcp_server_tools @mcp_server_descriptions
  Scenario Outline: The new tool describes <property> with the same words as the terminal help
    Given I start the MCP server
    When I list the MCP tools
    Then the response JSON field "result.tools.1.inputSchema.properties.<property>.description" should be "<description>"

    Examples:
      | property   | description                                                                                                                          |
      | language   | language to generate, e.g. go (see the catalog)                                                                                      |
      | name       | project name (lowercase letters, digits and dashes)                                                                                  |
      | module     | Go module path, e.g. github.com/acme/orders                                                                                          |
      | dir        | target directory (default ./<name>). Relative paths resolve against the server's working directory, so prefer absolute paths         |
      | entrypoint | entrypoint blocks, comma-separated (default api), e.g. api,worker                                                                    |
      | with       | integration blocks                                                                                                                   |
      | auth       | authentication of the api's authenticated route group: jwt or none (default jwt)                                                     |
      | dbSchema   | who owns each database schema: external or owned, for all instances or per instance (orders=owned,catalog=external); default external |
      | server     | HTTP server of the api entrypoint: fiber or gin (default fiber)                                                                      |
      | dryRun     | list the files without writing anything                                                                                              |
      | force      | generate into a non-empty directory                                                                                                  |
      | git        | initialize a git repository on main with one commit of the generated files                                                           |
      | github     | create the GitHub repository owner/name and push main (implies git; token from GH_TOKEN or GITHUB_TOKEN)                             |
      | visibility | visibility of the GitHub repository: private or public (default private)                                                             |

  @mcp_server_tools @mcp_server_descriptions
  Scenario: The options map keeps its own description
    Given I start the MCP server
    When I list the MCP tools
    Then the response JSON field "result.tools.1.inputSchema.properties.options.description" should exist
    And the response should contain "(see the catalog for each block's options)"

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
    Then the response JSON array "result.tools" should have 2 items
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

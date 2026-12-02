#language: en
#utf-8

@all @agent @mcp @mcp_catalog
Feature: List the catalog through the MCP catalog tool

  @mcp_catalog_envelope
  Scenario: The catalog tool returns the CLI catalog envelope
    Given I start the MCP server
    When I call the MCP tool "catalog"
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.schemaVersion" should be "1"
    And the response JSON field "result.structuredContent.command" should be "catalog"
    And the response JSON array "result.structuredContent.result.languages" should have 1 items
    And the response JSON field "result.structuredContent.result.languages.0.id" should be "go"
    And the response JSON array "result.structuredContent.result.languages.0.blocks" should have 10 items
    And the response JSON field "result.structuredContent.result.languages.0.blocks.0.options.0.name" should be "auth"
    And the response JSON field "result.structuredContent.result.languages.0.blocks.0.options.1.name" should be "server"

  @mcp_catalog_text
  Scenario: The text content carries the same envelope as JSON
    Given I start the MCP server
    When I call the MCP tool "catalog"
    Then the response JSON array "result.content" should have 1 items
    And the response JSON field "result.content.0.type" should be "text"
    And the response JSON field "result.content.0.text" should hold the JSON of the field "result.structuredContent"

  @mcp_catalog_parity
  Scenario: The catalog tool result equals the CLI catalog result
    Given I run initializr with args "catalog -o json"
    And I save the stdout JSON field "result" as "cli"
    And I start the MCP server
    When I call the MCP tool "catalog"
    Then the response JSON field "result.structuredContent.result" should equal the saved "cli"

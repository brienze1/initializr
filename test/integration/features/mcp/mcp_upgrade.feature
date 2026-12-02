#language: en
#utf-8

@all @agent @mcp @mcp_upgrade
Feature: Upgrade a generated repository through the MCP upgrade tool

  Background:
    Given I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    And the exit code should be 0
    And I save the content of the file "out/.claude/commands/spec-task.md" as "spec_task"
    And I delete the path "out/.claude/commands/spec-task.md"

  @mcp_upgrade_success
  Scenario: The upgrade tool upgrades the repository like the CLI does
    Given I start the MCP server
    When I call the MCP tool "upgrade" with arguments:
      """
      {"dir": "{{root}}/out"}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.command" should be "upgrade"
    And the response JSON field "result.structuredContent.result.targetDir" should be "{{root}}/out"
    And the response JSON field "result.structuredContent.result.toVersion" should be "dev"
    And the response JSON array "result.structuredContent.result.created" should contain ".claude/commands/spec-task.md"
    And the response JSON field "result.content.0.text" should hold the JSON of the field "result.structuredContent"
    And the file "out/.claude/commands/spec-task.md" should have the saved content "spec_task"

  @mcp_upgrade_dry_run
  Scenario: dryRun reports the changes and writes nothing
    Given I start the MCP server
    When I call the MCP tool "upgrade" with arguments:
      """
      {"dir": "{{root}}/out", "dryRun": true}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.result.dryRun" should be "true"
    And the response JSON array "result.structuredContent.result.created" should contain ".claude/commands/spec-task.md"
    And the path "out/.claude/commands/spec-task.md" should not exist

  @mcp_upgrade_conflict
  Scenario: A conflict comes back with the CLI error contract, and force resolves it
    Given I append "our own rule" to the file "out/.claude/skills/services.md"
    And I start the MCP server
    When I call the MCP tool "upgrade" with arguments:
      """
      {"dir": "{{root}}/out"}
      """
    Then the response JSON field "result.isError" should be "true"
    And the response JSON field "result.structuredContent.command" should be "upgrade"
    And the response JSON field "result.structuredContent.error.code" should be "INIT-21409"
    And the response JSON field "result.structuredContent.error.class" should be "target_conflict"
    When I call the MCP tool "upgrade" with arguments:
      """
      {"dir": "{{root}}/out", "force": true}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON array "result.structuredContent.result.updated" should contain ".claude/skills/services.md"

  @mcp_upgrade_unknown_argument
  Scenario: An unknown argument is rejected as invalid input
    Given I start the MCP server
    When I call the MCP tool "upgrade" with arguments:
      """
      {"dir": "{{root}}/out", "everything": true}
      """
    Then the response JSON field "result.isError" should be "true"
    And the response JSON field "result.structuredContent.error.class" should be "invalid_input"
    And the response JSON field "result.structuredContent.error.code" should be "INIT-05400"

#language: en
#utf-8

@all @upgrade_all @upgrade_claude_md
Feature: Upgrade manages only initializr's block of CLAUDE.md

  Background:
    Given I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    And the exit code should be 0
    And I append "Project rule: keep me." to the file "out/CLAUDE.md"

  @upgrade_claude_md_outside_kept
  Scenario: Project text outside the managed block is kept and is not a modification
    Given I save the content of the file "out/CLAUDE.md" as "claude"
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.updated" should have 0 items
    And the stdout JSON array "result.skipped" should have 0 items
    And the file "out/CLAUDE.md" should have the saved content "claude"

  @upgrade_claude_md_block_conflict
  Scenario: An edit inside the managed block is a conflict, and --force replaces only the block
    Given I replace in the file "out/CLAUDE.md"
      | from                           | to                                  |
      | # Claude Code Rules for orders | # Claude Code Rules for our orders  |
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 3
    And the stderr JSON array "error.details" should contain an item where "field" is "modified" and "message" is "CLAUDE.md"
    And the file "out/CLAUDE.md" should contain "# Claude Code Rules for our orders"
    When I run initializr with args "upgrade --dir out --force -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.updated" should contain "CLAUDE.md"
    And the file "out/CLAUDE.md" should contain "# Claude Code Rules for orders"
    And the file "out/CLAUDE.md" should not contain "our orders"
    And the file "out/CLAUDE.md" should contain "Project rule: keep me."

  @upgrade_claude_md_no_markers
  Scenario Outline: CLAUDE.md with <case> is skipped and never touched, even with --force
    Given I replace in the file "out/CLAUDE.md"
      | from     | to |
      | <marker> |    |
    And I replace in the file "out/CLAUDE.md"
      | from                           | to                                  |
      | # Claude Code Rules for orders | # Claude Code Rules for our orders  |
    And I save the content of the file "out/CLAUDE.md" as "claude"
    And I delete the path "out/.claude/commands/spec-task.md"
    When I run initializr with args "upgrade --dir out <flags> -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.skipped" should have 1 items
    And the stdout JSON array "result.skipped" should contain an item where "path" is "CLAUDE.md" and "reason" is "no initializr:begin/initializr:end markers; add them around the generated rules to let upgrade manage this file"
    And the stdout JSON array "result.updated" should not contain "CLAUDE.md"
    And the stdout JSON array "result.created" should contain ".claude/commands/spec-task.md"
    And the file "out/CLAUDE.md" should have the saved content "claude"

    Examples:
      | case                  | marker                    | flags   |
      | no begin marker       | <!-- initializr:begin --> |         |
      | no end marker         | <!-- initializr:end -->   |         |
      | no begin marker       | <!-- initializr:begin --> | --force |
      | no end marker         | <!-- initializr:end -->   | --force |

  @upgrade_claude_md_duplicate_markers
  Scenario: Two begin markers are malformed and CLAUDE.md is skipped
    Given I replace in the file "out/CLAUDE.md"
      | from                   | to                                                 |
      | Project rule: keep me. | Project rule: keep me.\n<!-- initializr:begin --> |
    And I save the content of the file "out/CLAUDE.md" as "claude"
    When I run initializr with args "upgrade --dir out --force -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.skipped" should contain an item where "path" is "CLAUDE.md" and "reason" is "no initializr:begin/initializr:end markers; add them around the generated rules to let upgrade manage this file"
    And the file "out/CLAUDE.md" should have the saved content "claude"

  @upgrade_claude_md_missing
  Scenario: A deleted CLAUDE.md is generated again
    Given I delete the path "out/CLAUDE.md"
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.created" should contain "CLAUDE.md"
    And the file "out/CLAUDE.md" should contain "<!-- initializr:begin -->"

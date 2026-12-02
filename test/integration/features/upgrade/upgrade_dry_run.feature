#language: en
#utf-8

@all @upgrade_all @upgrade_dry_run
Feature: Preview an upgrade without writing

  Background:
    Given I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    And the exit code should be 0
    And I save the content of the file "out/.claude/skills/services.md" as "fresh_services"
    And I save the sha256 of the file "out/.claude/skills/services.md" as "fresh"
    And I append "an outdated rule" to the file "out/.claude/skills/services.md"
    And I save the sha256 of the file "out/.claude/skills/services.md" as "old"
    And I copy the file "out/.claude/skills/services.md" to "out/.claude/skills/retired.md"
    And I replace in the file "out/.initializr.json"
      | from                       | to                                                         |
      | {{saved.fresh}}            | {{saved.old}}                                              |
      | "initializrVersion": "dev" | "initializrVersion": "0.0.1"                               |
      | "managed": {               | "managed": {".claude/skills/retired.md": "{{saved.old}}",  |
    And I delete the path "out/.claude/commands/spec-task.md"
    And I save the content of the file "out/.claude/skills/services.md" as "old_services"
    And I save the content of the file "out/.initializr.json" as "old_manifest"

  @upgrade_dry_run_lists
  Scenario: A dry run reports exactly what a real run then does and writes nothing
    When I run initializr with args "upgrade --dir out --dry-run -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.dryRun" should be "true"
    And the stdout JSON field "result.fromVersion" should be "0.0.1"
    And the stdout JSON array "result.created" should contain ".claude/commands/spec-task.md"
    And the stdout JSON array "result.updated" should contain ".claude/skills/services.md"
    And the stdout JSON array "result.updated" should contain ".initializr.json"
    And the stdout JSON array "result.removed" should contain ".claude/skills/retired.md"
    And I save the stdout JSON field "result.created" as "created"
    And I save the stdout JSON field "result.updated" as "updated"
    And I save the stdout JSON field "result.removed" as "removed"
    And the file "out/.claude/skills/services.md" should have the saved content "old_services"
    And the file "out/.initializr.json" should have the saved content "old_manifest"
    And the file "out/.claude/skills/retired.md" should exist
    And the path "out/.claude/commands/spec-task.md" should not exist
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.dryRun" should be "false"
    And the stdout JSON field "result.created" should equal the saved "created"
    And the stdout JSON field "result.updated" should equal the saved "updated"
    And the stdout JSON field "result.removed" should equal the saved "removed"
    And the file "out/.claude/skills/services.md" should have the saved content "fresh_services"

  @upgrade_dry_run_text
  Scenario: Text-mode dry run announces what would change
    When I run initializr with args "upgrade --dir out --dry-run"
    Then the exit code should be 0
    And the stdout should match "Would upgrade .*out from 0\.0\.1 to dev: 1 created, 2 updated, 1 removed, 0 skipped"
    And the stdout should match "removed\s+\.claude/skills/retired\.md"
    And the stdout should not match "\x1b\["
    And the file "out/.initializr.json" should have the saved content "old_manifest"

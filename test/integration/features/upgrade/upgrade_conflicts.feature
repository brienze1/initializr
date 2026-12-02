#language: en
#utf-8

@all @upgrade_all @upgrade_conflicts
Feature: Upgrade never silently overwrites local edits to managed files

  Background:
    Given I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    And the exit code should be 0
    And I save the content of the file "out/.claude/skills/services.md" as "fresh_services"

  @upgrade_conflict_refused
  Scenario: A locally modified managed file makes upgrade refuse and change nothing
    Given I append "our own rule" to the file "out/.claude/skills/services.md"
    And I save the content of the file "out/.claude/skills/services.md" as "edited_services"
    And I delete the path "out/.claude/commands/spec-task.md"
    And I save the content of the file "out/.initializr.json" as "manifest"
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 3
    And the stdout should be empty
    And the stderr JSON field "command" should be "upgrade"
    And the stderr JSON field "error.class" should be "target_conflict"
    And the stderr JSON field "error.code" should be "INIT-21409"
    And the stderr JSON field "error.field" should be "modified"
    And the stderr JSON array "error.details" should have 1 items
    And the stderr JSON array "error.details" should contain an item where "field" is "modified" and "message" is ".claude/skills/services.md"
    And the file "out/.claude/skills/services.md" should have the saved content "edited_services"
    And the file "out/.initializr.json" should have the saved content "manifest"
    And the path "out/.claude/commands/spec-task.md" should not exist

  @upgrade_conflict_lists_all
  Scenario: Every modified managed file is listed
    Given I append "our own rule" to the file "out/.claude/skills/services.md"
    And I append "our own step" to the file "out/.claude/commands/spec-task.md"
    And I append "# local" to the file "out/.specify/scripts/bash/common.sh"
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 3
    And the stderr JSON array "error.details" should have 3 items
    And the stderr JSON array "error.details" should contain an item where "field" is "modified" and "message" is ".claude/commands/spec-task.md"
    And the stderr JSON array "error.details" should contain an item where "field" is "modified" and "message" is ".claude/skills/services.md"
    And the stderr JSON array "error.details" should contain an item where "field" is "modified" and "message" is ".specify/scripts/bash/common.sh"

  @upgrade_conflict_dry_run
  Scenario: A dry run refuses a modified repository just like a real run
    Given I append "our own rule" to the file "out/.claude/skills/services.md"
    When I run initializr with args "upgrade --dir out --dry-run -o json"
    Then the exit code should be 3
    And the stderr JSON field "error.code" should be "INIT-21409"

  @upgrade_conflict_force
  Scenario: --force restores initializr's version of a modified managed file
    Given I append "our own rule" to the file "out/.claude/skills/services.md"
    When I run initializr with args "upgrade --dir out --force -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.updated" should contain ".claude/skills/services.md"
    And the file "out/.claude/skills/services.md" should have the saved content "fresh_services"

  @upgrade_conflict_same_as_new
  Scenario: A file whose content already matches the new rendering is not a conflict, whatever the manifest recorded
    Given I save the sha256 of the file "out/.claude/skills/services.md" as "fresh"
    And I copy the file "out/.claude/skills/services.md" to "scratch/services.md"
    And I append "an older rule" to the file "scratch/services.md"
    And I save the sha256 of the file "scratch/services.md" as "other"
    And I replace in the file "out/.initializr.json"
      | from            | to              |
      | {{saved.fresh}} | {{saved.other}} |
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.updated" should have 1 items
    And the stdout JSON array "result.updated" should contain ".initializr.json"
    And the file "out/.claude/skills/services.md" should have the saved content "fresh_services"
    When I run "cat .initializr.json" in "out"
    Then the stdout JSON object "managed" key ".claude/skills/services.md" should equal the saved "fresh"

  @upgrade_conflict_retired
  Scenario: A modified file the installed version no longer generates is a conflict, and --force removes it
    Given I copy the file "out/.claude/skills/services.md" to "out/.claude/skills/retired.md"
    And I save the sha256 of the file "out/.claude/skills/retired.md" as "retired"
    And I replace in the file "out/.initializr.json"
      | from          | to                                                             |
      | "managed": {  | "managed": {".claude/skills/retired.md": "{{saved.retired}}",  |
    And I append "our own rule" to the file "out/.claude/skills/retired.md"
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 3
    And the stderr JSON array "error.details" should contain an item where "field" is "modified" and "message" is ".claude/skills/retired.md"
    And the file "out/.claude/skills/retired.md" should exist
    When I run initializr with args "upgrade --dir out --force -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.removed" should contain ".claude/skills/retired.md"
    And the path "out/.claude/skills/retired.md" should not exist

  @upgrade_conflict_unmanaged
  Scenario: An unmanaged file sitting at a managed path is a conflict unless it already matches
    Given I save the sha256 of the file "out/.claude/skills/services.md" as "fresh"
    And I replace in the file "out/.initializr.json"
      | from                                               | to |
      | ".claude/skills/services.md": "{{saved.fresh}}",   |    |
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.updated" should not contain ".claude/skills/services.md"
    And I replace in the file "out/.initializr.json"
      | from                                               | to |
      | ".claude/skills/services.md": "{{saved.fresh}}",   |    |
    And I append "our own rule" to the file "out/.claude/skills/services.md"
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 3
    And the stderr JSON array "error.details" should contain an item where "field" is "modified" and "message" is ".claude/skills/services.md"

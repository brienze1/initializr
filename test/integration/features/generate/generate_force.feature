#language: en
#utf-8

@all @agent @force
Feature: Generate into a non-empty directory with --force

  @force_overwrites_generated_only
  Scenario: --force overwrites generated paths and leaves other files untouched
    Given the file "existing/go.mod" exists with content
      """
      module example.com/old
      """
    And the file "existing/notes.txt" exists with content
      """
      keep me
      """
    And I save the content of the file "existing/notes.txt" as "notes"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir existing --force -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.overwritten" should have 1 items
    And the stdout JSON array "result.overwritten" should contain "go.mod"
    And the stdout JSON array "result.created" should not contain "go.mod"
    And the file "existing/go.mod" should contain "module github.com/acme/orders"
    And the file "existing/notes.txt" should have the saved content "notes"

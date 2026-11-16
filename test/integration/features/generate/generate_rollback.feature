#language: en
#utf-8

@all @agent @rollback
Feature: A failed generation leaves the target as it was found

  @rollback_removes_created
  Scenario: A write failure removes everything this run created and keeps pre-existing files
    Given the file "target/notes.txt" exists with content
      """
      keep me
      """
    And I save the content of the file "target/notes.txt" as "notes"
    And the directory "target/test" is read-only
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir target --force -o json"
    Then the exit code should be 4
    And the stderr JSON field "error.class" should be "filesystem"
    And the stderr JSON field "error.message" should exist
    And the path "target/go.mod" should not exist
    And the path "target/cmd" should not exist
    And the path "target/internal" should not exist
    And the path "target/.claude" should not exist
    And the path "target/.specify" should not exist
    And the path "target/specs" should not exist
    And the directory "target/test" should exist
    And the file "target/notes.txt" should have the saved content "notes"
    And the directory "target" should contain only the files
      """
      notes.txt
      """

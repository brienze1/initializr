#language: en
#utf-8

@all @line_length_wrap
Feature: make wrap-lines keeps new code within 150 characters

  @gate
  Scenario: A call longer than 150 characters is split, a long string literal stays on one line
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    When I run "make setup" in "repo"
    Then the exit code should be 0
    Given the file "repo/internal/domain/entity/long_line.go" exists with content
      """
      package entity

      import "fmt"

      var LongLine = fmt.Sprintf("%s %s %s %s %s %s %s %s %s %s", "alpha-value", "bravo-value", "charlie-value", "delta-value", "echo-value", "foxtrot-value", "golf-value", "hotel-value", "india-value", "juliet-value")
      """
    And the file "repo/internal/domain/entity/long_literal.go" exists with content
      """
      package entity

      const LongLiteral = "items.status = 'active' AND items.deleted_at IS NULL AND items.owner_id = ? AND items.created_at >= ? AND items.created_at < ? AND items.category IN (?, ?, ?) AND items.name LIKE ?"
      """
    When I run "expand -t4 internal/domain/entity/long_line.go | awk 'length > 150'" in "repo"
    Then the stdout should contain "fmt.Sprintf"
    When I run "make wrap-lines" in "repo"
    Then the exit code should be 0
    When I run "expand -t4 internal/domain/entity/long_line.go | awk 'length > 150'" in "repo"
    Then the exit code should be 0
    And the stdout should be empty
    And the file "repo/internal/domain/entity/long_line.go" should contain "juliet-value"
    And the file "repo/internal/domain/entity/long_literal.go" should contain the text
      """
      const LongLiteral = "items.status = 'active' AND items.deleted_at IS NULL AND items.owner_id = ? AND items.created_at >= ? AND items.created_at < ? AND items.category IN (?, ?, ?) AND items.name LIKE ?"
      """

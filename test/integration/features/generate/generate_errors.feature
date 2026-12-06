#language: en
#utf-8

@all @agent @errors
Feature: Invalid generation requests fail with structured errors

  @errors_invalid_input
  Scenario Outline: <case> is rejected as invalid input
    When I run initializr with args "new go <args> --dir out -o json"
    Then the exit code should be 2
    And the stdout should be empty
    And the stderr JSON field "schemaVersion" should be "1"
    And the stderr JSON field "command" should be "new"
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.field" should be "<field>"
    And the stderr JSON field "error.code" should exist
    And the stderr JSON field "error.message" should exist
    And the path "out" should not exist

    Examples:
      | case                         | args                                                                 | field      |
      | a planned block              | --name orders --module github.com/acme/orders --with grpc            | with       |
      | an unknown block             | --name orders --module github.com/acme/orders --with mongo           | with       |
      | an entrypoint as integration | --name orders --module github.com/acme/orders --with api             | with       |
      | an integration as entrypoint | --name orders --module github.com/acme/orders --entrypoint redis     | entrypoint |
      | a planned entrypoint         | --name orders --module github.com/acme/orders --entrypoint grpc      | entrypoint |
      | a runtime as integration     | --name orders --module github.com/acme/orders --with lambda          | with       |
      | an unknown runtime           | --name orders --module github.com/acme/orders --runtime banana       | runtime    |
      | an uppercase name            | --name Orders --module github.com/acme/orders                        | name       |
      | a name ending in a dash      | --name orders- --module github.com/acme/orders                       | name       |
      | a one-letter name            | --name o --module github.com/acme/orders                             | name       |
      | a malformed module path      | --name orders --module github.com//orders                            | module     |
      | a missing module             | --name orders                                                        | module     |

  @errors_all_fields
  Scenario: Every missing required field is reported at once
    When I run initializr with args "new go --dir out -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON array "error.details" should have 2 items
    And the stderr JSON array "error.details" should contain an item where "field" is "name" and "message" is "required"
    And the stderr JSON array "error.details" should contain an item where "field" is "module" and "message" is "required"
    And the path "out" should not exist

  @errors_unknown_language
  Scenario: An unknown language is invalid input
    When I run initializr with args "new java --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.field" should be "language"
    And the path "out" should not exist

  @errors_unknown_flag
  Scenario: An unknown flag is invalid input and never prompts
    When I run initializr with args "new go --name orders --module github.com/acme/orders --colour pink -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.class" should be "invalid_input"

  @errors_no_args
  Scenario: Running without a command fails fast instead of prompting
    When I run initializr with no args
    Then the exit code should be 2
    And the stderr should contain "error ["

  @errors_target_conflict
  Scenario Outline: A target containing <content> is a conflict without --force
    Given the file "busy/<file>" exists with content
      """
      existing
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir busy -o json"
    Then the exit code should be 3
    And the stderr JSON field "error.class" should be "target_conflict"
    And the stderr JSON field "error.field" should be "dir"
    And the directory "busy" should contain only the files
      """
      <file>
      """

    Examples:
      | content          | file       |
      | a regular file   | notes.txt  |
      | only .DS_Store   | .DS_Store  |

  @errors_target_is_file
  Scenario: A target that is a file is a filesystem error
    Given the file "taken" exists with content
      """
      not a directory
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir taken -o json"
    Then the exit code should be 4
    And the stderr JSON field "error.class" should be "filesystem"
    And the stderr JSON field "error.field" should be "dir"

  @errors_text_mode
  Scenario: Text-mode errors are a single line with the error code
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with grpc --dir out"
    Then the exit code should be 2
    And the stdout should be empty
    And the stderr should match "^error \[INIT-[0-9]{5}\] .+ \(field: with\)\n?$"

  @errors_normalised_blocks
  Scenario: Duplicate and differently cased blocks collapse into one
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with Redis,redis --with REDIS --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.integrations" should have 1 items
    And the stdout JSON field "result.integrations.0" should be "redis"

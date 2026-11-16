#language: en
#utf-8

@all @agent @catalog
Feature: List the catalog of languages and blocks

  @catalog_json
  Scenario: The JSON catalog lists every Go block with its metadata
    When I run initializr with args "catalog -o json"
    Then the exit code should be 0
    And the stdout should be valid JSON
    And the stdout JSON field "schemaVersion" should be "1"
    And the stdout JSON field "command" should be "catalog"
    And the stdout JSON array "result.languages" should have 1 items
    And the stdout JSON field "result.languages.0.id" should be "go"
    And the stdout JSON array "result.languages.0.blocks" should have 10 items
    And the stdout JSON array "result.languages.0.blocks" should have 5 items where "status" is "available"
    And the stdout JSON array "result.languages.0.blocks" should have 5 items where "status" is "planned"
    And the stderr should be empty

  @catalog_json
  Scenario Outline: Block <id> is a <kind> with status <status>
    When I run initializr with args "catalog -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.languages.0.blocks" should contain an item where "id" is "<id>" and "kind" is "<kind>"
    And the stdout JSON array "result.languages.0.blocks" should contain an item where "id" is "<id>" and "status" is "<status>"

    Examples:
      | id             | kind        | status    |
      | api            | entrypoint  | available |
      | postgres       | integration | available |
      | redis          | integration | available |
      | sqs            | integration | available |
      | http-client    | integration | available |
      | kafka-consumer | entrypoint  | planned   |
      | sqs-consumer   | entrypoint  | planned   |
      | grpc           | entrypoint  | planned   |
      | cli            | entrypoint  | planned   |
      | lambda         | entrypoint  | planned   |

  @catalog_json
  Scenario: Every block exposes a description and an options list
    When I run initializr with args "catalog -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.languages.0.blocks.0.description" should exist
    And the stdout JSON array "result.languages.0.blocks.0.options" should have 0 items

  @catalog_text
  Scenario: The text catalog is a plain table without colours
    When I run initializr with args "catalog"
    Then the exit code should be 0
    And the stdout should contain "api"
    And the stdout should contain "http-client"
    And the stdout should contain "planned"
    And the stdout should match "ID\s+KIND\s+STATUS\s+DESCRIPTION"
    And the stdout should not match "\x1b\["

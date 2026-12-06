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
    And the stdout JSON array "result.languages.0.blocks" should have 16 items
    And the stdout JSON array "result.languages.0.blocks" should have 12 items where "status" is "available"
    And the stdout JSON array "result.languages.0.blocks" should have 4 items where "status" is "planned"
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
      | mysql          | integration | available |
      | redis          | integration | available |
      | sqs            | integration | available |
      | http-client    | integration | available |
      | rabbitmq       | integration | available |
      | worker         | entrypoint  | available |
      | otel           | integration | available |
      | email          | integration | available |
      | s3             | integration | available |
      | kafka-consumer | entrypoint  | planned   |
      | sqs-consumer   | entrypoint  | planned   |
      | grpc           | entrypoint  | planned   |
      | cli            | entrypoint  | planned   |
      | lambda         | runtime     | available |

  @catalog_json
  Scenario: Every block exposes a description and an options list
    When I run initializr with args "catalog -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.languages.0.blocks.0.description" should exist
    And the stdout JSON array "result.languages.0.blocks.3.options" should have 0 items

  @catalog_server_option
  Scenario: The api block offers the server option
    When I run initializr with args "catalog -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.languages.0.blocks.0.id" should be "api"
    And the stdout JSON array "result.languages.0.blocks.0.options" should have 2 items
    And the stdout JSON field "result.languages.0.blocks.0.options.1.name" should be "server"
    And the stdout JSON field "result.languages.0.blocks.0.options.1.default" should be "fiber"
    And the stdout JSON array "result.languages.0.blocks.0.options.1.values" should contain "fiber"
    And the stdout JSON array "result.languages.0.blocks.0.options.1.values" should contain "gin"

  @catalog_auth_option
  Scenario: The api block offers the auth option
    When I run initializr with args "catalog -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.languages.0.blocks.0.options.0.name" should be "auth"
    And the stdout JSON field "result.languages.0.blocks.0.options.0.default" should be "jwt"
    And the stdout JSON array "result.languages.0.blocks.0.options.0.values" should contain "none"

  @catalog_db_schema_option
  Scenario Outline: The <block> block offers the per-instance db-schema option
    When I run initializr with args "catalog -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.languages.0.blocks" should contain an item where "id" is "<block>" and "options.0.name" is "db-schema"
    And the stdout JSON array "result.languages.0.blocks" should contain an item where "id" is "<block>" and "options.0.default" is "external"
    And the stdout JSON array "result.languages.0.blocks" should contain an item where "id" is "<block>" and "options.0.perInstance" is "true"
    And the stdout JSON array "result.languages.0.blocks" should contain an item where "id" is "<block>" and "instances" is "true"

    Examples:
      | block    |
      | postgres |
      | mysql    |

  @catalog_instances_dynamodb
  Scenario: The dynamodb block is available and takes named instances
    When I run initializr with args "catalog -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.languages.0.blocks" should contain an item where "id" is "dynamodb" and "instances" is "true"
    And the stdout JSON array "result.languages.0.blocks" should contain an item where "id" is "dynamodb" and "status" is "available"
    And the stdout JSON array "result.languages.0.blocks" should contain an item where "id" is "dynamodb" and "kind" is "integration"

  @catalog_server_option_text
  Scenario: The text catalog shows the server option with its values
    When I run initializr with args "catalog"
    Then the exit code should be 0
    And the stdout should match "--server\s+fiber \(default\), gin"
    And the stdout should match "--auth\s+jwt \(default\), none"

  @catalog_text
  Scenario: The text catalog is a plain table without colours
    When I run initializr with args "catalog"
    Then the exit code should be 0
    And the stdout should contain "api"
    And the stdout should contain "http-client"
    And the stdout should contain "planned"
    And the stdout should match "ID\s+KIND\s+STATUS\s+REQUIRES\s+DESCRIPTION"
    And the stdout should not match "\x1b\["

  @catalog_requires
  Scenario: The worker entrypoint requires the api and other blocks require nothing
    When I run initializr with args "catalog -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.languages.0.blocks.6.id" should be "rabbitmq"
    And the stdout JSON field "result.languages.0.blocks.7.id" should be "worker"
    And the stdout JSON array "result.languages.0.blocks.7.requires" should have 1 items
    And the stdout JSON array "result.languages.0.blocks.7.requires" should contain "api"
    And the stdout JSON array "result.languages.0.blocks.7.options" should have 0 items
    And the stdout JSON field "result.languages.0.blocks.0.requires" should not exist
    And the stdout JSON field "result.languages.0.blocks.6.requires" should not exist
    And the stdout JSON field "result.languages.0.blocks.8.id" should be "otel"
    And the stdout JSON field "result.languages.0.blocks.8.requires" should not exist
    And the stdout JSON field "result.languages.0.blocks.8.pairs" should not exist
    And the stdout JSON field "result.languages.0.blocks.10.id" should be "s3"
    And the stdout JSON field "result.languages.0.blocks.10.requires" should not exist
    And the stdout JSON array "result.languages.0.blocks.10.options" should have 0 items

  @catalog_requires_text
  Scenario: The text catalog shows what each block requires
    When I run initializr with args "catalog"
    Then the exit code should be 0
    And the stdout should match "(?m)^worker\s+entrypoint\s+available\s+api\s+Message consumers"
    And the stdout should match "(?m)^api\s+entrypoint\s+available\s+-\s+REST API"
    And the stdout should match "(?m)^redis\s+integration\s+available\s+-\s+"
    And the stdout should match "(?m)^otel\s+integration\s+available\s+-\s+OpenTelemetry"
    And the stdout should match "(?m)^email\s+integration\s+available\s+-\s+Transactional email"
    And the stdout should match "(?m)^lambda\s+runtime\s+available\s+api\s+Runs the service on AWS Lambda"
    And the stdout should match "(?m)^s3\s+integration\s+available\s+-\s+Object storage"

  @catalog_runtime
  Scenario: The lambda runtime requires the api and is the only runtime block
    When I run initializr with args "catalog -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.languages.0.blocks" should have 1 items where "kind" is "runtime"
    And the stdout JSON field "result.languages.0.blocks.15.id" should be "lambda"
    And the stdout JSON array "result.languages.0.blocks.15.requires" should have 1 items
    And the stdout JSON array "result.languages.0.blocks.15.requires" should contain "api"
    And the stdout JSON array "result.languages.0.blocks.15.options" should have 1 items
    And the stdout JSON field "result.languages.0.blocks.15.options.0.name" should be "deploy"
    And the stdout JSON field "result.languages.0.blocks.15.options.0.default" should be "none"

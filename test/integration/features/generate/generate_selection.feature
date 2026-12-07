#language: en
#utf-8

@all @selection
Feature: Generated repositories contain exactly the selected blocks

  @selection_adds
  Scenario Outline: Selecting <block> adds its code, scenarios and configuration
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with <block> --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.integrations.0" should be "<block>"
    And the directory "out/<dir>" should exist
    And the file "out/test/integration/features/items/<feature>" should exist
    And the file "out/.env.example" should contain "<env>"

    Examples:
      | block       | dir                                         | feature                    | env              |
      | postgres    | internal/integration/persistence/model      | items_persistence.feature  | MAIN_DB_HOST     |
      | mysql       | internal/integration/persistence/model      | items_persistence.feature  | MAIN_DB_HOST     |
      | redis       | pkg/redis                                   | items_cache.feature        | REDIS_ADDR       |
      | sqs         | internal/integration/publisher              | items_events.feature       | ITEMS_QUEUE_URL  |
      | http-client | internal/integration/webservice/dto         | items_enrichment.feature   | OUTBOUND_API_URL |
      | rabbitmq    | pkg/rabbitmq                                | items_messaging.feature    | RABBITMQ_URL     |
      | s3          | pkg/aws                                     | items_attachments.feature  | ATTACHMENTS_BUCKET |

  @selection_absent
  Scenario Outline: Without <block> none of its code, scenarios or configuration exist
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the path "out/<dir>" should not exist
    And the path "out/test/integration/features/items/<feature>" should not exist
    And the file "out/.env.example" should not contain "<env>"

    Examples:
      | block       | dir                                         | feature                    | env              |
      | postgres    | internal/integration/persistence/model      | items_persistence.feature  | MAIN_DB_HOST     |
      | postgres    | migrations                                  | items_persistence.feature  | MAIN_DB_HOST     |
      | redis       | pkg/redis                                   | items_cache.feature        | REDIS_ADDR       |
      | sqs         | internal/integration/publisher              | items_events.feature       | ITEMS_QUEUE_URL  |
      | http-client | internal/integration/webservice/dto         | items_enrichment.feature   | OUTBOUND_API_URL |
      | rabbitmq    | pkg/rabbitmq                                | items_messaging.feature    | RABBITMQ_URL     |
      | s3          | pkg/aws                                     | items_attachments.feature  | ATTACHMENTS_BUCKET |

  @selection_dependencies
  Scenario Outline: The <block> dependency <module> is required only when <block> is selected
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with <block> --dir with -o json"
    And I run initializr with args "new go --name orders --module github.com/acme/orders --dir without -o json"
    Then the exit code should be 0
    And the file "with/go.mod" should contain "<module>"
    And the file "without/go.mod" should not contain "<module>"
    And the file "without/go.sum" should not contain "<module>"

    Examples:
      | block    | module                                   |
      | postgres | gorm.io/gorm                             |
      | postgres | gorm.io/driver/postgres                  |
      | mysql    | gorm.io/driver/mysql                     |
      | redis    | github.com/redis/go-redis/v9             |
      | redis    | github.com/alicebob/miniredis/v2         |
      | sqs      | github.com/aws/aws-sdk-go-v2/service/sqs |
      | rabbitmq | github.com/rabbitmq/amqp091-go           |
      | s3       | github.com/aws/aws-sdk-go-v2/service/s3  |

  @selection_make_targets
  Scenario Outline: The make target <target> exists only when <with> is selected
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with <with> --dir with -o json"
    And I run initializr with args "new go --name orders --module github.com/acme/orders --dir without -o json"
    Then the exit code should be 0
    And the file "with/Makefile" should contain "<target>"
    And the file "without/Makefile" should not contain "<target>"

    Examples:
      | with     | target       |
      | postgres --db-schema owned | migrate-up   |
      | postgres --db-schema owned | migrate-down |
      | redis    | compose-up   |
      | sqs      | compose-down |
      | rabbitmq | compose-up   |
      | s3       | compose-up   |

  @selection_skills
  Scenario Outline: Block <block> brings the skill <skill> and only when selected
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with <block> --dir with -o json"
    And I run initializr with args "new go --name orders --module github.com/acme/orders --dir without -o json"
    Then the exit code should be 0
    And the file "with/.claude/skills/<skill>" should exist
    And the path "without/.claude/skills/<skill>" should not exist

    Examples:
      | block    | skill               |
      | postgres | models.md           |
      | postgres | mock-database.md    |
      | mysql    | models.md           |
      | mysql    | mock-database.md    |
      | redis    | pkg-redis.md        |
      | redis    | mock-redis.md       |
      | sqs      | publishers.md       |
      | sqs      | mock-sqs.md         |
      | sqs      | pkg-aws.md          |
      | rabbitmq | publishers.md       |
      | rabbitmq | pkg-rabbitmq.md     |
      | rabbitmq | mock-broker.md      |
      | s3       | storage.md          |
      | s3       | mock-s3.md          |
      | s3       | pkg-aws-s3.md       |

  @selection_api_skills
  Scenario Outline: The api entrypoint always brings <skill>
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/<skill>" should exist

    Examples:
      | skill              |
      | controllers.md     |
      | error-handler.md   |
      | rest-router.md     |
      | dtos.md            |
      | webservices.md     |
      | mock-api.md        |
      | pkg-http.md        |

  @selection_store
  Scenario: Without postgres the item store is in memory
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir memory -o json"
    And I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres --db-schema owned --dir pg -o json"
    Then the exit code should be 0
    And the directory "memory/internal/integration/persistence/memory" should exist
    And the path "pg/internal/integration/persistence/memory" should not exist
    And the file "pg/migrations/000001_create_items.up.sql" should exist
    And the file "pg/migrations/000001_create_items.down.sql" should exist
    And the file "pg/Makefile" should contain "migrate-up"
    And the file "pg/Makefile" should contain "migrate-down"

  @selection_compose
  Scenario Outline: The compose file holds exactly the selected services
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with <with> --dir out -o json"
    Then the exit code should be 0
    And the file "out/docker-compose.yml" should contain "<present>"
    And the file "out/docker-compose.yml" should not contain "<absent>"
    And the file "out/Makefile" should contain "compose-up"

    Examples:
      | with                  | present       | absent        |
      | postgres              | postgres:     | redis:        |
      | redis                 | redis:        | postgres:     |
      | sqs                   | elasticmq     | postgres:     |
      | postgres,redis,sqs    | elasticmq     | localstack    |
      | s3                    | lyrebird      | elasticmq     |
      | sqs,s3                | lyrebird      | localstack    |

  @selection_no_compose
  Scenario Outline: No compose file when no selected block needs a local service
    When I run initializr with args "new go --name orders --module github.com/acme/orders <with> --dir out -o json"
    Then the exit code should be 0
    And the path "out/docker-compose.yml" should not exist
    And the file "out/Makefile" should not contain "compose-up"

    Examples:
      | with               |
      | --entrypoint api   |
      | --with http-client |

  @selection_no_ci
  Scenario: Generated repositories never contain a CI workflow
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres,redis,sqs,http-client --dir out -o json"
    Then the exit code should be 0
    And the path "out/.github" should not exist

  @selection_no_secrets
  Scenario: Generated files contain no private keys or token-like secrets
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres,redis,sqs,http-client,s3 --dir out -o json"
    Then the exit code should be 0
    And no file under "out" should match "BEGIN [A-Z ]*PRIVATE KEY"
    And no file under "out" should match "eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\."
    And no file under "out" should match "(?i)(aws_secret_access_key|secret_key)\s*=\s*[A-Za-z0-9/+]{20,}"

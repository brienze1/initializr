#language: en
#utf-8

@all @dynamodb
Feature: The dynamodb block stores items single-table in DynamoDB with an in-memory fake

  @dynamodb_getter
  Scenario: --with dynamodb builds the client in one replaceable getter per instance
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with dynamodb --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.integrations" should contain "dynamodb"
    And the file "out/internal/infra/dependency/database/main_dynamodb.go" should contain "func GetMainDynamoDb() aws.DynamoDbApi"
    And the file "out/internal/infra/dependency/database/main_dynamodb.go" should contain "func SetMainDynamoDb(client aws.DynamoDbApi)"
    And the file "out/internal/infra/dependency/database/main_dynamodb.go" should contain "dynamodb.NewFromConfig("
    And the file "out/internal/infra/dependency/database/main_dynamodb.go" should contain "lifecycle.GetRegistry().Register("
    And the file "out/pkg/aws/dynamodb.go" should contain "type DynamoDbApi interface"
    And the file "out/pkg/aws/dynamodb.go" should contain "TransactWriteItems("
    And the file "out/pkg/aws/dynamodb.go" should contain "DescribeTable("
    And the file "out/go.mod" should contain "github.com/aws/aws-sdk-go-v2/service/dynamodb"
    And the file "out/go.mod" should contain "github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
    And the file "out/go.mod" should not contain "gorm.io"

  @dynamodb_config
  Scenario: Each instance is configured by region, endpoint and table, and the endpoint override is applied only when set
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with dynamodb --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/properties/properties.go" should contain "MainDynamoDb"
    And the file "out/internal/infra/properties/properties.go" should contain "type DynamoDbConnection struct"
    And the file "out/internal/infra/properties/properties.go" should contain "MAIN_DYNAMODB"
    And the file "out/.env.example" should contain "MAIN_DYNAMODB_REGION=us-east-1"
    And the file "out/.env.example" should contain "MAIN_DYNAMODB_ENDPOINT_URL=http://localhost:8000"
    And the file "out/.env.example" should contain "MAIN_DYNAMODB_TABLE=orders-main"
    And the file "out/internal/infra/dependency/database/main_dynamodb.go" should contain the text
      """
      if endpoint != ""
      """
    And the file "out/docker-compose.yml" should contain "dynamodb-local:"
    And the file "out/Makefile" should contain "compose-up:"
    And the file "out/README.md" should contain "GSI1"
    And the file "out/README.md" should contain "MAIN_DYNAMODB_TABLE"
    And no file under "out" should match "(?i)(aws_secret_access_key|aws_access_key_id)="

  @dynamodb_layout
  Scenario: Items are stored single-table with conditional writes, a name guard and an index query
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with dynamodb --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/persistence/item.go" should contain "TransactWriteItems("
    And the file "out/internal/integration/persistence/item.go" should contain "ReturnValuesOnConditionCheckFailure"
    And the file "out/internal/integration/persistence/item.go" should contain "begins_with(#sk, :prefix)"
    And the file "out/internal/integration/persistence/item.go" should contain "IndexName"
    And the file "out/internal/integration/persistence/item.go" should contain "attribute_not_exists(PK)"
    And the file "out/internal/integration/persistence/item.go" should contain "ITM-12409"
    And the file "out/internal/integration/persistence/item.go" should contain "ITM-13409"
    And the file "out/internal/integration/persistence/item.go" should not contain "Scan("
    And the file "out/internal/integration/persistence/model/item.go" should contain the text
      """
      dynamodbav:"PK"
      """
    And the file "out/internal/integration/persistence/model/item.go" should contain the text
      """
      dynamodbav:"SK"
      """
    And the file "out/internal/integration/persistence/model/item.go" should contain the text
      """
      dynamodbav:"GSI1PK"
      """
    And the file "out/internal/integration/persistence/model/item.go" should contain the text
      """
      dynamodbav:"GSI1SK"
      """
    And the file "out/internal/integration/persistence/model/item.go" should contain the text
      """
      dynamodbav:"version"
      """
    And the file "out/internal/integration/persistence/model/item.go" should contain the text
      """
      dynamodbav:"ttl,omitempty"
      """
    And the file "out/internal/integration/persistence/model/item.go" should contain "ITEMNAME#"
    And the file "out/internal/domain/entity/item.go" should contain "Version"
    And the file "out/pkg/errs/factories.go" should contain "func ConflictError("
    And the file "out/pkg/errs/dynamodb_error.go" should contain "IS-02500"
    And the file "out/internal/infra/dependency/integration/item_persistence.go" should contain "database.GetMainDynamoDb()"
    And the path "out/pkg/memorystore" should not exist
    And the path "out/internal/integration/persistence/memory" should not exist
    And the path "out/test/integration/mock/db.go" should not exist
    And the path "out/migrations" should not exist

  @dynamodb_contract_unchanged
  Scenario: The REST contract does not expose the item version
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with dynamodb --dir out -o json"
    Then the exit code should be 0
    And no file under "out/internal/integration/entrypoint" should match "Version"

  @dynamodb_fake
  Scenario: The repository ships an in-memory DynamoDB fake and its own DynamoDB scenarios
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with dynamodb --dir out -o json"
    Then the exit code should be 0
    And the file "out/test/integration/mock/dynamodb.go" should contain "func NewDynamoDb("
    And the file "out/test/integration/mock/dynamodb.go" should contain "BeforeNextWrite"
    And the file "out/test/integration/mock/dynamodb.go" should contain "TransactionCanceledException"
    And the file "out/test/integration/mock/dynamodb.go" should contain "ConditionalCheckFailedException"
    And the file "out/test/integration/steps/given_dynamodb_steps_test.go" should exist
    And the file "out/test/integration/steps/then_dynamodb_steps_test.go" should exist
    And the file "out/test/integration/steps/step_definitions_test.go" should contain "database.SetMainDynamoDb("
    And the file "out/test/integration/features/items/items_dynamodb.feature" should contain "@dynamodb_stale_update"
    And the file "out/test/integration/features/items/items_dynamodb.feature" should contain "@dynamodb_duplicate_create"
    And the file "out/test/integration/features/items/items_dynamodb.feature" should contain "@dynamodb_list_index"
    And the path "out/test/integration/features/items/items_persistence.feature" should not exist

  @dynamodb_health
  Scenario: The health check reports every DynamoDB instance
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with dynamodb --dir out -o json"
    Then the exit code should be 0
    And the file "out/test/integration/features/health/health.feature" should contain "databases.main"
    And the file "out/test/integration/features/health/health.feature" should contain "@health_dynamodb_down"
    And the file "out/internal/integration/persistence/dynamodb_health.go" should contain "DescribeTable"
    And the file "out/internal/infra/dependency/integration/dynamodb_health.go" should contain "database.GetMainDynamoDb()"
    And the file "out/internal/application/service/check_health.go" should contain "...usecase.PingDatabases"

  @dynamodb_named
  Scenario: Named DynamoDB instances get one getter, one properties section and one env prefix each
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with dynamodb:orders,dynamodb:audit --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.integrations" should contain "dynamodb:orders"
    And the stdout JSON array "result.integrations" should contain "dynamodb:audit"
    And the file "out/internal/infra/dependency/database/orders_dynamodb.go" should contain "func GetOrdersDynamoDb() aws.DynamoDbApi"
    And the file "out/internal/infra/dependency/database/audit_dynamodb.go" should contain "func GetAuditDynamoDb() aws.DynamoDbApi"
    And the path "out/internal/infra/dependency/database/main_dynamodb.go" should not exist
    And the file "out/internal/infra/properties/properties.go" should contain "OrdersDynamoDb"
    And the file "out/internal/infra/properties/properties.go" should contain "AuditDynamoDb"
    And the file "out/.env.example" should contain "ORDERS_DYNAMODB_TABLE="
    And the file "out/.env.example" should contain "AUDIT_DYNAMODB_TABLE="
    And the file "out/internal/infra/dependency/integration/item_persistence.go" should contain "database.GetAuditDynamoDb()"
    And the file "out/test/integration/features/health/health.feature" should contain "databases.orders"
    And the file "out/test/integration/features/health/health.feature" should contain "databases.audit"

  @dynamodb_mixed_sql
  Scenario: With a SQL instance beside it, DynamoDB holds the items and the SQL instance keeps its getter, config and health
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with dynamodb:orders,postgres:catalog --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/integration/item_persistence.go" should contain "database.GetOrdersDynamoDb()"
    And the file "out/internal/infra/dependency/integration/item_persistence.go" should not contain "GetCatalogDb"
    And the file "out/internal/infra/dependency/database/catalog_db.go" should contain "func GetCatalogDb() *gorm.DB"
    And the file "out/internal/infra/properties/properties.go" should contain "CatalogDb"
    And the file "out/.env.example" should contain "CATALOG_DB_HOST="
    And the file "out/test/integration/mock/db.go" should exist
    And the file "out/internal/integration/persistence/item.go" should contain "TransactWriteItems("
    And the file "out/internal/integration/persistence/item.go" should not contain "gorm"
    And the path "out/test/integration/features/items/items_persistence.feature" should not exist
    And the file "out/test/integration/features/items/items_dynamodb.feature" should exist
    And the file "out/test/integration/features/health/health.feature" should contain "databases.orders"
    And the file "out/test/integration/features/health/health.feature" should contain "databases.catalog"

  @dynamodb_mixed_sql_owned
  Scenario: A SQL instance behind a DynamoDB primary keeps its own migrations
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres:catalog,dynamodb:orders --db-schema catalog=owned --dir out -o json"
    Then the exit code should be 0
    And the file "out/migrations/catalog/000001_init.up.sql" should exist
    And the file "out/Makefile" should contain "migrate-up-catalog:"
    And the file "out/internal/infra/dependency/database/catalog_db.go" should contain "database.RunPostgresMigrations(db, catalog.Files)"

  @dynamodb_errors
  Scenario Outline: <case> is rejected
    When I run initializr with args "new go --name orders --module github.com/acme/orders <args> --dir out -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.field" should be "<field>"
    And the stderr should contain "<message>"
    And the path "out" should not exist

    Examples:
      | case                                 | args                                                     | field     | message           |
      | DynamoDB and SQL both unnamed        | --with dynamodb,postgres                                 | with      | name them         |
      | A duplicate instance name            | --with dynamodb:main,postgres:main                       | with      | used twice        |
      | An invalid DynamoDB instance name    | --with dynamodb:1orders                                  | with      | instance name     |
      | db-schema with only DynamoDB         | --with dynamodb --db-schema owned                        | db-schema | not offered       |
      | db-schema naming a DynamoDB instance | --with dynamodb:orders,postgres --db-schema orders=owned | db-schema | no instance named |

  @dynamodb_skills
  Scenario: The DynamoDB skills ship with the block and are routed from CLAUDE.md
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with dynamodb --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/dynamodb.md" should contain "Access patterns"
    And the file "out/.claude/skills/dynamodb.md" should contain "400 KB"
    And the file "out/.claude/skills/dynamodb.md" should contain "version"
    And the file "out/.claude/skills/dynamodb.md" should contain "Rule 14"
    And the file "out/.claude/skills/dynamodb.md" should contain "TransactWriteItems"
    And the file "out/.claude/skills/dynamodb.md" should contain "ttl"
    And the file "out/.claude/skills/mock-dynamodb.md" should contain "BeforeNextWrite"
    And the file "out/.claude/skills/mock-dynamodb.md" should contain "begins_with"
    And the file "out/CLAUDE.md" should contain ".claude/skills/dynamodb.md"
    And the file "out/CLAUDE.md" should contain ".claude/skills/mock-dynamodb.md"
    And the file "out/.claude/skills/replacing-a-client.md" should contain "GetMainDynamoDb"

  @dynamodb_scope_guard
  Scenario Outline: A repository generated with <args> carries nothing of DynamoDB
    When I run initializr with args "new go --name orders --module github.com/acme/orders <args> --dir out -o json"
    Then the exit code should be 0
    And no file under "out/internal" should match "(?i)dynamo"
    And no file under "out/pkg" should match "(?i)dynamo"
    And no file under "out/test" should match "(?i)dynamo"
    And no file under "out/.claude" should match "(?i)dynamo"
    And the file "out/go.mod" should not contain "dynamodb"
    And the path "out/.claude/skills/dynamodb.md" should not exist
    And the path "out/.claude/skills/mock-dynamodb.md" should not exist

    Examples:
      | args             |
      | --entrypoint api |
      | --with postgres  |
      | --with sqs       |

  @dynamodb_scope_guard_sql
  Scenario: A SQL-only repository keeps its SQL item persistence and scenarios
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres --dir out -o json"
    Then the exit code should be 0
    And the file "out/test/integration/features/items/items_persistence.feature" should exist
    And the file "out/internal/integration/persistence/item.go" should contain "gorm.io/gorm"
    And the file "out/internal/infra/dependency/integration/item_persistence.go" should contain "database.GetMainDb()"
    And the file "out/internal/domain/entity/item.go" should not contain "Version"
    And the file "out/pkg/errs/factories.go" should not contain "ConflictError"

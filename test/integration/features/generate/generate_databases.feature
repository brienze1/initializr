#language: en
#utf-8

@all @databases
Feature: SQL database blocks, named instances and schema ownership

  @databases_mysql
  Scenario: --with mysql adds a MySQL connection holding the items
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with mysql --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/database/main_db.go" should contain "gorm.io/driver/mysql"
    And the file "out/internal/infra/dependency/database/main_db.go" should contain "func GetMainDb() *gorm.DB"
    And the file "out/internal/infra/dependency/database/main_db.go" should contain "func SetMainDb(db *gorm.DB)"
    And the file "out/internal/infra/dependency/integration/item_persistence.go" should contain "database.GetMainDb()"
    And the file "out/go.mod" should contain "gorm.io/driver/mysql"
    And the file "out/go.mod" should not contain "gorm.io/driver/postgres"
    And the file "out/.env.example" should contain "MAIN_DB_HOST=localhost"
    And the file "out/.env.example" should contain "MAIN_DB_PORT=3306"
    And the file "out/.env.example" should contain "MAIN_DB_CONNECTION_ATTRIBUTES=true"
    And the file "out/docker-compose.yml" should contain "mysql:"
    And the file "out/.claude/skills/models.md" should exist

  @databases_named
  Scenario: Named instances get one getter, one properties section and one env prefix each
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with mysql:orders,mysql:catalog --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/database/orders_db.go" should contain "func GetOrdersDb() *gorm.DB"
    And the file "out/internal/infra/dependency/database/orders_db.go" should contain "func SetOrdersDb(db *gorm.DB)"
    And the file "out/internal/infra/dependency/database/catalog_db.go" should contain "func GetCatalogDb() *gorm.DB"
    And the path "out/internal/infra/dependency/database/main_db.go" should not exist
    And the file "out/internal/infra/properties/properties.go" should contain "OrdersDb"
    And the file "out/internal/infra/properties/properties.go" should contain "CatalogDb"
    And the file "out/.env.example" should contain "ORDERS_DB_HOST="
    And the file "out/.env.example" should contain "CATALOG_DB_HOST="
    And the file "out/internal/infra/dependency/integration/item_persistence.go" should contain "database.GetCatalogDb()"
    And the stdout JSON array "result.integrations" should contain "mysql:catalog"
    And the stdout JSON array "result.integrations" should contain "mysql:orders"

  @databases_external_default
  Scenario Outline: By default the <block> schema is external: no migrations of any kind
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with <block> --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.options.db-schema" should be "external"
    And the path "out/migrations" should not exist
    And the path "out/internal/infra/database/migration.go" should not exist
    And the file "out/Makefile" should not contain "migrate-up"
    And the file "out/go.mod" should not contain "golang-migrate"
    And no file under "out/internal" should match "Run(Postgres|MySql)Migrations"

    Examples:
      | block    |
      | postgres |
      | mysql    |

  @databases_owned
  Scenario: --db-schema owned brings back today's migrations byte for byte
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres --db-schema owned --dir out -o json"
    Then the exit code should be 0
    When I run "shasum -a 256 -c --quiet {{repo}}/test/integration/testdata/golden/migrations.sha256" in "out"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/database/main_db.go" should contain "database.RunPostgresMigrations(db, migrations.Files)"
    And the file "out/Makefile" should contain "migrate-up:"
    And the file "out/Makefile" should contain "migrate-down:"
    And the file "out/go.mod" should contain "github.com/golang-migrate/migrate/v4"

  @databases_owned_per_instance
  Scenario: Schema ownership is chosen per instance
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres:orders,mysql:catalog --db-schema orders=owned --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/database/orders_db.go" should contain "database.RunPostgresMigrations(db, orders.Files)"
    And the file "out/internal/infra/dependency/database/catalog_db.go" should not contain "Migrations"
    And the file "out/migrations/orders/000001_init.up.sql" should exist
    And the file "out/Makefile" should contain "migrate-up-orders:"
    And the file "out/Makefile" should not contain "migrate-up-catalog"

  @databases_health
  Scenario: The health check pings every database instance
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with mysql:orders,postgres:catalog --dir out -o json"
    Then the exit code should be 0
    And the file "out/test/integration/features/health/health.feature" should contain "databases.orders"
    And the file "out/test/integration/features/health/health.feature" should contain "databases.catalog"

  @databases_invalid
  Scenario Outline: <case> is rejected
    When I run initializr with args "new go --name orders --module github.com/acme/orders <args> --dir out -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.field" should be "<field>"
    And the stderr should contain "<message>"
    And the path "out" should not exist

    Examples:
      | case                               | args                                                 | field     | message                     |
      | An unknown schema mode             | --with postgres --db-schema shared                   | db-schema | use one of external, owned  |
      | A schema for an unselected name    | --with postgres:orders --db-schema billing=owned     | db-schema | no instance named           |
      | Two unnamed databases              | --with postgres,mysql                                | with      | name them                   |
      | A duplicate instance name          | --with postgres:orders,mysql:orders                  | with      | used twice                  |
      | An invalid instance name           | --with postgres:Orders_1                             | with      | instance name               |
      | A name on a non-database block     | --with redis:cache                                   | with      | does not take an instance   |
      | db-schema without a database       | --with redis --db-schema owned                       | db-schema | not offered                 |

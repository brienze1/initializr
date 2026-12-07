#language: en
#utf-8

@all @maintenance @template_integrity
Feature: Template trees stay consistent with the catalog

  @template_no_collisions
  Scenario Outline: The <block> overlay only adds files, it never replaces a base file
    Then the directory "{{repo}}/templates/go/blocks/<block>" should exist
    And no file under "{{repo}}/templates/go/blocks/<block>" has the same relative path as a file under "{{repo}}/templates/go/base"

    Examples:
      | block       |
      | api         |
      | sql         |
      | postgres    |
      | mysql       |
      | redis       |
      | sqs         |
      | http-client |
      | otel        |
      | email       |
      | lambda      |
      | s3          |

  @template_block_skills
  Scenario Outline: The <block> block ships its skill set
    Then the directory "{{repo}}/templates/go/claude/skills/blocks/<block>" should exist
    And the file "{{repo}}/templates/go/claude/skills/blocks/<block>/<skill>" should exist

    Examples:
      | block     | skill               |
      | api       | controllers.md      |
      | api       | webservices.md      |
      | api       | mock-api.md         |
      | sql       | models.md           |
      | sql       | mock-database.md    |
      | mysql     | locking-mysql.md    |
      | postgres  | locking-postgres.md |
      | redis     | mock-redis.md       |
      | sqs       | mock-sqs.md         |
      | messaging | publishers.md       |
      | rabbitmq  | pkg-rabbitmq.md     |
      | email     | email.md            |
      | email     | mock-email.md       |
      | rabbitmq  | mock-broker.md      |
      | worker    | consumers.md        |
      | worker    | jobs.md             |
      | otel      | telemetry.md        |
      | lambda    | lambda.md           |
      | s3        | storage.md          |
      | s3        | mock-s3.md          |
      | s3        | pkg-aws-s3.md       |

  @template_catalog_overlays
  Scenario: Every available block in the catalog has an overlay folder
    When I run initializr with args "catalog -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.languages.0.blocks" should have 13 items where "status" is "available"
    And the directory "{{repo}}/templates/go/blocks/api" should exist
    And the directory "{{repo}}/templates/go/blocks/postgres" should exist
    And the directory "{{repo}}/templates/go/blocks/mysql" should exist
    And the directory "{{repo}}/templates/go/blocks/dynamodb" should exist
    And the directory "{{repo}}/templates/go/blocks/redis" should exist
    And the directory "{{repo}}/templates/go/blocks/rabbitmq" should exist
    And the directory "{{repo}}/templates/go/blocks/worker" should exist
    And the directory "{{repo}}/templates/go/blocks/sqs" should exist
    And the directory "{{repo}}/templates/go/blocks/http-client" should exist
    And the directory "{{repo}}/templates/go/blocks/otel" should exist
    And the directory "{{repo}}/templates/go/blocks/email" should exist
    And the directory "{{repo}}/templates/go/blocks/lambda" should exist
    And the directory "{{repo}}/templates/go/blocks/s3" should exist

  @template_option_overlays
  Scenario Outline: The server option <value> has an overlay and its rest-router skill
    Then the directory "{{repo}}/templates/go/options/server/<value>" should exist
    And no file under "{{repo}}/templates/go/options/server/<value>" has the same relative path as a file under "{{repo}}/templates/go/base"
    And no file under "{{repo}}/templates/go/options/server/<value>" has the same relative path as a file under "{{repo}}/templates/go/blocks/api"
    And the file "{{repo}}/templates/go/claude/skills/options/server/<value>/rest-router.md" should exist

    Examples:
      | value |
      | fiber |
      | gin   |

  @template_lockfile_atoms
  Scenario Outline: The lockfile atom <atom> exists
    Then the file "{{repo}}/templates/go/modules/<atom>/go.mod.lock" should exist
    And the file "{{repo}}/templates/go/modules/<atom>/go.sum" should exist

    Examples:
      | atom |
      | api.auth-jwt.server-fiber |
      | api.auth-jwt.server-fiber+http-client |
      | api.auth-jwt.server-fiber+lambda |
      | api.auth-jwt.server-fiber+lambda+otel |
      | api.auth-jwt.server-gin+lambda |
      | api.auth-none.server-fiber+lambda |
      | api.auth-none.server-gin+lambda+otel |
      | api.auth-jwt.server-fiber+mysql.db-schema-external |
      | api.auth-jwt.server-fiber+mysql.db-schema-owned |
      | api.auth-jwt.server-fiber+postgres.db-schema-external |
      | api.auth-jwt.server-fiber+postgres.db-schema-owned |
      | api.auth-jwt.server-fiber+redis |
      | api.auth-jwt.server-fiber+sqs |
      | api.auth-jwt.server-fiber+s3 |
      | api.auth-jwt.server-fiber+otel+s3 |
      | api.auth-jwt.server-gin |
      | api.auth-jwt.server-gin+http-client |
      | api.auth-jwt.server-gin+mysql.db-schema-external |
      | api.auth-jwt.server-gin+mysql.db-schema-owned |
      | api.auth-jwt.server-gin+postgres.db-schema-external |
      | api.auth-jwt.server-gin+postgres.db-schema-owned |
      | api.auth-jwt.server-gin+redis |
      | api.auth-jwt.server-gin+sqs |
      | api.auth-jwt.server-gin+s3 |
      | api.auth-jwt.server-gin+otel+s3 |
      | api.auth-none.server-fiber |
      | api.auth-none.server-fiber+http-client |
      | api.auth-none.server-fiber+mysql.db-schema-external |
      | api.auth-none.server-fiber+mysql.db-schema-owned |
      | api.auth-none.server-fiber+postgres.db-schema-external |
      | api.auth-none.server-fiber+postgres.db-schema-owned |
      | api.auth-none.server-fiber+redis |
      | api.auth-none.server-fiber+sqs |
      | api.auth-none.server-gin |
      | api.auth-none.server-gin+http-client |
      | api.auth-none.server-gin+mysql.db-schema-external |
      | api.auth-none.server-gin+mysql.db-schema-owned |
      | api.auth-none.server-gin+postgres.db-schema-external |
      | api.auth-none.server-gin+postgres.db-schema-owned |
      | api.auth-none.server-gin+redis |
      | api.auth-none.server-gin+sqs |

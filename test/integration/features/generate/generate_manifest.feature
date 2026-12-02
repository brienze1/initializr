#language: en
#utf-8

@all @manifest
Feature: A generated repository records what generated it

  @manifest_default
  Scenario: The default generation writes a manifest with the version, the resolved selection and the managed files
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.created" should contain ".initializr.json"
    When I run "cat .initializr.json" in "out"
    Then the exit code should be 0
    And the stdout JSON field "schemaVersion" should be "1"
    And the stdout JSON field "initializrVersion" should be "dev"
    And the stdout JSON field "name" should be "orders"
    And the stdout JSON field "module" should be "github.com/acme/orders"
    And the stdout JSON field "language" should be "go"
    And the stdout JSON field "entrypoint" should be "api"
    And the stdout JSON array "integrations" should have 0 items
    And the stdout JSON field "options.auth" should be "jwt"
    And the stdout JSON field "options.server" should be "fiber"
    And the stdout JSON object "managed" should have the key "CLAUDE.md"
    And the stdout JSON object "managed" should have the key ".claude/skills/services.md"
    And the stdout JSON object "managed" should have the key ".claude/skills/rest-router.md"
    And the stdout JSON object "managed" should have the key ".claude/skills/speckit-plan/SKILL.md"
    And the stdout JSON object "managed" should have the key ".claude/commands/spec-task.md"
    And the stdout JSON object "managed" should have the key ".specify/scripts/bash/common.sh"
    And the stdout JSON object "managed" should have the key ".specify/templates/spec-template.md"

  @manifest_scope
  Scenario Outline: <path> is not a managed file
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    When I run "cat .initializr.json" in "out"
    Then the stdout JSON object "managed" should not have the key "<path>"

    Examples:
      | path                            |
      | go.mod                          |
      | go.sum                          |
      | Makefile                        |
      | README.md                       |
      | internal/domain/entity/item.go  |
      | specs/.gitkeep                  |
      | .specify/memory/constitution.md |
      | .initializr.json                |

  @manifest_checksums
  Scenario: Managed checksums are the sha256 of the files as written
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And I save the sha256 of the file "out/.claude/skills/services.md" as "services"
    And I save the sha256 of the file "out/.specify/scripts/bash/common.sh" as "common"
    And I save the sha256 of the file "out/.claude/commands/spec-task.md" as "spec_task"
    When I run "cat .initializr.json" in "out"
    Then the stdout JSON object "managed" key ".claude/skills/services.md" should equal the saved "services"
    And the stdout JSON object "managed" key ".specify/scripts/bash/common.sh" should equal the saved "common"
    And the stdout JSON object "managed" key ".claude/commands/spec-task.md" should equal the saved "spec_task"

  @manifest_selection
  Scenario: Integrations and chosen options are recorded with the selected blocks' skills
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with redis,postgres --server gin --auth none --dir out -o json"
    Then the exit code should be 0
    When I run "cat .initializr.json" in "out"
    Then the stdout JSON array "integrations" should have 2 items
    And the stdout JSON field "integrations.0" should be "postgres"
    And the stdout JSON field "integrations.1" should be "redis"
    And the stdout JSON field "options.server" should be "gin"
    And the stdout JSON field "options.auth" should be "none"
    And the stdout JSON object "managed" should have the key ".claude/skills/pkg-redis.md"
    And the stdout JSON object "managed" should have the key ".claude/skills/models.md"
    And the stdout JSON object "managed" should not have the key ".claude/skills/pkg-aws.md"

  @manifest_instances
  Scenario: Named database instances and per-instance options round-trip through upgrade
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with mysql:orders,postgres:billing --db-schema orders=owned --dir out -o json"
    Then the exit code should be 0
    When I run "cat .initializr.json" in "out"
    Then the stdout JSON array "integrations" should contain "mysql:orders"
    And the stdout JSON array "integrations" should contain "postgres:billing"
    And the stdout JSON field "options.db-schema" should be "orders=owned,billing=external"
    When I run initializr with args "upgrade --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.integrations" should contain "mysql:orders"
    And the stdout JSON field "result.options.db-schema" should be "orders=owned,billing=external"
    And the stdout JSON array "result.created" should have 0 items
    And the stdout JSON array "result.updated" should have 0 items
    And the stdout JSON array "result.removed" should have 0 items

  @manifest_dry_run
  Scenario: A dry run lists the manifest and writes nothing
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir preview --dry-run -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.created" should contain ".initializr.json"
    And the path "preview" should not exist

  @manifest_claude_markers
  Scenario: The generated CLAUDE.md wraps initializr's rules in markers and leaves room for project rules
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/CLAUDE.md" should contain "<!-- initializr:end -->"
    When I run "head -n 1 CLAUDE.md" in "out"
    Then the stdout should match "\A<!-- initializr:begin -->\n\z"

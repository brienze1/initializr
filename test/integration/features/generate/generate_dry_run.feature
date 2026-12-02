#language: en
#utf-8

@all @agent @dry_run
Feature: Preview a generation without writing

  @dry_run_lists_files
  Scenario: A dry run lists exactly the files a real run creates and writes nothing
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres,redis,sqs,http-client --dir preview --dry-run -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.dryRun" should be "true"
    And the stdout JSON array "result.overwritten" should have 0 items
    And the path "preview" should not exist
    And I save the stdout JSON field "result.created" as "planned"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres,redis,sqs,http-client --dir preview -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.created" should equal the saved "planned"

  @dry_run_force
  Scenario: A forced dry run on a non-empty target reports overwrites and changes nothing
    Given the file "existing/go.mod" exists with content
      """
      module example.com/old
      """
    And the file "existing/notes.txt" exists with content
      """
      keep me
      """
    And I save the content of the file "existing/go.mod" as "old_go_mod"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir existing --dry-run --force -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.dryRun" should be "true"
    And the stdout JSON array "result.overwritten" should have 1 items
    And the stdout JSON array "result.overwritten" should contain "go.mod"
    And the file "existing/go.mod" should have the saved content "old_go_mod"
    And the directory "existing" should contain only the files
      """
      go.mod
      notes.txt
      """

  @dry_run_text
  Scenario: Text-mode dry run announces what would be created
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir preview --dry-run"
    Then the exit code should be 0
    And the stdout should match "Would create \d+ files in .*preview"
    And the stdout should not match "\x1b\["
    And the path "preview" should not exist

  @dry_run_every_block
  Scenario: A dry run with every available block lists exactly the files a real run creates
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --with postgres,mysql:b,redis,sqs,http-client,rabbitmq,otel --dir preview --dry-run -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.dryRun" should be "true"
    And the path "preview" should not exist
    And the stdout JSON array "result.created" should contain "internal/infra/dependency/telemetry/tracer_provider.go"
    And the stdout JSON array "result.created" should contain "import-allowlist.txt"
    And the stdout JSON array "result.created" should contain ".claude/skills/replacing-a-client.md"
    And I save the stdout JSON field "result.created" as "planned"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --with postgres,mysql:b,redis,sqs,http-client,rabbitmq,otel --dir preview -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.created" should equal the saved "planned"

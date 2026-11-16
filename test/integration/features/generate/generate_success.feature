#language: en
#utf-8

@all @generate_success
Feature: Generate a Go repository

  @generate_api_only
  Scenario: Generates an API-only repository into an empty directory
    Given an empty directory "out/orders"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out/orders -o json"
    Then the exit code should be 0
    And the stdout JSON field "schemaVersion" should be "1"
    And the stdout JSON field "command" should be "new"
    And the stdout JSON field "result.targetDir" should be "{{root}}/out/orders"
    And the stdout JSON field "result.language" should be "go"
    And the stdout JSON field "result.entrypoint" should be "api"
    And the stdout JSON array "result.integrations" should have 0 items
    And the stdout JSON field "result.dryRun" should be "false"
    And the stdout JSON array "result.created" should contain "go.mod"
    And the stdout JSON array "result.created" should contain "CLAUDE.md"
    And the stdout JSON array "result.created" should contain "README.md"
    And the stdout JSON array "result.created" should contain "cmd/server/main.go"
    And the stdout JSON array "result.overwritten" should have 0 items
    And the file "out/orders/go.mod" should contain "module github.com/acme/orders"
    And the file "out/orders/cmd/server/main.go" should exist

  @generate_all_blocks
  Scenario: Generates a repository with every integration, listed sorted
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with sqs,postgres --with redis --with http-client --dir out/orders -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.integrations" should have 4 items
    And the stdout JSON field "result.integrations.0" should be "http-client"
    And the stdout JSON field "result.integrations.1" should be "postgres"
    And the stdout JSON field "result.integrations.2" should be "redis"
    And the stdout JSON field "result.integrations.3" should be "sqs"
    And the file "out/orders/go.mod" should exist

  @generate_default_dir
  Scenario: The target directory defaults to a folder named after the project
    When I run initializr with args "new go --name orders --module github.com/acme/orders -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.targetDir" should be "{{root}}/orders"
    And the file "orders/go.mod" should exist

  @generate_missing_parents
  Scenario: Missing parent directories of the target are created
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir a/b/c/orders -o json"
    Then the exit code should be 0
    And the file "a/b/c/orders/go.mod" should exist

  @generate_default_entrypoint
  Scenario: The entrypoint defaults to api and can be given explicitly
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api --dir explicit -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.entrypoint" should be "api"

  @generate_offline
  Scenario: Generation needs no network access
    Given the "GOPROXY" env var is set to "off"
    And the "GOFLAGS" env var is set to "-mod=mod"
    And the "HTTP_PROXY" env var is set to "http://127.0.0.1:9"
    And the "HTTPS_PROXY" env var is set to "http://127.0.0.1:9"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres,redis,sqs,http-client --dir offline -o json"
    Then the exit code should be 0
    And the file "offline/go.sum" should exist

  @generate_text_output
  Scenario: Text mode reports the created files and the next steps without colours
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir text-out"
    Then the exit code should be 0
    And the stdout should match "Created \d+ files in .*text-out"
    And the stdout should contain "Next steps:"
    And the stdout should contain "make setup"
    And the stdout should contain "make bdd"
    And the stdout should not match "\x1b\["

  @generate_file_modes
  Scenario: Generated files, directories and Spec Kit scripts get fixed permissions
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir modes -o json"
    Then the exit code should be 0
    And the path "modes/go.mod" should have mode "0644"
    And the path "modes/cmd" should have mode "0755"
    And the path "modes/.specify/scripts/bash/check-prerequisites.sh" should have mode "0755"

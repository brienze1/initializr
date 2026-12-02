#language: en
#utf-8

@all @seam
Feature: A team replaces how its clients are built by editing only the infrastructure

  @gate_full
  Scenario Outline: Replacing the database, broker, tracer and authenticated-group middleware on <server> stays in the infrastructure
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --with postgres,rabbitmq,otel --git --dir repo -o json"
    Then the exit code should be 0
    When I run "cp -R {{repo}}/test/integration/testdata/seam/<server>/. ." in "repo"
    Then the exit code should be 0
    When I run "git status --porcelain --untracked-files=all" in "repo"
    Then the exit code should be 0
    And the stdout should contain "internal/infra/dependency/database/main_db.go"
    And the stdout should contain "internal/infra/dependency/database/rabbitmq.go"
    And the stdout should contain "internal/infra/dependency/messaging/rabbitmq_item_events.go"
    And the stdout should contain "internal/infra/dependency/telemetry/tracer_provider.go"
    And the stdout should contain "internal/infra/dependency/server/router.go"
    And the stdout should contain "internal/infra/server/middleware/header_check.go"
    When I run "git status --porcelain --untracked-files=all -- . :!internal/infra/dependency :!internal/infra/server :!cmd" in "repo"
    Then the exit code should be 0
    And the stdout should be empty
    When I run "make setup" in "repo"
    Then the exit code should be 0
    When I run "make bdd" in "repo"
    Then the exit code should be 0
    When I run "make check-imports" in "repo"
    Then the exit code should be 0

    Examples:
      | server |
      | fiber  |
      | gin    |

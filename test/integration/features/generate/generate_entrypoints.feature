#language: en
#utf-8

@all @agent @entrypoints
Feature: Entrypoints are combinable

  @entrypoints_combined
  Scenario: --entrypoint api,worker generates the api and the worker in one repository
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.entrypoint" should be "api,worker"
    And the file "out/cmd/server/main.go" should exist
    And the file "out/internal/infra/server/worker/worker.go" should exist
    And the file "out/internal/infra/server/worker/scheduler.go" should exist
    And the file "out/internal/integration/entrypoint/job/count_items.go" should exist
    And the file "out/internal/infra/properties/properties.go" should contain "RUN_MODE"
    And the file "out/.claude/skills/consumers.md" should exist
    And the file "out/.claude/skills/jobs.md" should exist

  @entrypoints_normalized
  Scenario Outline: --entrypoint <given> is normalized to <normalized>
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint <given> --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.entrypoint" should be "<normalized>"

    Examples:
      | given        | normalized |
      | worker,api   | api,worker |
      | WORKER,Api   | api,worker |
      | api,api      | api        |
      | api,worker,api | api,worker |
      | ,            | api        |

  @entrypoints_worker_needs_api
  Scenario: The worker cannot be generated without the api
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint worker --dir out -o json"
    Then the exit code should be 2
    And the stdout should be empty
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.field" should be "entrypoint"
    And the stderr should contain "use --entrypoint api,worker"
    And the path "out" should not exist

  @entrypoints_invalid
  Scenario Outline: <case> in the entrypoint list is rejected on the entrypoint field
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint <entrypoints> --dir out -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.field" should be "entrypoint"
    And the stderr should match "<pattern>"
    And the path "out" should not exist

    Examples:
      | case                | entrypoints | pattern                                        |
      | an integration      | api,redis   | block [^a-z]+redis[^a-z,]+ is not an entrypoint |
      | a planned block     | api,grpc    | block [^a-z]+grpc[^a-z,]+ is planned            |
      | a runtime           | api,lambda  | block [^a-z]+lambda[^a-z,]+ is not an entrypoint |
      | an unknown block    | api,nope    | unknown block [^a-z]+nope[^a-z,]                |

  @entrypoints_worker_only_when_selected
  Scenario: Without the worker nothing of it is generated
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with rabbitmq,redis --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.entrypoint" should be "api"
    And the path "out/internal/infra/server/worker" should not exist
    And the path "out/internal/integration/entrypoint/job" should not exist
    And the path "out/internal/integration/entrypoint/consumer" should not exist
    And the path "out/pkg/errs/non_retryable_error.go" should not exist
    And the path "out/test/integration/features/worker" should not exist
    And the path "out/.claude/skills/consumers.md" should not exist
    And the path "out/.claude/skills/jobs.md" should not exist
    And the file "out/go.mod" should not contain "github.com/robfig/cron"
    And no file under "out" should match "RUN_MODE"
    And no file under "out/internal" should match "AttributesToContext"

  @entrypoints_dependencies
  Scenario: The cron dependency is required only with the worker
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --dir with -o json"
    And I run initializr with args "new go --name orders --module github.com/acme/orders --dir without -o json"
    Then the exit code should be 0
    And the file "with/go.mod" should contain "github.com/robfig/cron/v3"
    And the file "without/go.mod" should not contain "github.com/robfig/cron/v3"
    And the file "without/go.sum" should not contain "github.com/robfig/cron/v3"

  @entrypoints_run_modes
  Scenario: The worker runs per RUN_MODE and its suite covers every mode
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --with rabbitmq,redis --dir out -o json"
    Then the exit code should be 0
    And the file "out/.env.example" should contain "RUN_MODE=all"
    And the file "out/.env.example" should contain "JOB_COUNT_ITEMS_SCHEDULE="
    And the file "out/.env.example" should contain "JOB_COUNT_ITEMS_LOCK_TTL=4m"
    And the file "out/.env.example" should contain "JOB_COUNT_ITEMS_ON_LOCK_ERROR=fail-open"
    And the file "out/Makefile" should contain "RUN_MODE=api"
    And the file "out/Makefile" should contain "RUN_MODE=worker"
    And the file "out/test/integration/features/worker/worker_modes.feature" should contain "@run_mode_worker"
    And the file "out/test/integration/features/worker/worker_modes.feature" should contain "@run_mode_api"
    And the file "out/test/integration/features/worker/jobs.feature" should exist
    And the file "out/internal/integration/persistence/job_lock.go" should exist
    And the file "out/README.md" should contain "RUN_MODE"

  @entrypoints_job_lock_only_with_redis
  Scenario: The job lock exists only when redis is selected
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --dir out -o json"
    Then the exit code should be 0
    And the path "out/internal/integration/persistence/job_lock.go" should not exist
    And the path "out/internal/integration/adapter/job_lock.go" should not exist
    And the file "out/.env.example" should not contain "JOB_COUNT_ITEMS_LOCK_TTL"
    And the file "out/.env.example" should contain "JOB_COUNT_ITEMS_SCHEDULE="

  @entrypoints_default_unchanged
  Scenario: The default entrypoint is still the api alone
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.entrypoint" should be "api"
    And the path "out/internal/infra/server/worker" should not exist
    And the file "out/internal/infra/properties/properties.go" should not contain "RunMode"

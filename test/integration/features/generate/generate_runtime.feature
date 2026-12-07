#language: en
#utf-8

@all @agent @runtime
Feature: The hosting runtime is chosen independently of the entrypoints

  @runtime_lambda_api
  Scenario: --runtime lambda generates the Lambda runtime next to the api
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.runtime" should be "lambda"
    And the stdout JSON field "result.entrypoint" should be "api"
    And the file "out/cmd/server/main.go" should exist
    And the file "out/internal/infra/server/lambda/handler.go" should exist
    And the file "out/internal/infra/server/lambda/function_url.go" should exist
    And the file "out/internal/infra/server/lambda/mode.go" should exist
    And the file "out/internal/infra/dependency/server/lambda.go" should exist
    And the file "out/internal/infra/dependency/server/http_handler.go" should exist
    And the file "out/internal/infra/properties/properties.go" should contain "RUN_MODE"
    And the file "out/go.mod" should contain "github.com/aws/aws-lambda-go"
    And the file "out/test/integration/features/lambda/function_url.feature" should contain "@run_mode_lambda"
    And the file "out/test/integration/features/lambda/run_mode.feature" should exist

  @runtime_lambda_api_only
  Scenario: Without the worker the Lambda runtime has no consumer, no job and no messaging
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --dir out -o json"
    Then the exit code should be 0
    And the path "out/internal/integration/entrypoint/consumer" should not exist
    And the path "out/internal/integration/message" should not exist
    And the path "out/internal/infra/server/worker" should not exist
    And the path "out/test/integration/features/lambda/sqs_events.feature" should not exist
    And the path "out/test/integration/features/lambda/scheduled_jobs.feature" should not exist
    And the file "out/.env.example" should contain "RUN_MODE=api"
    And the file "out/internal/infra/properties/properties.go" should not contain "ItemsCommandsQueue"

  @runtime_lambda_worker
  Scenario: With the worker the Lambda runtime consumes SQS events and runs scheduled jobs
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --entrypoint api,worker --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.runtime" should be "lambda"
    And the stdout JSON field "result.entrypoint" should be "api,worker"
    And the file "out/internal/integration/entrypoint/consumer/sqs.go" should exist
    And the file "out/internal/integration/entrypoint/consumer/item.go" should exist
    And the file "out/internal/integration/message/message.go" should exist
    And the file "out/internal/infra/dependency/messaging/hooks.go" should contain "AttributesToContext"
    And the file "out/internal/infra/properties/properties.go" should contain "ITEMS_COMMANDS_QUEUE"
    And the file "out/.env.example" should contain "ITEMS_COMMANDS_QUEUE=items.commands"
    And the file "out/.env.example" should contain "RUN_MODE=all"
    And the file "out/test/integration/features/lambda/sqs_events.feature" should contain "@run_mode_lambda"
    And the file "out/test/integration/features/lambda/scheduled_jobs.feature" should contain "@run_mode_lambda"
    And the path "out/internal/integration/publisher" should not exist
    And the path "out/internal/application/usecase/publish_item_event.go" should not exist
    And the path "out/internal/integration/adapter/message_publisher.go" should not exist

  @runtime_lambda_worker_publisher
  Scenario: With a publisher the Lambda worker keeps publishing item events
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --entrypoint api,worker --with sqs --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/entrypoint/consumer/sqs.go" should exist
    And the file "out/internal/integration/publisher/sqs.go" should exist
    And the file "out/internal/application/usecase/publish_item_event.go" should exist

  @runtime_lambda_gin
  Scenario: The gin server is exposed to the Lambda runtime as an http.Handler
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --server gin --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/server/http_handler.go" should exist
    And the file "out/go.mod" should contain "github.com/gin-gonic/gin"
    And the file "out/go.mod" should not contain "github.com/gofiber/fiber"

  @runtime_default
  Scenario Outline: <case> generates no Lambda runtime
    When I run initializr with args "new go --name orders --module github.com/acme/orders <args> --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.runtime" should be "server"
    And the path "out/internal/infra/server/lambda" should not exist
    And the path "out/internal/infra/dependency/server/lambda.go" should not exist
    And the path "out/internal/infra/dependency/server/http_handler.go" should not exist
    And the path "out/test/integration/features/lambda" should not exist
    And the path "out/.claude/skills/lambda.md" should not exist
    And the file "out/go.mod" should not contain "aws-lambda-go"
    And the file "out/Makefile" should not contain "build-lambda"
    And no file under "out" should match "RUN_MODE=lambda"
    And no file under "out" should match "ModeLambda"

    Examples:
      | case                         | args                                                  |
      | the default                  |                                                       |
      | an explicit server runtime   | --runtime server                                      |
      | the worker on a server       | --entrypoint api,worker --with rabbitmq,sqs,redis     |

  @runtime_worker_server_unchanged
  Scenario: On a server the worker without a broker still has no consumer
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --dir out -o json"
    Then the exit code should be 0
    And the path "out/internal/integration/entrypoint/consumer" should not exist
    And the path "out/internal/integration/message" should not exist

  @runtime_normalized
  Scenario Outline: --runtime <given> is normalized to <normalized>
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime <given> --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.runtime" should be "<normalized>"

    Examples:
      | given  | normalized |
      | LAMBDA | lambda     |
      | Server | server     |

  @runtime_invalid
  Scenario Outline: --runtime <value> is rejected on the runtime field
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime <value> --dir out -o json"
    Then the exit code should be 2
    And the stdout should be empty
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.field" should be "runtime"
    And the stderr should contain "use one of server, lambda"
    And the path "out" should not exist

    Examples:
      | value  |
      | banana |
      | api    |
      | redis  |

  @runtime_dry_run
  Scenario: A Lambda dry run plans the runtime files and writes nothing
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --entrypoint api,worker --dir preview --dry-run -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.runtime" should be "lambda"
    And the stdout JSON array "result.created" should contain "internal/infra/server/lambda/handler.go"
    And the stdout JSON array "result.created" should contain "internal/integration/entrypoint/consumer/sqs.go"
    And the path "preview" should not exist

  @runtime_build_and_docs
  Scenario: The Lambda repository documents its run modes and builds a bootstrap
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --dir out -o json"
    Then the exit code should be 0
    And the file "out/Makefile" should contain "build-lambda:"
    And the file "out/Makefile" should contain "CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bin/bootstrap ./cmd/server"
    And the file "out/Makefile" should contain "RUN_MODE=lambda go test ./test/integration/steps/"
    And the file "out/.claude/skills/lambda.md" should exist
    And the file "out/.claude/skills/lambda.md" should contain "@run_mode_lambda"
    And the file "out/.claude/skills/lambda.md" should contain "batchItemFailures"
    And the file "out/README.md" should contain "RUN_MODE=lambda"
    And the file "out/README.md" should contain "make build-lambda"
    And the file "out/CLAUDE.md" should contain "lambda"

  @runtime_aws_endpoint
  Scenario: On Lambda the AWS endpoint defaults to the real regional endpoint
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --with sqs --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/properties/properties.go" should contain the text
      """
      getEnv("AWS_ENDPOINT_URL", "")
      """
    And the file "out/internal/infra/dependency/database/sqs.go" should contain the text
      """
      if endpoint != "" {
      """
    And the file "out/.env.example" should contain "AWS_ENDPOINT_URL=http://localhost:9324"

  @runtime_aws_endpoint_server_unchanged
  Scenario: On a server the AWS endpoint keeps its local default
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with sqs --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/properties/properties.go" should contain the text
      """
      getEnv("AWS_ENDPOINT_URL", "http://localhost:9324")
      """
    And the file "out/internal/infra/dependency/database/sqs.go" should not contain "endpoint != "

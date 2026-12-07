#language: en
#utf-8

@all @deploy
Feature: Deploy artifacts for the lambda runtime

  @deploy_absent_by_default
  Scenario: A lambda repository without --deploy has no deploy artifacts
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --dir repo -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.options.deploy" should be "none"
    And the path "repo/Dockerfile" should not exist
    And the path "repo/.dockerignore" should not exist
    And the path "repo/cloudformation" should not exist
    And the path "repo/.claude/skills/deploy-lambda-cloudformation.md" should not exist
    And the path "repo/internal/integration/entrypoint/middleware/origin_secret.go" should not exist
    And the file "repo/Makefile" should not contain "cfn-lint"
    And the file "repo/Makefile" should not contain "image:"
    And the file "repo/.gitignore" should not contain ".tools/"
    And the file "repo/.env.example" should not contain "ORIGIN_SECRET"

  @deploy_none_is_default
  Scenario: --deploy none generates exactly what omitting the option generates
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --dir implicit -o json"
    And I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --deploy none --dir explicit -o json"
    Then the exit code should be 0
    When I compare the files under "implicit" with the files of the same relative path under "explicit"
    Then the comparison should report no differences
    When I compare the files under "explicit" with the files of the same relative path under "implicit"
    Then the comparison should report no differences

  @deploy_files
  Scenario: --deploy lambda-cloudformation adds the image build, the stack, the skill and the origin check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --deploy lambda-cloudformation --dir repo -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.options.deploy" should be "lambda-cloudformation"
    And the file "repo/Dockerfile" should exist
    And the file "repo/.dockerignore" should exist
    And the file "repo/cloudformation/template/cloudformation.yml" should exist
    And the file "repo/cloudformation/parameters/dev.json" should exist
    And the file "repo/cloudformation/parameters/prod.json" should exist
    And the file "repo/.claude/skills/deploy-lambda-cloudformation.md" should exist
    And the file "repo/internal/integration/entrypoint/middleware/origin_secret.go" should exist
    And the file "repo/internal/infra/dependency/entrypoint/origin_secret.go" should exist
    And the file "repo/test/integration/features/origin/origin_secret.feature" should exist

  @deploy_dry_run
  Scenario: A dry run lists the deploy files and writes nothing
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --deploy lambda-cloudformation --dir repo --dry-run -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.created" should contain "Dockerfile"
    And the stdout JSON array "result.created" should contain ".dockerignore"
    And the stdout JSON array "result.created" should contain "cloudformation/template/cloudformation.yml"
    And the stdout JSON array "result.created" should contain "cloudformation/parameters/dev.json"
    And the stdout JSON array "result.created" should contain "cloudformation/parameters/prod.json"
    And the stdout JSON array "result.created" should contain ".claude/skills/deploy-lambda-cloudformation.md"
    And the stdout JSON array "result.created" should contain "internal/integration/entrypoint/middleware/origin_secret.go"
    And the stdout JSON array "result.created" should contain "internal/infra/dependency/entrypoint/origin_secret.go"
    And the stdout JSON array "result.created" should contain "test/integration/features/origin/origin_secret.feature"
    And the path "repo" should not exist

  @deploy_requires_lambda
  Scenario: --deploy without the lambda runtime is rejected and nothing is written
    When I run initializr with args "new go --name orders --module github.com/acme/orders --deploy lambda-cloudformation --dir repo -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.field" should be "deploy"
    And the stderr should contain "is not offered by the selected blocks"
    And the path "repo" should not exist

  @deploy_unknown
  Scenario: An unknown deploy target is rejected with the allowed values and nothing is written
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --deploy cdk --dir repo -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.field" should be "deploy"
    And the stderr should contain "unknown deploy"
    And the stderr should contain "use one of none, lambda-cloudformation"
    And the path "repo" should not exist

  @deploy_mcp
  Scenario: The MCP new tool takes deploy as an option and generates the same repository as the CLI
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/mcp", "runtime": "lambda", "options": {"deploy": "lambda-cloudformation"}}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.result.options.deploy" should be "lambda-cloudformation"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --deploy lambda-cloudformation --dir cli -o json"
    Then the exit code should be 0
    And I compare the files under "mcp" with the files of the same relative path under "cli"
    And the comparison should report no differences

  @deploy_lockfile_neutral
  Scenario: The deploy option adds no Go dependency
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --entrypoint api,worker --with sqs --dir plain -o json"
    Then the exit code should be 0
    Given I save the content of the file "plain/go.mod" as "go_mod"
    And I save the content of the file "plain/go.sum" as "go_sum"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --entrypoint api,worker --with sqs --deploy lambda-cloudformation --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/go.mod" should have the saved content "go_mod"
    And the file "repo/go.sum" should have the saved content "go_sum"

  @deploy_image
  Scenario: The image is built from scratch for arm64 with only the binary and the CA bundle
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --deploy lambda-cloudformation --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/Dockerfile" should contain "FROM --platform=$BUILDPLATFORM golang:"
    And the file "repo/Dockerfile" should contain "CGO_ENABLED=0 GOOS=linux GOARCH=arm64"
    And the file "repo/Dockerfile" should contain "lambda.norpc timetzdata"
    And the file "repo/Dockerfile" should contain "./cmd/server"
    And the file "repo/Dockerfile" should contain the text
      """
      FROM scratch
      COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
      COPY --from=build /out/bootstrap /bootstrap
      USER 65534:65534
      ENTRYPOINT ["/bootstrap"]
      """
    And the file "repo/Dockerfile" should not contain "alpine"
    And the file "repo/Dockerfile" should not contain "apk "
    And the file "repo/.dockerignore" should contain the text
      """
      .git
      .claude
      .tools
      specs
      test
      cloudformation
      coverage.out
      coverage.html
      .env
      server
      """
    And the file "repo/Makefile" should contain "docker build --platform linux/arm64 -t orders:local ."
    And the file "repo/Makefile" should contain "cfn-lint==1.61.0"
    And the file "repo/Makefile" should contain "$(MAKE) lint-template"
    And the file "repo/.gitignore" should contain ".tools/"

  @deploy_stack_always
  Scenario: The stack always holds the function, its public URL, its role and a 7-day log group
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --deploy lambda-cloudformation --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "AWS::Lambda::Function"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "PackageType: Image"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "- arm64"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "AWS::Lambda::Url"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "AuthType: NONE"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "FunctionUrlAuthType: NONE"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "InvokedViaFunctionUrl: true"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "AWS::IAM::Role"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "AWS::Logs::LogGroup"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "RetentionInDays: 7"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "RUN_MODE: lambda"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "logs:PutLogEvents"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "OriginSecretHeader:"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "NoEcho: true"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "ImageUri:"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "FunctionUrl:"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "AWS::SQS::Queue"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "AWS::Lambda::EventSourceMapping"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "AWS::DynamoDB::Table"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "AWS::S3::Bucket"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "AWS_REGION:"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "AWS_ENDPOINT_URL"
    And no file under "repo/cloudformation" should match "(?m)^\s*(Action:|Resource:|-)\s*['\x22]?\*['\x22]?\s*$"
    And no file under "repo/cloudformation" should match "(sqs|dynamodb|logs|lambda|iam):\*"

  @deploy_stack_sqs
  Scenario: The sqs block gets an events queue with a dead-letter queue and send-only access
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --with sqs --deploy lambda-cloudformation --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "ItemsEventsQueue:"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "ItemsEventsDeadLetterQueue:"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "maxReceiveCount: 5"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "SqsManagedSseEnabled: true"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "ITEMS_QUEUE_URL:"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "sqs:SendMessage"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "sqs:ReceiveMessage"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "AWS::Lambda::EventSourceMapping"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "sqs:*"

  @deploy_stack_s3
  Scenario: The s3 block gets a private retained bucket, object access for the function and the attachment settings
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --with s3 --deploy lambda-cloudformation --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "AttachmentsBucket:"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "AWS::S3::Bucket"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "DeletionPolicy: Retain"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "RestrictPublicBuckets: true"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "ObjectOwnership: BucketOwnerEnforced"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "Prefix: uploads/"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "AttachmentsCorsOrigin:"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "ATTACHMENTS_BUCKET: !Ref AttachmentsBucket"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "ATTACHMENTS_MAX_SIZE:"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "s3:PutObject"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "s3:GetObject"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "s3:DeleteObject"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "s3:ListBucket"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "s3:*"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "S3_ENDPOINT_URL"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "S3_USE_PATH_STYLE"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "AWS_ENDPOINT_URL"
    And the file "repo/cloudformation/parameters/prod.json" should contain "orders-prod-attachments"

  @deploy_stack_worker
  Scenario: The worker gets a commands queue feeding the function with partial batch failures
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --entrypoint api,worker --deploy lambda-cloudformation --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "ItemsCommandsQueue:"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "ItemsCommandsDeadLetterQueue:"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "ItemsCommandsQueueName:"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "ITEMS_COMMANDS_QUEUE:"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "AWS::Lambda::EventSourceMapping"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "ReportBatchItemFailures"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "VisibilityTimeout: 180"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "MaxValue: 30"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "sqs:ReceiveMessage"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "sqs:DeleteMessage"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "sqs:GetQueueAttributes"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "sqs:ChangeMessageVisibility"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "ItemsEventsQueue:"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "sqs:SendMessage"

  @deploy_stack_parameters_only
  Scenario Outline: A block AWS does not host here gets parameters, not resources
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --with <with> --deploy lambda-cloudformation --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "<parameter>:"
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "<env>:"
    And the file "repo/cloudformation/template/cloudformation.yml" should not contain "<resource>"

    Examples:
      | with        | parameter                | env                          | resource                    |
      | postgres    | MainDbPassword         | MAIN_DB_PASSWORD           | AWS::RDS                    |
      | mysql       | MainDbHost             | MAIN_DB_HOST               | AWS::RDS                    |
      | redis       | RedisAddr                | REDIS_ADDR                   | AWS::ElastiCache            |
      | rabbitmq    | RabbitmqUrl              | RABBITMQ_URL                 | AWS::AmazonMQ               |
      | http-client | OutboundApiUrl           | OUTBOUND_API_URL             | AWS::SQS::Queue             |
      | otel        | OtelExporterOtlpEndpoint | OTEL_EXPORTER_OTLP_ENDPOINT  | AWS::SQS::Queue             |

  @deploy_parameter_files
  Scenario Outline: Every environment's parameter file lists the parameters with secrets left empty
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --with postgres --deploy lambda-cloudformation --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/cloudformation/parameters/<env>.json" should contain the text
      """
      {"ParameterKey": "ImageUri", "ParameterValue": "
      """
    And the file "repo/cloudformation/parameters/<env>.json" should contain the text
      """
      {"ParameterKey": "FunctionName", "ParameterValue": "orders-<env>"}
      """
    And the file "repo/cloudformation/parameters/<env>.json" should contain the text
      """
      {"ParameterKey": "OriginSecret", "ParameterValue": ""}
      """
    And the file "repo/cloudformation/parameters/<env>.json" should contain the text
      """
      {"ParameterKey": "MainDbPassword", "ParameterValue": ""}
      """

    Examples:
      | env  |
      | dev  |
      | prod |

  @deploy_skill
  Scenario: The deploy skill explains retention and how to re-import a retained resource
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --deploy lambda-cloudformation --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/.claude/skills/deploy-lambda-cloudformation.md" should contain "DeletionPolicy: Retain"
    And the file "repo/.claude/skills/deploy-lambda-cloudformation.md" should contain "--change-set-type IMPORT"
    And the file "repo/.claude/skills/deploy-lambda-cloudformation.md" should contain "--resources-to-import"
    And the file "repo/.claude/skills/deploy-lambda-cloudformation.md" should contain "make image"
    And the file "repo/README.md" should contain "make image"
    And the file "repo/CLAUDE.md" should contain "deploy-lambda-cloudformation.md"

  @deploy_origin_secret
  Scenario Outline: The origin-secret check is configured and installed on <server>
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --server <server> --deploy lambda-cloudformation --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/internal/integration/entrypoint/middleware/origin_secret.go" should contain "subtle.ConstantTimeCompare"
    And the file "repo/internal/integration/entrypoint/middleware/origin_secret.go" should contain "AUT-06403"
    And the file "repo/internal/infra/server/router/router.go" should contain "originSecret"
    And the file "repo/.env.example" should contain "ORIGIN_SECRET_HEADER=X-Origin-Secret"
    And the file "repo/.env.example" should contain "ORIGIN_SECRET="
    And the file "repo/cloudformation/template/cloudformation.yml" should contain "ORIGIN_SECRET:"

    Examples:
      | server |
      | fiber  |
      | gin    |

# Contract: CloudFormation template and parameter files

File: `cloudformation/template/cloudformation.yml` (rendered from `cloudformation.yml.tmpl`), `AWSTemplateFormatVersion:
"2010-09-09"`, a neutral `Description: <project name> service on AWS Lambda`. Sections appear only for the selection
noted. All names come from parameters or `!Sub "${AWS::StackName}-…"`; ARNs use `${AWS::Partition}`,
`${AWS::Region}`, `${AWS::AccountId}`.

## Always

| Logical id | Type | Key properties |
|---|---|---|
| FunctionRole | AWS::IAM::Role | trust `lambda.amazonaws.com`; one inline policy `FunctionPolicy` holding only the statements listed below for the selection |
| FunctionLogGroup | AWS::Logs::LogGroup | `LogGroupName: !Sub /aws/lambda/${FunctionName}`, `RetentionInDays: 7` |
| Function | AWS::Lambda::Function | `FunctionName: !Ref FunctionName`, `PackageType: Image`, `Code.ImageUri: !Ref ImageUri`, `Architectures: [arm64]`, `MemorySize`, `Timeout`, `Role: !GetAtt FunctionRole.Arn`, `LoggingConfig.LogGroup: !Ref FunctionLogGroup`, `Environment.Variables` (below) |
| FunctionUrl | AWS::Lambda::Url | `AuthType: NONE`, `TargetFunctionArn: !GetAtt Function.Arn` |
| FunctionUrlPermission | AWS::Lambda::Permission | `Action: lambda:InvokeFunctionUrl`, `Principal: "*"`, `FunctionUrlAuthType: NONE` |
| FunctionUrlInvokePermission | AWS::Lambda::Permission | `Action: lambda:InvokeFunction`, `Principal: "*"`, `InvokedViaFunctionUrl: true` (AWS requires both permissions for public Function URLs created since October 2025; the condition keeps direct `Invoke` closed) |

Log statement: `logs:CreateLogStream`, `logs:PutLogEvents` on `!Sub "${FunctionLogGroup.Arn}"` (the log group ARN
ends in `:*`, which covers its streams) — the only non-specific resource form in the policy.

Environment (always): `RUN_MODE: lambda`, `SERVICE_NAME: <project name>`, `LOG_LEVEL: !Ref LogLevel`,
`ORIGIN_SECRET_HEADER`, `ORIGIN_SECRET`, `INTERNAL_API_KEY_HEADER`, `INTERNAL_API_KEY`. Never `AWS_REGION` (reserved by
Lambda) and never an endpoint override (`AWS_ENDPOINT_URL`, `*_ENDPOINT_URL`): INIT-024/025/026 default those to
empty so the SDK uses the real regional endpoints.

Outputs: `FunctionUrl` (`!GetAtt FunctionUrl.FunctionUrl`), `FunctionArn`, plus one per created resource below.

## auth=jwt

Parameters `JwksUrl`, `JwtIssuer`, `JwtAudience`, `JwksCacheTtl` (default `10m`) → `JWKS_URL`, `JWT_ISSUER`,
`JWT_AUDIENCE`, `JWKS_CACHE_TTL`.

## SQL instances (postgres / mysql, per instance, `<P>` = PascalCase of the instance env prefix)

Parameters `<P>Host`, `<P>Port` (5432/3306), `<P>User`, `<P>Password` (NoEcho, no default), `<P>Name`, `<P>Params`
→ `<PREFIX>_HOST` … `<PREFIX>_PARAMS`. No resources, no IAM.

## redis / rabbitmq / http-client / otel

`RedisAddr` → `REDIS_ADDR`; `RabbitmqUrl` (NoEcho) → `RABBITMQ_URL`; `OutboundApiUrl`, `OutboundApiTimeout` (2s) →
`OUTBOUND_API_URL`, `OUTBOUND_API_TIMEOUT`; `OtelExporterOtlpEndpoint`, `DeploymentEnvironment` →
`OTEL_EXPORTER_OTLP_ENDPOINT`, `DEPLOYMENT_ENVIRONMENT`. No resources, no IAM.

## sqs (events publisher)

| Logical id | Type | Key properties |
|---|---|---|
| ItemsEventsDeadLetterQueue | AWS::SQS::Queue | `MessageRetentionPeriod: 1209600`, `SqsManagedSseEnabled: true` |
| ItemsEventsQueue | AWS::SQS::Queue | `QueueName: !Ref ItemsEventsQueueName`, `RedrivePolicy {deadLetterTargetArn, maxReceiveCount: 5}`, `SqsManagedSseEnabled: true` |

Env `ITEMS_QUEUE_URL: !Ref ItemsEventsQueue`. IAM `sqs:SendMessage` on `!GetAtt ItemsEventsQueue.Arn`.

## worker (commands consumer on Lambda)

| Logical id | Type | Key properties |
|---|---|---|
| ItemsCommandsDeadLetterQueue | AWS::SQS::Queue | as above |
| ItemsCommandsQueue | AWS::SQS::Queue | `QueueName: !Ref ItemsCommandsQueueName`, `VisibilityTimeout: 180` (= 6 × max `Timeout`; `Timeout` has `MaxValue: 30`), redrive 5, SSE |
| ItemsCommandsEventSource | AWS::Lambda::EventSourceMapping | `EventSourceArn: !GetAtt ItemsCommandsQueue.Arn`, `FunctionName: !Ref Function`, `BatchSize: !Ref BatchSize`, `FunctionResponseTypes: [ReportBatchItemFailures]` |

Env `ITEMS_COMMANDS_QUEUE: !Ref ItemsCommandsQueueName` (the queue name; compared verbatim with the record's
`eventSourceARN` queue name). IAM `sqs:ReceiveMessage`, `sqs:DeleteMessage`, `sqs:GetQueueAttributes`,
`sqs:ChangeMessageVisibility` on `!GetAtt ItemsCommandsQueue.Arn`. The `Timeout` parameter declares `MinValue: 1`, `MaxValue: 30` in every
rendered template (one declaration for all selections), which keeps `VisibilityTimeout: 180` ≥ 6 × `Timeout`.

## dynamodb (per instance; plain `--with dynamodb` = instance `main`; `<T>` = Title of the instance)

| Logical id | Type | Key properties |
|---|---|---|
| `<T>Table` | AWS::DynamoDB::Table | `TableName: !Ref <T>DynamodbTable`, `BillingMode: PAY_PER_REQUEST`, `AttributeDefinitions` PK, SK, GSI1PK, GSI1SK (all `S`), `KeySchema` PK HASH / SK RANGE, `GlobalSecondaryIndexes: [{IndexName: GSI1, KeySchema GSI1PK HASH / GSI1SK RANGE, Projection ALL}]`, `TimeToLiveSpecification {AttributeName: ttl, Enabled: true}`, `DeletionProtectionEnabled: true`, `PointInTimeRecoverySpecification.PointInTimeRecoveryEnabled: true`, `SSESpecification.SSEEnabled: true`; resource attributes `DeletionPolicy: Retain`, `UpdateReplacePolicy: Retain` |

Env `<NAME>_DYNAMODB_TABLE: !Ref <T>DynamodbTable`, `<NAME>_DYNAMODB_REGION: !Ref AWS::Region`; no
`<NAME>_DYNAMODB_ENDPOINT_URL`. IAM `dynamodb:GetItem`, `PutItem`, `UpdateItem`, `DeleteItem`, `Query`,
`DescribeTable` on `!GetAtt <T>Table.Arn` and `!Sub "${<T>Table.Arn}/index/*"` (INIT-025 contract: GetItem,
UpdateItem, Query on GSI1, TransactWriteItems of Put/Update/Delete, DescribeTable for the health check).

## s3 (`AttachmentsBucket`; INIT-026 contract: one bucket per service, no instances)

| Logical id | Type | Key properties |
|---|---|---|
| AttachmentsBucket | AWS::S3::Bucket | `BucketName: !Ref AttachmentsBucketName`, `PublicAccessBlockConfiguration` (all four `true`), `BucketEncryption` SSE `AES256`, `OwnershipControls` `BucketOwnerEnforced`, `LifecycleConfiguration` rules: expire prefix `uploads/` after 1 day, abort incomplete multipart uploads after 1 day; `DeletionPolicy: Retain`, `UpdateReplacePolicy: Retain` |
| AttachmentsBucketPolicy | AWS::S3::BucketPolicy | Deny `s3:*` when `aws:SecureTransport` is `false`, on the bucket and `bucket/*` |

Env `ATTACHMENTS_BUCKET: !Ref AttachmentsBucketName`, `S3_ENDPOINT_URL: !Sub "https://s3.${AWS::Region}.${AWS::URLSuffix}"`
(INIT-026 keeps a localhost default for this service-specific variable, so the stack sets the real regional endpoint;
presigned URLs then carry the regional host), `S3_USE_PATH_STYLE: "false"`. The TTL/size/content-type settings keep
their application defaults (not parameters). IAM: `s3:GetObject`, `s3:PutObject`, `s3:DeleteObject` on
`${AttachmentsBucket.Arn}/uploads/*` and `${AttachmentsBucket.Arn}/items/*` (the only key prefixes INIT-026 writes);
`s3:ListBucket` on `!GetAtt AttachmentsBucket.Arn` without condition (needed for `HeadObject` to return 404 rather
than 403). Covers presigned PUT/GET, Head, same-bucket Copy (Get on source + Put on target) and Delete.

## Parameter files

`cloudformation/parameters/dev.json`, `prod.json`: every parameter of the rendered template, as a JSON array with one
object per line, written exactly `{"ParameterKey": "<key>", "ParameterValue": "<value>"}` (comma after every object
but the last, `[` and `]` on their own lines); values: `ImageUri` =
`<account-id>.dkr.ecr.<region>.amazonaws.com/<project>:<tag>` placeholder text, `FunctionName` = `<project>-<env>`,
queue/table/bucket names = `<project>-<env>-<suffix>`, numeric defaults as in the template, `LogLevel` `DEBUG` (dev) /
`INFO` (prod), every `NoEcho` value `""`.

## Lint

`cfn-lint cloudformation/template/cloudformation.yml` exits 0 (no errors, no warnings) for every gated selection.

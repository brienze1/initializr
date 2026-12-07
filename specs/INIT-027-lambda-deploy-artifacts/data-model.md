# Data model: INIT-027

No persisted data. The "entities" are the catalog option and the generated artifacts.

## Catalog option `deploy` (on the `lambda` runtime block, `templates/go/catalog.json`)

| Field | Value |
|---|---|
| name | `deploy` |
| description | `Deploy artifacts: none, or a container image build plus a CloudFormation stack (lambda-cloudformation)` |
| default | `none` |
| values | `none`, `lambda-cloudformation` |
| perInstance | false |

Validation (existing): offered only when runtime `lambda` is selected; value must be one of `values`.

## Template parameters (cloudformation.yml)

| Parameter | Type | Default | NoEcho | Present when |
|---|---|---|---|---|
| ImageUri | String | — | no | always |
| FunctionName | String | — | no | always |
| MemorySize | Number | 512 | no | always |
| Timeout | Number (1–30) | 30 | no | always |
| LogLevel | String (`DEBUG,INFO,WARN,ERROR`) | INFO | no | always |
| OriginSecretHeader | String | X-Origin-Secret | no | always |
| OriginSecret | String | "" | yes | always |
| InternalApiKeyHeader | String | X-Api-Key | no | always (api) |
| InternalApiKey | String | — | yes | always (api) |
| JwksUrl, JwtIssuer, JwtAudience, JwksCacheTtl | String | — / "" / "" / 10m | no | auth=jwt |
| `<Db>Host`, `<Db>Port`, `<Db>User`, `<Db>Name`, `<Db>Params` | String | port 5432/3306 | no | per SQL instance |
| `<Db>Password` | String | — | yes | per SQL instance |
| RedisAddr | String | — | no | redis |
| RabbitmqUrl | String | — | yes | rabbitmq |
| OutboundApiUrl, OutboundApiTimeout | String | — / 2s | no | http-client |
| OtelExporterOtlpEndpoint, DeploymentEnvironment | String | — | no | otel |
| ItemsCommandsQueueName | String, pattern `^[A-Za-z0-9_-]{1,80}$` | — | no | worker |
| BatchSize | Number | 10 | no | worker |
| ItemsEventsQueueName | String, same pattern | — | no | sqs |
| `<T>DynamodbTable` (e.g. `MainDynamodbTable`) | String | — | no | dynamodb (one per instance) → `<NAME>_DYNAMODB_TABLE` |
| AttachmentsBucketName | String | — | no | s3 → `ATTACHMENTS_BUCKET` |

`<Db>` is the instance's environment prefix in PascalCase (`MAIN_DB` → `MainDb` for an unnamed instance, `ORDERS_DB` →
`OrdersDb` for `postgres:orders`), matching
`[[.Env]]` in `.env.example.tmpl`. Every parameter maps to exactly one function environment variable whose name is
the `.env.example` key (e.g. `OrdersDbPassword` → `ORDERS_DB_PASSWORD`). Other `.env.example` keys keep their
application defaults and are not parameters (`PORT`, `SHUTDOWN_TIMEOUT`, pool sizes, worker tuning).

## Resources

| Logical id | Type | Present when | Retained |
|---|---|---|---|
| FunctionRole | AWS::IAM::Role | always | no |
| FunctionLogGroup | AWS::Logs::LogGroup (7 days) | always | no |
| Function | AWS::Lambda::Function (Image, arm64) | always | no |
| FunctionUrl | AWS::Lambda::Url (AuthType NONE) | always | no |
| FunctionUrlPermission, FunctionUrlInvokePermission | AWS::Lambda::Permission | always | no |
| ItemsEventsQueue, ItemsEventsDeadLetterQueue | AWS::SQS::Queue | sqs | no |
| ItemsCommandsQueue, ItemsCommandsDeadLetterQueue | AWS::SQS::Queue | worker | no |
| ItemsCommandsEventSource | AWS::Lambda::EventSourceMapping | worker | no |
| `<T>Table` (e.g. `MainTable`) | AWS::DynamoDB::Table | dynamodb, per instance | **yes** |
| AttachmentsBucket, AttachmentsBucketPolicy | AWS::S3::Bucket / BucketPolicy | s3 | **yes** (bucket) |

## Origin-secret settings (generated properties)

`OriginSecret { Header string (ORIGIN_SECRET_HEADER, default "X-Origin-Secret"); Value string (ORIGIN_SECRET,
default "") }` — empty `Value` disables the check.

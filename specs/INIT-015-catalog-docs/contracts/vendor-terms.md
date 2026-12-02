# Contract: vendor-term fixture and scan step

## Step

`^no file under "([^"]*)" should contain a vendor term not allowed by "([^"]*)"$`

- Arg 1: directory relative to the scenario root. Arg 2: comma-separated selection tokens (`server=fiber,auth=jwt` for
  the default; add block ids, families and option values as selected; empty segments ignored).
- Scans every regular text file except `go.mod`, `go.sum` and `.git/**` (a file containing a NUL byte is binary and
  skipped); whole-word (`\b<term>\b`), case-sensitive.
- Fails listing every `path:line: term` not allowed and not exempt.

## Exemptions (the complete list)

| Path | Terms | Why |
|---|---|---|
| `.specify/**` | Docker, docker | upstream Spec Kit generic container-tool mentions |
| `.claude/skills/speckit-*/**` | Docker, docker | same |
| `README.md` | Docker, docker, docker-compose | local tooling instructions |
| `Makefile` | docker | `compose-up`/`compose-down` targets |
| `docker-compose.yml` | Docker, docker | tooling file (vendor service images there belong to selected blocks anyway) |

## Terms (minimum set; tokens in parentheses)

Redis, redis, miniredis (redis) · AWS, Aws, aws, SQS, Sqs, sqs, SNS, S3, localstack (sqs) · RabbitMQ, Rabbitmq,
rabbitmq, AMQP, amqp (rabbitmq) · Postgres, PostgreSQL, postgres (postgres) · MySQL, Mysql, mysql (mysql) · GORM, gorm,
SQLite, sqlite (sql) · OpenTelemetry, otel, OTLP (otel) · Fiber, fiber (server=fiber) · Gin, gin (server=gin) ·
jwx, JWKS (auth=jwt) · always denied: DynamoDB, dynamodb, MongoDB, mongo, Rekognition, SES, SecretsManager,
secretsmanager, Kafka, kafka, Datadog, NewRelic, Jaeger, Zipkin, Honeycomb, Azure, GCP, testcontainers.

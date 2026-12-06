# Contract: generated Lambda runtime behaviour

## Run modes and build

- `RUN_MODE=lambda` → `lambda.StartWithOptions(handler, WithContext, WithEnableSIGTERM(lifecycle shutdown))`.
  The HTTP listener, cron scheduler and broker consumers do not start.
- An unknown mode → startup error `invalid RUN_MODE "<m>": use api or lambda` without worker, or
  `use api, worker, all or lambda` with worker.
- `make build-lambda` → `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bin/bootstrap ./cmd/server`.

## Function URL (payload v2)

| Event field | `http.Request` |
|---|---|
| `requestContext.http.method` | Method |
| `rawPath` + `rawQueryString` | URL |
| `headers` | Header (values as given; comma-joined values stay one value) |
| `cookies[]` | one `Cookie` header joined with `; ` |
| `body` (+`isBase64Encoded`) | Body (decoded) |
| `requestContext.http.sourceIp` | RemoteAddr |

| Response | Event field |
|---|---|
| status | `statusCode` |
| headers (several values) | `headers` joined with `, `; `Set-Cookie` values → `cookies[]` |
| body | `body`; base64 + `isBase64Encoded: true` unless the content type is `text/*`, JSON, XML, JavaScript or `+json`/`+xml` (or empty, with a valid UTF-8 body) |

## SQS (worker only)

- A record whose `eventSourceARN` queue name equals `ITEMS_COMMANDS_QUEUE` goes to the `item.create` consumer.
  The body is the payload JSON, the type is `messageAttributes.type.stringValue`, and the other String attributes go
  to the context hook.
- Records are processed one at a time in event order; an empty batch returns no failures.
- The response is `{"batchItemFailures":[{"itemIdentifier":"<messageId>"}...]}` listing every record that failed:
  handler error (retryable or not), undecodable body, unsupported type or unknown queue.
- Redrive: the deploying stack sets `ReportBatchItemFailures` and a DLQ (INIT-027).

## Scheduled (worker only)

- `{"job":"count-items"}` → `Worker.RunJob(ctx, "count-items")`. Success → `null` result; job error → invocation error;
  lock held (redis) → success, with status `skipped`.
- An unknown job → invocation error `unknown job "<name>"`.

## Unsupported

Any other payload, or an SQS or job event without worker → invocation error `unsupported event`.

## AWS endpoint

Under lambda, `AWS_ENDPOINT_URL` defaults to `""`. AWS client getters set a custom endpoint only when it is
non-empty.

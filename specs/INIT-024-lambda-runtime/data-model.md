# Data Model: Lambda runtime (INIT-024)

## initializr domain

### Block (extended)

| Field | Type | Change |
|---|---|---|
| Kind | `enums.BlockKind` | new value `runtime` (`blockkind.Runtime`) |
| FamilyRequires | `[]string` | new: block ids that must also be selected for this block's `Family` to join the selection |

Rule: `IsRuntime()` ⇔ `Kind == runtime`.

### GenerationRequest (extended)

| Field | Type | Rule |
|---|---|---|
| Runtime | `string` | normalized lower-case and trimmed; empty → `server` |

Validation, in order, all on field `runtime` (`FieldRuntime`):

1. `server` → valid, and no runtime block is selected.
2. An unknown id, or an id that is not a runtime block → `unknown runtime "<v>": use one of server, <available
   runtime ids…>`.
3. A planned runtime block → `block "<id>" is planned and not available yet`.
4. The runtime block's `requires` must be selected → `runtime "<id>" needs "<req>": use --entrypoint <req>` (only
   reachable with future non-api entrypoints).

The runtime block takes part in `selectedBlocks` (options, option validation), `selects`, `families` (honouring
`FamilyRequires`) and `pairings`.

### GenerationResult / GenerationPlan

`Runtime string`, copied from the request; the JSON result always reports it.

## Catalog row

```json
{
  "id": "lambda",
  "kind": "runtime",
  "status": "available",
  "requires": ["api"],
  "family": "messaging",
  "familyRequires": ["worker"],
  "description": "Runs the service on AWS Lambda: Function URL requests, and with worker SQS events and scheduled jobs, from one binary selected by RUN_MODE=lambda",
  "options": [],
  "skills": ["lambda.md"]
}
```

## Generated repo

- **Run mode**: `api` | `worker` | `all` | `lambda`. The allowed set depends on the selection: `api, lambda` without
  worker, `api, worker, all, lambda` with worker. The default is `api` without worker and `all` with worker.
- **Lambda event**: one of the three shapes below.
  - A Function URL v2 request. It must have `requestContext.http.method`.
  - An SQS event. It must have `Records[].eventSource = "aws:sqs"`.
  - A job input `{"job": string}`.
- **Batch response**: `{"batchItemFailures": [{"itemIdentifier": messageId}]}`.

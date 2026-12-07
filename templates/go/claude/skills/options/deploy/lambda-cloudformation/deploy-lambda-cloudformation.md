---
name: Deploy on AWS Lambda with CloudFormation
description: This skill should be used when building the container image, changing the CloudFormation stack in cloudformation/, adding a resource, environment variable or IAM permission for a new integration, deploying an environment, or recovering a retained table or bucket after a stack was deleted.
version: 1.0.0
---

# Deploy on AWS Lambda with CloudFormation

The service ships as one container image and one CloudFormation stack per environment. Everything account-specific
(image, names, secrets, endpoints of services hosted elsewhere) is a stack parameter; nothing in the repository names an
account, a company or a domain.

## The pieces

| File | What it is |
|---|---|
| `Dockerfile` | Two stages. A Go builder compiles a static `bootstrap` for `linux/arm64` (`CGO_ENABLED=0`, `-tags "lambda.norpc timetzdata"`, so time zones are inside the binary). The final stage is `FROM scratch` with only the CA bundle (the AWS SDK speaks TLS) and the binary, running as user `65534:65534`. |
| `.dockerignore` | Keeps tests, specs, skills, the stack and local files out of the build context. |
| `cloudformation/template/cloudformation.yml` | The stack: the function (`PackageType: Image`, `arm64`), its Function URL (`AuthType: NONE`) with the two permissions AWS requires for a public URL, the execution role, the log group (7 days), and one section per selected block. |
| `cloudformation/parameters/<env>.json` | Every parameter of the template for one environment, one `{"ParameterKey": …, "ParameterValue": …}` per line. Secrets (`NoEcho` parameters) stay `""` here and are passed at deploy time. |

A scratch image has no shell and no Lambda Runtime Interface Emulator: you cannot `docker run` it as a Lambda locally.
Run the service locally with `make run` (`RUN_MODE=api`), and test the Lambda handler with the `RUN_MODE=lambda` BDD pass
(`make bdd`), which feeds it synthesized events in-process.

## Build, push, deploy

```sh
make image                                    # docker build --platform linux/arm64 -t <name>:local .
docker tag <name>:local <registry>/<name>:<tag>
docker push <registry>/<name>:<tag>
aws cloudformation deploy \
  --stack-name <name>-<env> \
  --template-file cloudformation/template/cloudformation.yml \
  --parameter-overrides file://cloudformation/parameters/<env>.json ImageUri=<registry>/<name>:<tag> \
  --capabilities CAPABILITY_IAM
aws cloudformation describe-stacks --stack-name <name>-<env> --query "Stacks[0].Outputs"
```

The image must live in a private registry of the same account and region as the function (Lambda pulls only from
there). `make validate` runs `make lint-template` (`cfn-lint`, installed into `.tools/` by `make setup`): keep it clean,
warnings included.

## Changing the stack

- **New environment variable**: add a parameter (`NoEcho: true` when it is a secret), pass it in `Function` →
  `Environment.Variables`, add it to every file under `cloudformation/parameters/` and to `.env.example`. Never set
  `AWS_REGION` (Lambda sets it) and never an endpoint override (`AWS_ENDPOINT_URL`, `*_ENDPOINT_URL`) unless the
  client defaults to a local emulator: unset, the SDK uses the regional endpoint.
- **New AWS resource**: add the resource, its outputs, and a statement in `FunctionRole` → `FunctionPolicy` that
  names the exact actions on that resource's ARN. Never `"*"` as an action or a resource, never `service:*`.
- **Queues**: every queue has a dead-letter queue (`maxReceiveCount: 5`). A queue that feeds the function through an
  event source mapping keeps `VisibilityTimeout` at least six times the function's maximum `Timeout`, and the mapping
  sets `FunctionResponseTypes: [ReportBatchItemFailures]` because the handler reports each failed record.
- **Buckets**: private (every public-access block on, `BucketOwnerEnforced`, SSE), `DeletionPolicy: Retain` and
  `UpdateReplacePolicy: Retain` so deleting the stack never deletes data. The role gets object actions on
  `<bucket arn>/*` and `s3:ListBucket` on the bucket itself (without it a missing object reads as 403, not 404). A
  bucket that receives uploads from a browser through presigned urls declares CORS for its client's origin, and a
  lifecycle rule expires staged uploads that were never confirmed.
- **Behind a CDN**: the Function URL is public. Set `OriginSecret` (and `OriginSecretHeader`, default
  `X-Origin-Secret`); the CDN adds that header to every origin request and the function answers 403 to any request
  without it. Empty disables the check.

## The origin-secret check

`internal/integration/entrypoint/middleware/origin_secret.go` (`NewOriginSecretMiddleware`) is installed by the router
with `app.Use`, right before CORS, so it guards every route, `/health` included. It reads `ORIGIN_SECRET_HEADER` and
`ORIGIN_SECRET` on every request through `properties.Properties()` (the BDD suite changes them per scenario), compares
in constant time, and answers `403` with `AUT-06403` itself, because no group error handler runs that early. It never
logs or echoes the secret or the received header. `test/integration/features/origin/origin_secret.feature` covers it;
`resetEnv` clears the secret before every scenario so the rest of the suite runs with the check disabled.

## Retained data

Tables and buckets hold data that must outlive a stack. Every one of them carries:

```yaml
DeletionPolicy: Retain
UpdateReplacePolicy: Retain
```

and DynamoDB tables also `DeletionProtectionEnabled: true`. Deleting the stack, or a change that would replace the
resource, leaves the table or bucket in the account with its data. Queues, the log group, the role and the function are
not retained: they hold nothing that cannot be recreated.

### Re-importing a retained table or bucket

When a stack is recreated (or a deletion left a retained resource behind), the new stack cannot create a resource whose
name is taken. Import the existing one instead of renaming it:

1. Deploy the stack **without** the retained resource and without anything referencing it (comment out the resource,
   its IAM statement, its environment variables and its outputs), or skip this step if the stack does not exist yet
   and you import into a new stack (`--change-set-type IMPORT` can create it).
2. Write the resources to import, one entry per resource, with its logical id and physical identifier:

   ```json
   [
     {"ResourceType": "AWS::DynamoDB::Table", "LogicalResourceId": "MainTable", "ResourceIdentifier": {"TableName": "<name>-<env>-main"}},
     {"ResourceType": "AWS::S3::Bucket", "LogicalResourceId": "AttachmentsBucket", "ResourceIdentifier": {"BucketName": "<name>-<env>-attachments"}}
   ]
   ```

3. Restore the resource in the template (only the resource and its `DeletionPolicy`/`UpdateReplacePolicy` — the import
   change set may not add or change anything else) and create the import change set:

   ```sh
   aws cloudformation create-change-set \
     --stack-name <name>-<env> \
     --change-set-name import-retained \
     --change-set-type IMPORT \
     --resources-to-import file://resources-to-import.json \
     --template-body file://cloudformation/template/cloudformation.yml \
     --parameters file://cloudformation/parameters/<env>.json \
     --capabilities CAPABILITY_IAM
   aws cloudformation describe-change-set --stack-name <name>-<env> --change-set-name import-retained
   aws cloudformation execute-change-set --stack-name <name>-<env> --change-set-name import-retained
   ```

4. Deploy the full template again (`aws cloudformation deploy …`) to restore the IAM statement, environment variables
   and outputs that reference the imported resource.

The template's properties of an imported resource must match the real resource; run
`aws cloudformation detect-stack-drift` afterwards and align the template with whatever drifted.

# Quickstart: validating INIT-027

Prerequisites: INIT-024 merged on `main`; Go toolchain; `python3`; Docker with BuildKit (for the image steps).

## 1. initializr's own suite

```bash
make bdd TAG=@deploy            # generate_deploy.feature — option, files, content, retention, IAM, secrets
make bdd TAG=@vendor_neutrality # includes the lambda-cloudformation row
make bdd TAG=@golden            # default output unchanged
make bdd TAG=@lambda_deploy_gate   # setup + validate (cfn-lint) + bdd + docker build for the @gate row
make gate-full                  # the @gate_full rows, before merging
```

## 2. By hand

```bash
initializr new go --name orders --module github.com/acme/orders \
  --runtime lambda --entrypoint api,worker --with sqs --deploy lambda-cloudformation --dir /tmp/orders
cd /tmp/orders
make setup          # also creates .tools/cfn-lint
make validate       # ends with lint-template: cfn-lint exits 0
make bdd            # includes features/origin/origin_secret.feature
make image          # docker build --platform linux/arm64 -t orders:local .
docker image inspect orders:local --format '{{.Architecture}} {{.Config.User}} {{json .Config.Entrypoint}}'
# → arm64 65534:65534 ["/bootstrap"]
git status --porcelain   # empty
```

Expected failures:

```bash
initializr new go --name x --module github.com/acme/x --deploy lambda-cloudformation -o json
# → validation error, field "deploy": option "deploy" is not offered by the selected blocks
initializr new go --name x --module github.com/acme/x --runtime lambda --deploy cdk -o json
# → unknown deploy "cdk": use one of none, lambda-cloudformation
```

Contracts: [cli-option](contracts/cli-option.md), [container-image](contracts/container-image.md),
[cloudformation-template](contracts/cloudformation-template.md), [origin-secret](contracts/origin-secret.md).

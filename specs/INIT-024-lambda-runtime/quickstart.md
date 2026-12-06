# Quickstart: validating the Lambda runtime

Prerequisites: Go 1.25, a built initializr (`make build`).

1. Catalog: run `./initializr catalog --output json | jq '.languages[0].blocks[] | select(.id=="lambda")'`. It should
   show `kind: runtime`, `status: available`.
2. Dry run: `./initializr new go --name orders --module github.com/acme/orders --runtime lambda --dry-run --output json`
   should report `"runtime": "lambda"` and list `internal/infra/server/lambda/handler.go`.
3. Generate and gate:
   ```
   ./initializr new go --name orders --module github.com/acme/orders --runtime lambda --entrypoint api,worker --with redis --dir /tmp/orders
   cd /tmp/orders && make setup && make validate && make bdd && make build-lambda
   ```
   Expect green validation. `make bdd` runs the default, `api`, `worker` and `lambda` passes, and `bin/bootstrap`
   exists (`file bin/bootstrap` reports an ARM aarch64 ELF).
4. Default untouched: run `make bdd TAG=@golden` in initializr. It should pass.
5. initializr suite: `make bdd TAG=@runtime`, then `make bdd`, then `make gate-full`.

See [contracts/cli-runtime.md](contracts/cli-runtime.md) and
[contracts/generated-lambda.md](contracts/generated-lambda.md) for the exact behaviour.

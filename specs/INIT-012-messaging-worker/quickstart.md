# Quickstart: validate INIT-012

## initializr

```bash
make build
./initializr catalog -o json | jq '.result.languages[0].blocks[] | select(.id=="worker" or .id=="rabbitmq")'
./initializr new go --name orders --module github.com/acme/orders --entrypoint worker,api --with rabbitmq,redis --dir /tmp/w -o json | jq .result.entrypoint   # "api,worker"
./initializr new go --name orders --module github.com/acme/orders --entrypoint worker --dir /tmp/x -o json   # validation error, field entrypoint
make bdd-fast                 # catalog, generate_entrypoints, generate_messaging, selection, mcp, golden
make bdd TAG=@gate            # includes --with rabbitmq and --entrypoint api,worker --with rabbitmq,redis
make gate-full
```

Expected: every scenario green; the golden scenario passes without regenerating the golden files.

## A generated repo

```bash
cd /tmp/w
make setup && make validate && make bdd && make unit   # in-memory only, no container
RUN_MODE=worker go run ./cmd/server                    # needs a local RabbitMQ (docker compose up) — manual only
curl localhost:8080/health                             # {"status":"ok","mode":"worker","consumers":{...},"jobs":{...}}
```

The manual run is optional; the gate proves the behaviour in-process.

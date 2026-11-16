# Quickstart: validate INIT-001 end to end

## Prerequisites

- Go (version per `go.mod`), `make`.
- Network access for the generated repo's first `go mod download` (generation itself is offline).
- Optional: a container runtime, only to try `make compose-up` in a generated repo.

## 1. Build and check initializr

```bash
make setup          # tools: goimports, betteralign, deadcode
make validate       # includes BDD, the @skill_drift check and the @gate matrix
make bdd-fast       # inner loop: everything except @gate
```

## 2. Discover (agent path)

```bash
go run ./cmd/initializr catalog -o json | jq '.result.languages[0].blocks[] | {id, kind, status}'
```

Expect `api`, `postgres`, `redis`, `sqs`, `http-client` as `available`; consumers/grpc/cli/lambda as `planned`.

## 3. Dry run

```bash
go run ./cmd/initializr new go --name orders --module github.com/acme/orders \
  --with postgres,redis,sqs,http-client --dir /tmp/orders --dry-run -o json | jq '.result.created | length'
test ! -e /tmp/orders && echo "nothing written"
```

## 4. Generate and prove green on arrival

```bash
go run ./cmd/initializr new go --name orders --module github.com/acme/orders \
  --with postgres,redis,sqs,http-client --dir /tmp/orders -o json
cd /tmp/orders && make setup && make validate && make bdd && make unit
cp go.mod /tmp/go.mod.before && cp go.sum /tmp/go.sum.before && go mod tidy
diff go.mod /tmp/go.mod.before && diff go.sum /tmp/go.sum.before && echo "tidy is a no-op"
```

## 5. Selection is exact

```bash
go run ./cmd/initializr new go --name lean --module github.com/acme/lean --dir /tmp/lean
ls /tmp/lean/docker-compose.yml 2>/dev/null || echo "no compose (no deps selected)"
ls /tmp/lean/.claude/skills | grep -E 'mock-redis|mock-sqs|persistence' || echo "no unselected skills"
```

## 6. Errors are structured

```bash
go run ./cmd/initializr new go --name orders --module github.com/acme/orders --with grpc -o json; echo "exit=$?"
# stderr: {"schemaVersion":"1","command":"new","error":{"class":"invalid_input",…,"field":"with"}}  exit=2
go run ./cmd/initializr new go --name orders --module github.com/acme/orders --dir /tmp/orders -o json; echo "exit=$?"
# exit=3 (target_conflict)
```

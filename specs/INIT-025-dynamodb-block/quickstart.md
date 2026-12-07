# Quickstart: validating the DynamoDB block (INIT-025)

Prerequisites: Go toolchain, `make`, repository built from the `init-025` branch. No Docker, no AWS account.

## 1. initializr's own suite

```bash
make bdd TAG=@dynamodb          # generation, layout, scope guard, skills, errors
make bdd TAG=@catalog           # dynamodb listed with instances
make bdd TAG=@vendor_neutrality # dynamodb terms only where selected
make bdd TAG=@golden            # default output unchanged
make bdd TAG=@skill_drift       # dynamodb skills synced into .claude/skills
make bdd                             # includes the --with dynamodb @gate example
make gate-full                       # the five @gate_full dynamodb mixes
```

Expected: all green.

## 2. A generated repository by hand

```bash
initializr new go --name orders --module github.com/acme/orders --with dynamodb --dir /tmp/ddb -o json
cd /tmp/ddb && make setup && make validate && make bdd && make unit
git init -q && git add -A && make validate && git status --porcelain   # empty
go mod tidy && git diff --exit-code go.mod go.sum                      # no change
```

Expected: `make bdd` runs `features/items/items_dynamodb.feature` and `features/health/health.feature` against the
in-memory fake; no container starts.

## 3. Mixed and named selections

```bash
initializr new go --name orders --module github.com/acme/orders --with dynamodb:orders,postgres:catalog --dir /tmp/mix -o json
grep -n "GetOrdersDynamoDb" /tmp/mix/internal/infra/dependency/integration/item_persistence.go
ls /tmp/mix/internal/infra/dependency/database/   # orders_dynamodb.go, catalog_db.go
initializr new go --name orders --module github.com/acme/orders --with dynamodb,postgres --dir /tmp/bad -o json  # exit != 0, "would both be the instance"
```

## 4. Lockfiles

```bash
make templates-gomod
ls templates/go/modules | grep dynamodb   # +dynamodb per base, +dynamodb+otel pairs
```

Expected outcomes are specified in [contracts/cli-selection.md](contracts/cli-selection.md),
[contracts/generated-api.md](contracts/generated-api.md) and [contracts/fake-and-skills.md](contracts/fake-and-skills.md).

# Quickstart: validate INIT-022

## Prerequisites

`make setup` done in initializr; Go toolchain on PATH.

## Skill text

```bash
go build -o initializr ./cmd/initializr
./initializr new go --name orders --module github.com/acme/orders --dir /tmp/init022/out -o json
./initializr new go --name orders --module github.com/acme/orders --with postgres --dir /tmp/init022/pg -o json
grep -n 'Rule 14: Locking' /tmp/init022/out/.claude/skills/persistence.md          # present
grep -rn 'ForUpdate' /tmp/init022/pg/.claude/skills/models.md                        # nothing
grep -n '\*\*Locks\*\*' /tmp/init022/out/.claude/commands/refactor-diff.md .claude/commands/refactor-diff.md
```

Expected: every phrase of `contracts/skill-text.md` is present / absent as listed.

## Shipped check

```bash
cd /tmp/init022/out && go test ./test/unit/application/ -count=1        # ok
# add a service that finds before it locks (see contracts/lock-first-check.md) → FAIL naming the file
```

## Suites

```bash
make sync-skills                 # .claude/skills identical to templates
make bdd TAG=@locking_rules      # new workspace scenarios
make bdd TAG=@lock_first_gate    # shipped check red/green in a generated repo
make bdd-fast && make bdd && make gate-full && make validate
```

Golden data: regenerate `test/integration/testdata/golden/default.sha256` and `default.files` from a default
`new go --name orders --module github.com/acme/orders` (see `golden_output.feature` for the exact commands).

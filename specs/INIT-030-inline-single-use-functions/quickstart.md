# Quickstart: validating INIT-030

Prerequisites: Go toolchain, the repository at branch `init-030`, `make setup` done.

## 1. initializr itself

```bash
make build
make bdd TAG=@single_use_self                         # shipped check run over a copy of initializr: clean
make bdd TAG=@skill_drift                             # .claude/skills matches templates
```

Expected: all green. The scenario's failure case adds a single-use function to the copy and expects
`<path>:<line>: <name> is called from one place; write it inline (architecture.md principle 12)`.

## 2. A generated repository

```bash
./initializr new go --name orders --module github.com/acme/orders --dir /tmp/orders -o json
cd /tmp/orders
go test ./test/unit/... -count=1 -v                   # TestSingleUse passes
grep -n "Handle(" internal/integration/entrypoint/route/*.go   # every Handle takes func(ctx adapter.MiddlewareContext) error { … }
grep -n "^func (i \*item) \|^func (h \*health) " internal/integration/entrypoint/route/*.go   # only Register
make validate && make bdd                             # unchanged behaviour
```

## 3. Scenarios

```bash
make bdd TAG=@generate_routes_contract                # closures, getItem the only named handler, fiber and gin
make bdd TAG=@single_use                              # skills, refactor command, CLAUDE.md, check file shipped
make bdd TAG=@single_use_gate                         # check passes fresh, fails on an added single-use function
make bdd TAG=@golden                                  # regenerated golden output
make bdd                                              # full suite incl. the 6-combination @gate
make gate-full                                        # the remaining combinations, before merging
```

## 4. Done when

- No generated combination in `@gate` / `gate-full` reports a violation (SC-001).
- `@single_use_self` passes (SC-002).
- `make validate` passes in initializr; the full suite and `gate-full` pass (SC-005).

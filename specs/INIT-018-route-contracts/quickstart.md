# Quickstart: validating INIT-018

Prerequisites: Go toolchain, `make`, this repo on branch `init-018`.

## 1. Generated APIs

```bash
make bdd TAG=@generate_routes          # new feature: route package, no framework imports, files removed, skills
make bdd TAG=@auth_route_groups        # updated assertions
make bdd TAG=@golden                   # golden regenerated on purpose
make bdd                               # incl. 6-combination @gate (generated repos' own validate + BDD)
make gate-full                         # remaining combinations incl. gin
make bdd TAG=@seam                     # native seam still applies in INIT-017 order
```

Manual spot check:

```bash
go run ./cmd/initializr new go --name orders --module github.com/acme/orders --server gin --dir /tmp/g
go run ./cmd/initializr new go --name orders --module github.com/acme/orders --server fiber --dir /tmp/f
diff -r /tmp/g/internal/integration/entrypoint/route /tmp/f/internal/integration/entrypoint/route   # no output
ls /tmp/g/internal/infra/server/router                                                              # no *_routes.go
```

Expected: identical route declarations; `router.go`, `native_http.go` only in the router folder.

## 2. initializr CLI + MCP

```bash
make bdd TAG=@generate_help            # new --help / catalog --help show the unified texts
make bdd TAG=@mcp_server_tools         # tool descriptions = unified texts; auth/server/dbSchema declared
make bdd TAG=@mcp_generate_flat_options
make bdd TAG=@mcp
```

Expected: see [contracts/cli-contract.md](contracts/cli-contract.md) for exact strings; flat `server`/`auth` give the
same repo as `options`; a conflicting value fails with `INIT-05400`.

## 3. Skills and final gate

```bash
make sync-skills && make bdd TAG=@skill_drift
make validate
```

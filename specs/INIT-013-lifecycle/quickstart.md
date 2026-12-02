# Quickstart: validating INIT-013

Prerequisites: `make setup` done in initializr; Go toolchain; no Docker.

1. Red first: `make bdd TAG=@lifecycle` fails before the templates change (missing files/contents).
2. Templates done: `make sync-skills`, then `make bdd TAG=@lifecycle` → green.
3. Golden: regenerate from `initializr new go --name orders --module github.com/acme/orders` into a temp dir
   (`find . -type f ! -path ./go.mod ! -path ./go.sum | LC_ALL=C sort` → `default.files`; `shasum -a 256` of each →
   `default.sha256`), then `make bdd TAG=@golden` → green.
4. Smoke (required, SC-002): generate the default repo, `go build -o /tmp/svc ./cmd/server`, run it with
   `LOG_LEVEL=INFO PORT=18080`, `curl localhost:18080/health` → 200, `kill -TERM <pid>` → logs "Shutting down
   application" then "Application stopped", exit status 0.
5. Gates: `make bdd` (`@gate`) and `make gate-full` → green; `make validate` → green.

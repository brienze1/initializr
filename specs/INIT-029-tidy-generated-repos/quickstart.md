# Quickstart: validating INIT-029

Prerequisites: Go toolchain, network access to the module proxy, a built binary (`make build`).

1. **Online generation is tidy and warning-free**
   `./initializr new go --name orders --module github.com/acme/orders --dir /tmp/t1 --git -o json`
   → exit 0, `result.warnings == []`; `cd /tmp/t1 && git status --porcelain` empty; `go mod tidy` leaves
   `go.mod`/`go.sum` unchanged.
2. **Offline fallback**
   `GOPROXY=off GOMODCACHE=$(mktemp -d) ./initializr new go --name orders --module github.com/acme/orders --dir /tmp/t2`
   → exit 0, stdout `Created … files`, stderr `Warning: go mod tidy did not run in /tmp/t2 (…)`; with `-o json` the
   warning has code `INIT-48502`.
3. **Go missing** — `PATH=/nonexistent ./initializr new go … --dir /tmp/t3 -o json` → exit 0, one `INIT-48502` warning.
4. **Lockfile refresh** — `time make templates-gomod` → finishes in minutes, prints `locked N atoms`,
   `templates/go/modules/corrections.json` does not exist.
5. **Suites** — `make bdd TAG=@generate_tidy`, `make bdd TAG=@mcp_generate`, `make bdd` (gate), `make gate-full`,
   `make validate`. Contracts: [contracts/generate-warnings.md](contracts/generate-warnings.md),
   [contracts/lockfile-refresh.md](contracts/lockfile-refresh.md).

# Quickstart: validating INIT-031

Prerequisites: Go toolchain, repo at the `init-031` branch, `make build`.

1. **Templates no longer carry the old pattern**
   `grep -rlE 'vartype|VarType|PathValidator' templates/go .claude` → no output.
2. **Skills are in sync** — `make sync-skills && git diff --exit-code .claude/skills` → clean;
   `make bdd TAG=@skill_drift` → green.
3. **Initializr's BDD locks** — `make bdd TAG=@typed_path_variables` and `make bdd TAG=@generate_routes_contract`
   → green.
4. **Generated repo works (fiber and gin, with s3)**
   ```bash
   ./initializr new go --name orders --module github.com/acme/orders --dir /tmp/pv-fiber -o json
   ./initializr new go --name orders --module github.com/acme/orders --server gin --with s3 --dir /tmp/pv-gin -o json
   (cd /tmp/pv-fiber && make validate && go test ./test/unit/... && make bdd)
   (cd /tmp/pv-gin && make validate && go test ./test/unit/... && make bdd)
   ```
   Expect: `pkg/varkind/kind.go` and `internal/integration/entrypoint/pathvar/var.go` present, no
   `entrypoint/enums/`, no `middleware/path_validator.go`; `test/unit/pkg/varkind_test.go` passes; `items_crud` invalid-UUID
   scenarios still return the same 400s; `test/unit/architecture` (single-use) passes.
5. **Golden** — `make bdd TAG=@golden` green after regenerating `test/integration/testdata/golden/default.*`.
6. **Gates** — `make bdd` (6-combination `@gate`) and `make gate-full` green; `make validate` green.

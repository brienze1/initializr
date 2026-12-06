# Quickstart: validate INIT-023

1. Build: `make build`.
2. Shape: `make bdd TAG=@generate_routes` and `make bdd TAG=@auth_groups` (initializr's own scenarios).
3. Read it: `./initializr new go --name orders --module github.com/acme/orders --dir /tmp/o` and open
   `/tmp/o/internal/integration/entrypoint/route/item.go`. Each route reads group → verb → path → authorization →
   validations → handler, with no fiber/gin import.
4. Behaviour: `make bdd` (6-combination `@gate`) and `make gate-full` (the rest, including gin, `--auth none` and
   worker). Every generated suite passes with its feature files untouched.
5. Skills: `make sync-skills`, then the `@skill_drift` scenarios pass.
6. Golden: regenerate `test/integration/testdata/golden/default.{files,sha256}` from the default
   `new go --name orders --module github.com/acme/orders`, then `make bdd TAG=@golden` passes.

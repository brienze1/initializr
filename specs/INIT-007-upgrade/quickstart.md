# Quickstart: validate `initializr upgrade`

Prerequisites: `make build` (binary `./initializr`).

1. Generate: `./initializr new go --name orders --module github.com/acme/orders --dir /tmp/orders`.
   Expect `/tmp/orders/.initializr.json` with `initializrVersion`, the selection and a `managed` map. CLAUDE.md starts
   with `<!-- initializr:begin -->`.
2. No-op: `./initializr upgrade --dir /tmp/orders`. Expect `… is up to date` and exit 0.
3. Project rules survive: append a line after `<!-- initializr:end -->` in CLAUDE.md and run upgrade again. Expect
   up to date, with the line still present.
4. Conflict: edit `.claude/skills/services.md` and run `./initializr upgrade --dir /tmp/orders -o json`. Expect exit
   3, `error.class` `target_conflict`, and the path in `error.details`. Then `--force`: exit 0, path in
   `result.updated`, file restored.
5. Preview: `--dry-run` lists the same changes and writes nothing.
6. Errors: `./initializr upgrade --dir /tmp` → exit 2, field `dir`.

The automated equivalent is `make bdd TAG=@upgrade_all` plus `make bdd TAG=@manifest` (see plan.md for the feature
files).

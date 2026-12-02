# Quickstart: validating INIT-014

Prerequisites: `make setup` done in initializr; Go toolchain; network for `make templates-gomod` only; no Docker.

1. Red first: `make bdd TAG=@otel` fails before the templates change (unknown block `otel`, missing files).
2. Templates + Go changes done: `make sync-skills`, `make templates-gomod` (locks pair atoms, verifies every
   combination), then `make bdd TAG=@otel` → green.
3. Cross terms: `grep -c 'github.com/uptrace/opentelemetry-go-extra/otelgorm\|redisotel\|otelhttp' templates/go/modules/corrections.json` → `0`;
   `ls templates/go/modules | grep -c '+otel+\|+otel$'` → 4 single + 36 pair atoms (incl. `http-client+otel`).
4. Golden: regenerate from `initializr new go --name orders --module github.com/acme/orders` (see INIT-013 quickstart
   step 3); `git diff --stat test/integration/testdata/golden` shows only the 3 FR-020 files' checksums changed;
   `make bdd TAG=@golden` → green.
5. Generated repo smoke: `initializr new go --name orders --module github.com/acme/orders --with otel,rabbitmq
   --entrypoint api,worker --dir /tmp/o` → `cd /tmp/o && make setup && make validate && make bdd TAG=@tracing` → green.
6. Gates: `make bdd` (`@gate`) and `make gate-full` → green; `make validate` → green.

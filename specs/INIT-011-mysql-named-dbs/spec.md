# INIT-011 — `mysql` block, named DB instances, migrations optional (off by default)

Issue: #7 (part of #4) · Branch: `init-011`

## Decisions

- **D1 — Database instances.** `postgres` and `mysql` are *instance blocks* (catalog `"instances": true`).
  `--with mysql:orders,mysql:catalog` selects two instances; an unnamed `--with mysql` is the instance `main`.
  Instance names: 1–20 lowercase letters/digits, starting with a letter, unique across all database blocks (two
  unnamed database blocks both claim `main` → `invalid_input` asking to name them). A name on a non-instance block is
  rejected.
- **D2 — Primary instance.** The `items` example persists in the **first instance** in normalized order (sorted by
  `block:name`), the *primary*. Every other instance gets its connection getter, properties, env prefix, BDD fake and
  health ping, but no tables.
- **D3 — One construction point per instance.** `internal/infra/dependency/database/<name>_db.go` defines
  `Get<Name>Db() *gorm.DB` (GORM's standard type) and `Set<Name>Db(*gorm.DB)`. Properties `<Name>Db` and env prefix
  `<NAME>_DB_`: `HOST`, `PORT`, `USER`, `PASSWORD`, `NAME`, `PARAMS` (extra DSN parameters), `MAX_OPEN_CONNS`,
  `MAX_IDLE_CONNS`, `CONN_MAX_LIFETIME`; mysql adds `CONNECTION_ATTRIBUTES` (default `true`, the kill switch).
  - MySQL DSN: `user:password@tcp(host:port)/name?charset=utf8mb4&parseTime=True[&params]`. When attributes are on,
    it also gets `connectionAttributes=program_name:<service>,host:<hostname>`.
  - Postgres DSN: `host= port= user= password= dbname=` plus params (default `sslmode=disable`).
  - The pool settings are applied to the `*sql.DB`.
- **D4 — `--db-schema external|owned`** is an option of `postgres`/`mysql`, *per instance*: `--db-schema owned`
  applies to every instance; `--db-schema orders=owned,catalog=external` sets them one by one. The default is
  `external`.
  - **external:** no migrations folder, no `RunMigrations` call and no migrate make target.
  - **owned** brings back today's behaviour for that instance:
    - The primary's migrations are today's files at `migrations/`, byte for byte.
    - Another owned instance gets `migrations/<name>/` with a placeholder `000001_init` (`SELECT 1;`) to replace.
    - `RunMigrations` runs on startup, and `make migrate-up-<name>` / `migrate-down-<name>` are generated. The
      primary keeps `migrate-up` / `migrate-down`.
  - In both modes the BDD fake creates the tables from the persistence models (AutoMigrate, test harness only).
  - This changes postgres's old default (migrations on startup). It is the intended difference recorded in #4.
- **D5 — Health pings every instance.** With at least one database, `GET /health` answers
  `{"status":"ok","databases":{"<name>":"up",…}}`. If any ping fails it answers 503 with `"status":"unavailable"` and
  that instance `"down"`. Chain: health controller → `HealthService` (application) → `PingDatabases` use case →
  `persistence.DatabaseHealth` holding every getter's `*gorm.DB`. Without databases, health is unchanged (the default
  output stays byte-identical).
- **D6 — Shared `sql` overlay.** What postgres and mysql share (getters, migrations runner, health persistence, BDD
  fakes and steps) lives in `templates/go/blocks/sql/`, applied when any database instance is selected. Files whose
  path contains `__db__` are rendered once per instance with `.Db` in scope. Kind differences are template branches
  on `.Db.Kind`.
- **D7 — Dialect rule.** `persistence.md` documents the SQLite-vs-MySQL/Postgres caveat: persistence code uses the
  GORM query builder and SQL that both dialects accept (no vendor-only functions or hints), so the in-memory BDD stays
  representative.
- **D8 — Lockfile atoms** for databases are `+<block>.db-schema-<value>` (owned pulls golang-migrate). The script
  verifies every combination of atoms, including two instances of one block with different schemas.

## Requirements

- **FR-001** `--with mysql` generates a MySQL GORM connection, the items persistence on it, an `.env.example` /
  README / docker-compose `mysql` service, and passes its gate (build, validate, BDD, tidy no-op).
- **FR-002** `--with mysql:orders,mysql:catalog` (and `postgres:<name>`) generates `GetOrdersDb`/`GetCatalogDb`,
  `SetOrdersDb`/`SetCatalogDb`, `ORDERS_DB_*` / `CATALOG_DB_*`, one properties section each; items live in `catalog`
  (first in order).
- **FR-003** Default schema is external: no `migrations/`, no `RunMigrations`, no `migrate-up` target, no
  golang-migrate dependency. `--db-schema owned` on an unnamed postgres reproduces today's
  `migrations/000001_create_items.{up,down}.sql` byte for byte, plus `RunMigrations` and the make targets.
- **FR-004** Validation: unknown `db-schema` value, a `db-schema` instance name that isn't selected, an invalid or
  duplicate instance name, a name on a non-instance block → `invalid_input` exit 2 with the field.
- **FR-005** `GET /health` reports every database instance (D5).
- **FR-006** `catalog` lists `mysql`, and the `db-schema` option (values, default, per instance) for both database
  blocks.

## Scenarios (initializr BDD)

- `features/generate/generate_databases.feature` (`@databases`): mysql files/env/compose; named instances
  (getters, env prefixes, items on the first); default external (no migrations, no golang-migrate); `owned` for main
  reproduces the migration files (byte-compared with the template SQL); per-instance schema; validation errors.
- `features/catalog/catalog.feature`: mysql listed; db-schema option.
- `features/generate/generate_selection.feature`: postgres rows adjusted (DATABASE_URL → MAIN_DB_HOST; no
  `migrations` without `owned`).
- `features/gate/generated_repo_gate.feature`: `--with mysql` in `@gate`; `@gate_full` adds
  `--with mysql:a,mysql:b`, `--with postgres --db-schema owned`, `--with postgres:a,mysql:b --db-schema a=owned`, and
  gin + `mysql` + redis.
- Generated repo: health feature with databases (`databases.<name>` = `up`).

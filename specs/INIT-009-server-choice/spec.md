# INIT-009 — `--server fiber|gin` (default `fiber`)

Issue: #5 (part of #4) · Branch: `init-009`

The umbrella's constraints apply: architecture unchanged, one construction point per client, neutral naming, BDD
in-memory only, default output byte-identical (golden test).

## Decisions

- **D1 — Block options are generic.** A catalog block declares options `{name, description, default, values[]}`.
  `api` declares `server` (`fiber`, `gin`; default `fiber`). Later items reuse this for `auth` and `db-schema`. A
  generation request carries `options` (name → value). Every option has a CLI flag of the same name (`--server`).
  Validation: an option must be declared by a selected block and its value must be one of the declared values;
  unset options take their default. Validation resolves defaults, so the use case returns the resolved request.
- **D2 — Option overlays.** `templates/go/options/<option>/<value>/` is an overlay like `blocks/<id>/`, applied when
  the option has that value. Skills: `claude/skills/options/<option>/<value>/`. Templates read a value with
  `[[ option "server" ]]`.
- **D3 — Server variants.** Fiber code moves from `blocks/api` into `options/server/fiber` unchanged. The gin
  overlay has the same files for gin: `context/gin.go` (implements the unchanged `adapter.MiddlewareContext`),
  `middleware/gin_middleware.go`, `router/*`, `dependency/server/router.go`. `GetApp()` returns `http.Handler`
  for gin and `*fiber.App` for fiber (unchanged); `application.Start()` keeps its signature, so the BDD harness is the
  same for both servers.
- **D4 — Gin error parity.** Gin handlers return nothing. The gin wrapper runs the integration middleware; when it
  returns an error, the error goes through the same `adapter.ErrorHandler` (HTTP status + DTO) and the chain is
  aborted. Controller panics are already turned into errors by the controllers (`handlePanic`), so they reach the
  same error DTO on both servers; a panic outside a controller is a last-resort 500 on both (Fiber answers with the
  panic text, gin with an empty body). Errors nobody handled answer 500 (`UnhandledErrors`, Fiber's default error
  handler). Not-found is 404 and a wrong method 405 on both.
- **D5 — Lockfiles per atom.** Locking every combination stops scaling once the epic's dimensions are added. A lockfile
  atom is a minimal valid selection: the entrypoint with one value per entrypoint option (*base atom*), and the base
  plus one integration (*integration atom*). `templates/go/modules/<atom>/{go.mod,go.sum}` hold the tidy result of
  that atom. `scripts/lockfiles` resolves every atom once against a shared **universe**: all atoms are tidied, the
  highest version of each module wins, then each atom is tidied again starting from those versions. So every atom
  agrees on every shared version. A generated repository's `go.mod` is the header from `base/go.mod.tmpl` plus the
  union of its atoms' requirements (direct if direct in any atom). Its `go.sum` is the union of their sums. The union is
  not always exactly what `go mod tidy` writes: an atom may keep an indirect requirement only to hold a version up,
  which another atom in the combination makes redundant. So the script also generates and tidies **every** allowed
  combination and records the difference in `templates/go/modules/corrections.json` (a few KB; today only dropped
  requirements), which the renderer applies after the union. The gate proves the result is tidy: `go mod tidy` must
  leave both files unchanged. Generation stays offline.
- **D6 — Golden output.** `test/integration/testdata/golden/default.sha256` holds the checksums of every file the
  default invocation (`new go --name orders --module github.com/acme/orders`) produced before this work.
  `go.mod`/`go.sum` are excluded: dependency versions are owned by the lockfile script and move with refreshes
  (INIT-008). The golden changes only on purpose (INIT-011 removes migrations-on-startup).
- **D7 — Skills.** The fiber `rest-router.md` stays byte-identical, moved to `claude/skills/options/server/fiber/`. A
  gin `rest-router.md` lives in `options/server/gin/` with the same rules and gin code. `controllers.md` already
  speaks of "Fiber/Gin" generically and is unchanged. The drift check covers `core/`, `blocks/` and the default variant
  (`options/server/fiber/`).

## Requirements

- **FR-001** `catalog` lists the `server` option on `api` with values `fiber`, `gin` and default `fiber` (text and JSON).
- **FR-002** `new go --server gin` generates a gin server. No Fiber file, import or dependency is present, and the JSON
  result reports `options.server = gin`.
- **FR-003** Without `--server`, the output is the Fiber server, byte-identical to the golden except `go.mod`/`go.sum`.
  `options.server = fiber`.
- **FR-004** An unknown value (`--server echo`) fails with `invalid_input`, exit 2, field `server`, and the allowed
  values in the message. Nothing is written.
- **FR-005** A gin repository behaves exactly like the fiber one: the same routes, status codes, error DTOs, CORS,
  auth, validation and BDD suite (the generated `.feature` files are identical).
- **FR-006** Every atom the catalog implies has a lockfile; the gate covers gin with no integrations and gin with all
  integrations.
- **FR-007** Skills: a gin repository carries the gin `rest-router.md`; a fiber repository the fiber one.

## Scenarios (initializr BDD)

- `features/generate/generate_server.feature` (`@server`): default → fiber files and `options.server` = fiber; `gin` →
  gin files, no fiber file/import/module, `options.server` = gin, gin `rest-router.md`; `echo` → exit 2, field
  `server`, no output dir; dry-run lists gin files.
- `features/catalog/catalog.feature`: `api` exposes the `server` option (JSON + text).
- `features/generate/golden_output.feature` (`@golden`): default output matches the golden checksums and file list.
- `features/generate/template_integrity.feature`: every catalog atom has a lockfile.
- `features/gate/generated_repo_gate.feature`: gin examples in `@gate_full`.
- `features/workspace/skill_drift.feature`: drift compares `core`, `blocks`, `options/server/fiber`.

## Out of scope

Changing `MiddlewareContext` (optional follow-up), route groups (INIT-010).

# Research: Tidy generated repositories

All decisions below were settled from the code on `origin/main` (5837e42) or by the user during specify/clarify.

## R1 — Where the tidy runs in the generation flow

- **Decision**: in `generateProject.Generate`, inside `if validRequest.ShouldWrite()`, right after
  `writeProject.Write` and before `publish` (commit/push).
- **Rationale**: `gitPersistence.Commit` stages files by path from disk (`worktree.AddWithOptions{Path}`), so the
  commit picks up the tidied `go.mod`/`go.sum` without passing new content around. Dry runs skip the block entirely.
- **Alternatives**: tidy inside the renderer (needs a temp module on disk and network during rendering — rejected:
  dry runs would hit the network); tidy after commit (committed files would be un-tidied — rejected, FR-008).

## R2 — Which failures degrade to a warning

- **Decision** (user): every tidy failure — missing toolchain, network, timeout, any non-zero exit.
- **Rationale**: no fragile matching on Go's error text; template defects are caught by the gates.

## R3 — Timeout

- **Decision** (user): 5 minutes via `context.WithTimeout`; deadline → warning with reason `timed out after 5m0s`.
- **Data**: warm-cache tidy of the default repo measured at 0.76 s.

## R4 — Faking the boundary in BDD

- **Decision**: no new property or switch; scenarios control the real toolchain through its environment:
  `GOPROXY=off` + `GOMODCACHE={{root}}/modcache` (empty) makes tidy fail with
  "module lookup disabled by GOPROXY=off"; `PATH={{root}}/nobin` makes `exec.LookPath("go")` fail. The harness
  already forwards scenario env vars to the CLI binary and to the MCP server process (`t.environment`).
- **Alternatives**: an `INITIALIZR_SKIP_TIDY` property — rejected: would add a production code path only for tests.
- **Consequence**: the other ~234 writing scenarios run the real tidy (~1 s each with a warm cache; CI already warms
  the module cache for the gate).

## R5 — Go workspace interference

- **Finding** (measured with go1.27.4): with an unrelated `go.work` in a parent directory, `go mod tidy` in the
  generated module exits 0 and tidies that module alone — identical to `GOWORK=off`.
- **Decision**: no `GOWORK` override; tidy runs with the inherited environment unchanged.

## R6 — Warning shape and code

- **Decision** (user): structured `{code, message}`. Code `INIT-48502`: existing codes are `INIT-<seq><status>`;
  the highest sequence is 47 (`INIT-47502`), and 502 matches the other "outer tool/remote failed" codes
  (`INIT-44502` commit, `INIT-45502` push).

## R7 — Text-mode output channel

- **Decision** (user): stderr, `Warning: <message>`; stdout summary unchanged. The presenter already holds `stderr`
  (`presenter.stderr`), so no new wiring.

## R8 — Lockfile script after the change

- **Decision**: keep atom generation, the shared-version settle rounds (`raise`/`seed`, `maxRounds`) and the lockfile
  copy; delete the combination pass. `withIntegrations` stays (used by `catalogAtoms`/`pairAtoms`); the
  `atom.integrations` field is read only by `combinations` and goes with it.
- **Data**: 104 atom directories under `templates/go/modules/` today versus ~24.5k combinations.

## R9 — `make setup` and the warning text

- **Finding**: the generated `Makefile`'s `setup` target runs `go install …` and `go mod download` — it never tidies.
- **Decision**: the warning recommends `go mod tidy` only (the issue's "or `make setup`" would not fix the module).

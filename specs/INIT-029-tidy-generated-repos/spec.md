# Feature Specification: Tidy generated repositories instead of pre-computing lockfile corrections

**Feature Branch**: `init-029`

**Created**: 2026-12-07

**Status**: Draft

**Input**: User description: "INIT-029 — stop pre-computing lockfile corrections and tidy each generated repository
instead. The lockfile refresh tidies every allowed block combination (~24.5k and growing) to record what the union of
per-atom lockfiles gets wrong; it takes most of an hour and must be rerun on every open PR after each new block.
Instead, tidy the module in each newly written repository (before the optional initial commit), fall back to the plain
atom union with a warning when tidying cannot run, and make the refresh resolve atoms only." (GitHub issue #58)

## Clarifications

### Session 2026-12-07

- Q: Which tidy failures only produce a warning (exit 0, repo kept with the atom union)? → A: Any tidy failure (Go
  missing, proxy unreachable, timeout, any other non-zero exit); no error-text classification.
- Q: Should the post-render tidy have a time limit? → A: Yes, 5 minutes; exceeding it counts as a tidy failure.
- Q: Where does the text-mode warning go? → A: stderr, one line prefixed `Warning: `; JSON/MCP carry it in `warnings`.
- Q: What shape does the `warnings` list take in JSON/MCP? → A: Structured objects `{"code", "message"}`, mirroring
  the structured errors; the tidy warning's code is `INIT-48502`.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A generated repository arrives tidy (Priority: P1)

A developer or AI agent runs `initializr new go …` with any allowed block selection while online. The repository it
writes has dependency files that already match exactly what its code needs, so the first build, `make validate` and the
repository's own BDD suite pass, and tidying the module again changes nothing. When the developer asked for an initial
commit, the committed dependency files are the tidied ones.

**Why this priority**: Green on Arrival (constitution II) is the product promise. Moving the correction step from the
maintainer's pre-computation into generation must not cost any repository its green state.

**Independent Test**: Generate any combination with `--git`, run the generated repo's `make setup`, `make validate`,
`make bdd`, `make unit`, then `go mod tidy`: every step succeeds, the working tree stays clean and the dependency files
are byte-for-byte unchanged.

**Acceptance Scenarios**:

1. **Given** network access to the module proxy, **When** the user generates a repository with any allowed block
   combination, **Then** generation exits 0 and running `go mod tidy` in the repository changes neither dependency file.
2. **Given** network access and `--git`, **When** the user generates a repository, **Then** the initial commit contains
   the tidied dependency files and `git status --porcelain` is empty right after generation.
3. **Given** network access, **When** the user generates with `-o json`, **Then** the result's `warnings` list is
   empty.

---

### User Story 2 - Generation still works offline (Priority: P1)

A developer or agent generates a repository on a machine that cannot reach the module proxy, or that has no Go
toolchain installed. Generation still succeeds (exit 0) and writes the repository with dependency files built from the
union of the selected atoms' lockfiles. The result tells them, in every output format, that the module was not tidied
and that they should run `go mod tidy` in the repository once online.

**Why this priority**: The constitution (I) requires that generating a repository needs no network access. Tidying is
an improvement on top of that guarantee, never a precondition for it.

**Independent Test**: Generate a repository with the module proxy disabled and an empty module cache (and, separately,
with no Go toolchain on the PATH): exit code 0, the repository and its dependency files exist, the JSON result carries
exactly one warning naming `go mod tidy`, and the text output prints that warning on stderr.

**Acceptance Scenarios**:

1. **Given** the module proxy is unreachable, **When** the user generates a repository, **Then** generation exits 0,
   every planned file is written, `go.mod` holds the union of the selected atoms' requirements, and the result carries
   the tidy warning.
2. **Given** no Go toolchain is installed, **When** the user generates a repository, **Then** generation exits 0 with
   the same result and warning.
3. **Given** tidying cannot run and `--git` was requested, **When** the user generates, **Then** the initial commit is
   still created (with the un-tidied dependency files) and the warning is reported.
4. **Given** tidying cannot run, **When** the user generates in text mode, **Then** stdout carries the normal summary
   and stderr carries one line starting with `Warning:` that names `go mod tidy`.
5. **Given** tidying cannot run, **When** an agent generates through the MCP `new` tool, **Then** the tool result is a
   success whose result carries the same warning.

---

### User Story 3 - Refreshing the lockfiles takes minutes (Priority: P2)

A maintainer adds a block or option, or rebases a PR after one was added, and runs `make templates-gomod`. The command
resolves every atom against one shared set of versions and writes the atom lockfiles, without generating and tidying
every allowed block combination, so it finishes in minutes no matter how many combinations the catalog allows. No
corrections file exists any more.

**Why this priority**: This is the cost the issue exists to remove, but it only pays off once Story 1 and 2 guarantee
that generated repositories stay correct without the corrections.

**Independent Test**: Run `make templates-gomod` on a clean checkout: it completes, writes only atom lockfiles, does
not create `templates/go/modules/corrections.json`, and its run time does not grow with the number of combinations.

**Acceptance Scenarios**:

1. **Given** the catalog, **When** the maintainer runs `make templates-gomod`, **Then** it writes one `go.mod.lock` and
   one `go.sum` per atom and no corrections file.
2. **Given** the refreshed lockfiles, **When** the generated-repo gates run, **Then** every gated repository is green and
   `go mod tidy` in it changes nothing.

---

### Edge Cases

- **Dry run**: writes nothing, so nothing is tidied and no tidy warning is produced (the dry-run result's `warnings` list
  is empty).
- **Tidy fails for any other reason** (e.g. a template imports a module path that does not exist):
  treated like the offline case — generation exits 0, the repository keeps the atom union, the warning carries the
  reason. Template defects of this kind are caught by the `@gate`/`@gate_full` scenarios, not by failing a user's
  generation.
- **Tidy hangs** (proxy accepts connections but never answers): tidying is abandoned after 5 minutes and reported with
  the same warning.
- **`--force` into a non-empty directory**: tidying runs on the module rooted at the target directory, including any
  pre-existing Go files there; its outcome is reported the same way.
- **Target directory inside a parent Go workspace (`go.work`)**: tidying the generated module succeeds there as
  everywhere else (verified: `go mod tidy` tidies the single module and ignores an unrelated parent `go.work`), so no
  special handling.
- **Publication (`--github`)**: tidying happens before the commit and push; a tidy warning never blocks or rolls back
  publication.
- **Generation fails before writing** (validation, rendering, target checks): no tidying, behaviour unchanged.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: When generation writes a Go repository (not a dry run), initializr MUST write the dependency files as the
  union of the selected atoms' lockfiles and then tidy the module in the written repository before any initial commit.
- **FR-002**: The tidy step MUST be reached through an outer-boundary adapter (the local Go toolchain), never invoked
  directly from a use case, so BDD scenarios can control it only through the environment (module proxy, module cache,
  PATH).
- **FR-003**: If tidying fails for any reason — Go toolchain missing, module proxy unreachable, timeout, or any other
  non-zero exit — generation MUST still succeed with exit code 0, keep the written repository with the atom-union
  dependency files (restored byte-for-byte when a failed or interrupted tidy changed them), and add exactly one warning
  to the result.
- **FR-004**: Tidying MUST be abandoned after 5 minutes and treated as a tidy failure (FR-003).
- **FR-005**: The tidy warning MUST tell the user that the module was not tidied, include the reason (the last
  non-empty line of tidy's error output, the toolchain error when there is none, or `timed out after 5m0s`), and
  instruct them to run `go mod tidy` in the generated directory once online. Exact text:
  [contracts/generate-warnings.md](contracts/generate-warnings.md).
- **FR-006**: The generation result MUST carry a `warnings` list in JSON output and in the MCP `new` tool result; each
  entry is an object with a `code` and a `message`, and the tidy warning's code is `INIT-48502`. The list MUST be
  present and empty when there is nothing to warn about (including dry runs).
- **FR-007**: In text output, each warning MUST be printed on stderr as one line `Warning: <message>`; stdout keeps
  the existing summary (including the existing Next steps) unchanged. In JSON mode warnings appear only in the JSON
  result; nothing extra is printed on stderr.
- **FR-008**: When `--git` (or `--github`) is requested, the initial commit MUST contain the dependency files as they
  are after the tidy step (tidied, or the atom union when tidying failed).
- **FR-009**: Dry runs MUST NOT tidy and MUST NOT produce the tidy warning.
- **FR-010**: Generation MUST NOT read or apply any pre-computed lockfile corrections; the corrections file MUST be
  removed from the embedded templates.
- **FR-011**: The lockfile refresh (`make templates-gomod`) MUST resolve every atom against one shared set of versions
  and write the atom lockfiles only; it MUST NOT generate or tidy block combinations and MUST NOT write a corrections
  file.
- **FR-012**: The generated-repo gate scenarios MUST keep asserting that `go mod tidy` in a freshly generated repository
  changes neither dependency file.
- **FR-013**: The default-output golden checksums (which exclude `go.mod`/`go.sum`) MUST stay unchanged.
- **FR-014**: `CLAUDE.md` ("Working on templates") and `README.md` MUST describe the new behaviour: atoms are locked by
  `make templates-gomod`, generated repositories are tidied at generation time, and offline generation falls back to
  the atom union with a warning.

- **FR-015**: The tidy step MUST log its start and finish (with the target directory and outcome) through the
  project logger at debug level, like the other outer-boundary adapters.
- **FR-016**: The tidy warning and the tidy logs MUST NOT contain credentials (e.g. a password in a `GOPROXY` URL).
  The Go toolchain already redacts URL passwords as `user:***@` (measured with go1.27.4); initializr passes its reason
  through unchanged and a BDD scenario locks that no secret reaches the output.

### Out of Scope

- Changing what `make setup` does in generated repositories (it keeps downloading modules only).
- Tidying for non-Go generators (none exist yet).
- Any retry or background re-tidy after an offline generation; the user runs `go mod tidy` themselves.
- Changing the atom model (entrypoint / integration / pair atoms) or the versions the atoms pin.

### Key Entities

- **Atom lockfile**: the pinned `go.mod.lock` + `go.sum` for one atom (entrypoint with its option values, optionally
  plus one integration or one pair). Unchanged in shape; produced by the refresh.
- **Generation result**: what a generation reports (target, selection, created/overwritten files, publication). Gains
  an ordered list of warnings.
- **Warning**: a non-fatal note on a successful generation — a stable `code` plus a human-readable `message`. The only
  warning this feature introduces is the tidy warning (`INIT-48502`): the module was not tidied, why, and that
  `go mod tidy` must be run in the target directory.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Refreshing the lockfiles completes in under 10 minutes on a developer machine with a warm module cache,
  and adding a block or option no longer multiplies its run time by the number of combinations.
- **SC-002**: 100% of `@gate` and `@gate_full` generated repositories pass their own setup, validate, BDD and unit
  targets, and tidying them again changes nothing.
- **SC-003**: With the module proxy unreachable or the Go toolchain absent, 100% of generation attempts that would
  succeed online still exit 0 and report exactly one tidy warning.
- **SC-004**: Default-output golden checksums are identical before and after the change.

## Assumptions

- A failed `go mod tidy` leaves `go.mod`/`go.sum` untouched (measured: byte-identical after a proxy failure); the
  restore in FR-003 only matters when the timeout kills tidy mid-write.
- Every generated repository is a Go module today (the Go generator is the only one); the tidy step applies to Go
  generations only.
- Tidying uses whatever Go toolchain and module proxy settings the user's environment provides (`GOPROXY`,
  `GOFLAGS`, `GOMODCACHE`, `GOTOOLCHAIN`, `GOWORK`) unchanged.
- `make setup` in the generated repo does not tidy (it downloads modules only), so the warning recommends `go mod tidy`
  itself.
- Adding the `warnings` field is a backwards-compatible addition to the JSON result; the result schema version stays
  `1`.
- The internal error code used only for parsing the corrections file (`INIT-15500`) disappears with the file.
- BDD scenarios that write repositories run the real tidy with the CI/dev network; with a warm module cache it takes
  about a second per repository.

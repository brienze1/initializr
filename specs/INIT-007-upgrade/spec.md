# Feature Specification: `initializr upgrade` for generated repos

**Feature Branch**: `init-007`

**Created**: 2026-12-02

**Status**: Ready for planning

**Input**: GitHub issue #17 — "INIT-007 initializr upgrade for generated repos": bring an existing generated repo's
tooling (skills, commands, Spec Kit files, CLAUDE.md managed section) up to the installed initializr version without
touching application code.

## Clarifications

### Session 2026-12-02

- Q: Does upgrade manage the whole CLAUDE.md or a marked section? → A: A managed block between
  `<!-- initializr:begin -->` / `<!-- initializr:end -->`. The checksum covers the block only. Missing markers mean
  CLAUDE.md is skipped with a reason, even with `--force`. (Supervisor, Q1=B + addition.)
- Q: Is `.specify/memory/**` managed? → A: No, it is project-owned. (Supervisor, Q2=B.)
- Q: How far does a failed real run roll back? → A: The same as `new` (answered from
  `internal/integration/persistence/tracking_writer.go`). Writes happen first, in one batch that includes the
  manifest. On a write failure, files this run created are removed; files it overwrote are not restored. Removals of
  retired files happen only after every write succeeded. A removal failure is a filesystem error (exit 4) that names
  the path; the writes already made stay.
- Q: Does a missing `--dir` path or a file path get a filesystem error (as `new` gives for a file target) or invalid
  input? → A: Invalid input, field `dir`, the same as "no manifest": `upgrade` only ever reads an existing repository,
  so a path with no readable manifest is wrong input, not a storage failure.
- Q: Is the manifest itself reported? → A: Yes. It is listed in `updated` when its bytes change (a version bump alone
  changes it), never in `created` by `upgrade`, and it is in `created` for `new`.

## Decisions

- **D1 — Manifest.** Every repository `initializr new` generates gets a manifest at its root, `.initializr.json`. It
  records what generated it: manifest schema version (`"1"`), the initializr version, project name, module, language,
  entrypoint, integrations (block ids recorded verbatim, so future instance ids such as `mysql:orders` round-trip),
  the fully resolved options map (e.g. `auth`, `server`, every default included) and one sha256 checksum per managed
  file, as initializr wrote it. The manifest is meant to be committed with the repository.
- **D2 — Managed files.** Exactly these, and nothing else:
  - every generated file under `.claude/skills/` and `.claude/commands/`;
  - every generated file under `.specify/` **except** `.specify/memory/**` (the constitution is project-owned, like
    `specs/`; it is written once by `new` and never by `upgrade`);
  - the **managed block** of `CLAUDE.md` (D3).
  Application code, tests, `go.mod`/`go.sum`, `Makefile`, `README.md`, `specs/` and every other file are never read
  for comparison, written or removed by `upgrade`.
- **D3 — CLAUDE.md managed block** (supervisor decision Q1=B). The generated `CLAUDE.md` wraps initializr's content
  between a line `<!-- initializr:begin -->` and a line `<!-- initializr:end -->`. The block is the text from the
  start of the begin line through the end of the end line. `upgrade` replaces only the block and keeps every byte
  outside it. The manifest's `CLAUDE.md` checksum covers the block only. When the markers are missing or malformed
  (not exactly one begin line and one end line after it) `upgrade` never touches `CLAUDE.md`, even with `--force`, and
  reports it as **skipped** with the reason. The supervisor added this rule.
- **D4 — "Locally modified" detection.** It uses the checksums in the manifest. A managed file (CLAUDE.md: its block)
  is locally modified when its on-disk checksum differs both from the checksum recorded in the manifest and from the
  checksum of the newly rendered content. Content equal to the new rendering is never a conflict, whatever the
  manifest says.
- **D5 — Conflicts.** Without `--force`, any locally modified file makes `upgrade` refuse. It writes nothing,
  removes nothing, and fails with a target-conflict error (exit 3) whose details list every modified path. With
  `--force`, initializr's version wins: modified files are updated, or removed when retired. `--dry-run` does not
  relax the rule. A dry run on a modified repository fails the same way, just as `new --dry-run` into a non-empty
  directory does.
- **D6 — Same contract as `new`.** The JSON envelope (`schemaVersion`, `command: "upgrade"`, `result` | `error`), the
  error format (`code`, `class`, `message`, `field`, `details`) and the exit codes (0 ok, 1 internal, 2 invalid input,
  3 target conflict, 4 filesystem) are the same, along with the `-o json|text` flag.
- **D7 — Golden.** Two things change the default output on purpose: `.initializr.json` is added and CLAUDE.md gains
  the markers. `test/integration/testdata/golden/default.{sha256,files}` is regenerated in this task, and the PR
  says so.

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Upgrade an outdated repository's tooling (Priority: P1)

A developer (or an AI agent) generated a repository with an older initializr. A newer initializr ships improved
skills, commands, Spec Kit files and CLAUDE.md rules. They run `initializr upgrade` inside the repository and get the
current tooling for the blocks and options the repository was generated with. Their application code stays exactly
as it was.

**Why this priority**: This is the feature. Without it, generated repositories freeze on the tooling of the day they
were created.

**Independent Test**: Generate a repository, make some managed files look like an older version's output (recorded
as such in the manifest), run `upgrade`, and check that those files match a fresh generation again. Application code
and dependencies must be byte-identical before and after.

**Acceptance Scenarios**:

1. **Given** a generated repository whose manifest records an older initializr version and an outdated managed
   skill, **When** `initializr upgrade -o json` runs in it, **Then** it exits 0, the skill matches a fresh generation,
   `result.updated` lists the skill and `.initializr.json`, `result.fromVersion` is the old version and
   `result.toVersion` the installed one, and the manifest now records the installed version and the new checksum.
2. **Given** a generated repository missing a managed file that the installed version generates, **When** `upgrade`
   runs, **Then** the file is created and listed in `result.created`.
3. **Given** a manifest that records a managed file the installed version no longer generates, unmodified on disk,
   **When** `upgrade` runs, **Then** the file is deleted, listed in `result.removed`, and dropped from the manifest.
4. **Given** a repository where the developer edited application code, `go.mod`, `README.md` and `specs/`, **When**
   `upgrade` runs, **Then** every one of those files is byte-identical afterwards.
5. **Given** a repository freshly generated by the installed version, **When** `upgrade` runs, **Then** it exits 0,
   reports nothing created, updated, removed or skipped, and the manifest is byte-identical.
6. **Given** `--dir <path>`, **When** `upgrade` runs from elsewhere, **Then** it upgrades the repository at `<path>`.
   Without `--dir` it upgrades the current directory.

---

### User Story 2 — Local edits are never silently lost (Priority: P1)

A developer customised a managed skill. `upgrade` must not overwrite that without being told to.

**Why this priority**: Silent data loss would make people afraid to run the command at all.

**Independent Test**: Edit a managed file after generation and run `upgrade` with and without `--force`.

**Acceptance Scenarios**:

1. **Given** a managed skill edited after generation, **When** `upgrade` runs, **Then** it exits 3 with class
   `target_conflict`, the error details list the skill under field `modified`, and no file (the manifest included)
   changes.
2. **Given** the same repository, **When** `upgrade --force` runs, **Then** it exits 0, the skill matches a fresh
   generation, and it is listed in `result.updated`.
3. **Given** a managed file whose content was edited to exactly what the installed version renders, **When**
   `upgrade` runs, **Then** it is not a conflict and the file is not listed as changed.
4. **Given** a retired managed file (recorded but no longer generated) that was edited, **When** `upgrade` runs
   **Then** it is a conflict. With `--force` it is removed.

---

### User Story 3 — CLAUDE.md keeps the project's own rules (Priority: P1)

Teams add their own rules to CLAUDE.md. `upgrade` refreshes only initializr's block.

**Independent Test**: Append project rules after the end marker, make the block outdated, run `upgrade`.

**Acceptance Scenarios**:

1. **Given** a generated CLAUDE.md with project text added after `<!-- initializr:end -->`, **When** `upgrade` runs,
   **Then** the project text is still there and is not reported as a modification.
2. **Given** an edit inside the managed block, **When** `upgrade` runs, **Then** it is a conflict on `CLAUDE.md`
   (exit 3). With `--force` the block is replaced and the text outside it is kept.
3. **Given** a CLAUDE.md whose markers were removed, **When** `upgrade` runs, with or without `--force`, **Then**
   CLAUDE.md is byte-identical afterwards and `result.skipped` holds `{ "path": "CLAUDE.md", "reason": … }` naming
   the missing markers. Exit code 0.
4. **Given** a generated repository, **Then** its CLAUDE.md starts with `<!-- initializr:begin -->` and contains
   `<!-- initializr:end -->`.

---

### User Story 4 — Preview an upgrade (Priority: P2)

**Acceptance Scenarios**:

1. **Given** an outdated repository, **When** `upgrade --dry-run -o json` runs, **Then** it exits 0, the result has
   `dryRun: true`, it lists the same `created`/`updated`/`removed`/`skipped` that a real run then reports, and no
   file (the manifest included) changes.
2. **Given** text output, **When** `upgrade --dry-run` runs, **Then** stdout says what would change (`Would
   upgrade …`) without ANSI colours.

---

### User Story 5 — Clear errors for repositories upgrade cannot handle (Priority: P2)

**Acceptance Scenarios**:

1. **Given** a directory without `.initializr.json` (not generated, or generated before the manifest existed),
   **When** `upgrade` runs, **Then** it exits 2, class `invalid_input`, field `dir`, and the message says the
   directory has no initializr manifest.
2. **Given** a `.initializr.json` that is not valid JSON or has an unsupported `schemaVersion`, **When** `upgrade`
   runs, **Then** it exits 2, class `invalid_input`, field `manifest`.
3. **Given** a manifest whose recorded selection the installed catalog rejects (unknown or planned block, an option
   value no longer offered, invalid name or module), **When** `upgrade` runs, **Then** it exits 2 with the same field
   errors `new` reports for that selection.
4. **Given** `--dir` naming a missing path or a file, **When** `upgrade` runs, **Then** it exits 2, field `dir`.
5. **Given** any of these errors with `-o json`, **Then** stderr holds the error envelope with `command: "upgrade"`
   and stdout is empty.

### Edge Cases

- **Options added by a newer catalog**: the recorded options are re-validated and the defaults of options the
  recorded blocks now offer are filled in (the same resolution as `new`). The new manifest records the resolved map.
- **Missing managed file** (deleted locally or new in this version): created. A deletion is not a conflict.
- **Unmanaged file at a newly managed path** (no recorded checksum): content equal to the new rendering is adopted
  and reported unchanged. Anything else is a conflict.
- **Retired file already deleted on disk**: dropped from the manifest, nothing reported.
- **Empty directories** left behind by removals stay in place. Only files are removed.
- **Executable scripts** (`.specify/scripts/**/*.sh`) keep mode 0755 when updated or created, like `new`.
- **Write failure** mid-upgrade: same behaviour as `new`. The error is a filesystem error (exit 4), and files created
  by this run are rolled back. Removals run only after every write succeeded. A removal failure is exit 4 and names
  the path.
- **CLAUDE.md missing entirely**: created from the full rendering (a deletion is not a conflict).
- **CLAUDE.md skipped**: its manifest checksum is kept as previously recorded.
- **Tampered manifest paths**: a recorded `managed` key that is not a managed path under D2/D3 (e.g. `go.mod`), or
  is not a clean repository-relative path (absolute, or containing `..` or `.` segments, or a backslash), is ignored.
  It is never read, written or removed, and it is dropped from the rewritten manifest. A manifest can never widen
  what `upgrade` touches.
- **Symbolic links**: managed paths are read and written like `new --force` does, through the filesystem's normal
  path resolution. initializr never generates symlinks, so a symlink at a managed path is a local modification like
  any other (its target's content is compared).
- **Concurrent runs** on the same repository are not supported; the last writer wins, as with `new --force`.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: `initializr new` MUST write `.initializr.json` (D1) into every generated repository, include it in
  `created` (and in dry-run listings), and record checksums for exactly the managed files of D2/D3.
- **FR-002**: The generated CLAUDE.md MUST wrap all generated content in the D3 markers.
- **FR-003**: `initializr upgrade` MUST accept `--dir` (default: current directory), `--dry-run`, `--force` and the
  global `-o json|text`. It MUST NOT prompt.
- **FR-004**: `upgrade` MUST re-render the managed files for the recorded selection (name, module, language,
  entrypoint, integrations, options) using the installed initializr, after validating that selection exactly as `new`
  does.
- **FR-005**: For each managed path (rendered managed paths plus recorded paths that pass the D2/D3 rule; see Edge
  Cases "Tampered manifest paths"), `upgrade` MUST classify it as created / updated / removed / unchanged / conflict
  / skipped according to D3 and D4, and MUST never read for comparison, write or delete a file outside D2/D3 (the
  manifest excepted).
- **FR-006**: Without `--force`, `upgrade` MUST refuse (D5) when any conflict exists, listing every conflicting path
  in the error details under field `modified`. With `--force`, conflicts MUST be resolved in initializr's favour.
- **FR-007**: When markers are missing or malformed, `upgrade` MUST leave CLAUDE.md untouched, with or without
  `--force`, and MUST report it in `skipped` with a reason (D3).
- **FR-008**: After a real run `upgrade` MUST rewrite the manifest with the installed version, the resolved
  selection, and the checksums of the managed content now on disk. The manifest is listed in `updated` only when its
  bytes changed.
- **FR-009**: `upgrade` MUST report `targetDir`, `fromVersion`, `toVersion`, `language`, `entrypoint`, `integrations`,
  `options`, `created`, `updated`, `removed`, `skipped` (`[{path, reason}]`) and `dryRun`. Lists are sorted and never
  null.
- **FR-010**: `--dry-run` MUST report exactly what a real run would, and write or delete nothing.
- **FR-011**: The errors of User Story 5 MUST use the classes and exit codes of D6. Error codes are unique at their
  origin.
- **FR-012**: Text output MUST print a one-line summary (`Upgraded <dir> from <v1> to <v2>: …`, `Would upgrade …` for
  dry runs, `<dir> is up to date …` when nothing changes) followed by one line per changed or skipped path, without
  ANSI colours.
- **FR-013**: The golden test data MUST be regenerated (D7). No other change to the default output is allowed.

### Key Entities

- **Manifest**: what generated a repository (D1) and the checksum of each managed file's managed content.
- **Managed file**: a generated file inside D2. Its managed content is the whole file, except for CLAUDE.md, where it
  is the D3 block.
- **Upgrade plan**: compares the recorded manifest, the new rendering and the files on disk, and yields the
  created/updated/removed/skipped/conflict sets, the files to write and the new manifest.
- **Upgrade result**: what was (or would be) changed, plus the from/to versions and the selection.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: After `upgrade` on any generated repository, 100% of its managed content equals what the installed
  initializr generates for the recorded selection (CLAUDE.md: the block), skipped CLAUDE.md excepted.
- **SC-002**: 0 bytes outside the managed set change across every upgrade scenario (application code, dependencies,
  specs, project text in CLAUDE.md).
- **SC-003**: 0 locally modified files are overwritten or deleted without `--force`.
- **SC-004**: Running `upgrade` twice in a row: the second run reports no changes.
- **SC-005**: Every failure mode in User Story 5 gives a distinct, documented exit code and a machine-readable error
  an agent can act on without reading prose.

## Assumptions

- Repositories generated before this feature have no manifest and are not supported. They get the User Story 5.1
  error. Adopting such a repository by hand (writing a manifest) is outside the scope of this task.
- Migrating application code or Go dependencies is out of scope (issue #17).
- The version recorded is the version of the running binary (`dev` for local and test builds), the same value
  `initializr version` prints.
- The MCP server (#15) is a separate entrypoint. Exposing `upgrade` there is in scope only if #15 has merged by the
  time this task rebases. Otherwise it is recorded as a follow-up in the PR.

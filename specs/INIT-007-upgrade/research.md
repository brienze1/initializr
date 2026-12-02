# Research: `initializr upgrade`

Every item below was settled from the code on `origin/main` (d36cf13) or by the supervisor. No unknowns remain.

## R1 — Detecting local modifications

- **Decision**: The manifest stores a sha256 of each managed file's managed content as initializr wrote it. A file is
  locally modified when its current checksum differs from both the recorded checksum and the new rendering's
  checksum (spec D4).
- **Rationale**: This works offline and without git (a generated repo may not be committed yet), and it is
  deterministic and cheap. Comparing with the new rendering first means a user who already applied the change by
  hand never gets a false conflict.
- **Alternatives considered**: (a) A git diff against the initial commit. Rejected: it needs git and history, and
  breaks after squashes or rebases. (b) Storing full copies of the managed files. Rejected: it duplicates ~1 MB into
  every repository. (c) Modification times. Rejected: they are not preserved by clone or checkout.

## R2 — CLAUDE.md

- **Decision**: A managed block between `<!-- initializr:begin -->` and `<!-- initializr:end -->` lines. The checksum
  covers the block only. Missing or malformed markers mean CLAUDE.md is skipped with a reason, even with `--force`
  (supervisor Q1=B plus addition).
- **Rationale**: Teams add rules to CLAUDE.md, and whole-file management would turn every such edit into a conflict.
  HTML comments are invisible when rendered and are ignored by Claude Code's reading of the file.

## R3 — Where coded errors originate

- **Decision**: "No manifest" and "invalid manifest" are raised by the manifest persistence. A rejected selection is
  raised by the existing `GenerationValidator` (unchanged codes). Conflicts are raised by a new `UpgradeValidator`
  implementing `usecase.ValidateUpgrade` on `UpgradePlan.HasConflicts()`. Read and remove I/O errors are raised by
  the target persistence.
- **Rationale**: `services.md` Rule 7 forbids coded errors in services, and its example is exactly an integration
  validator that calls the entity rule. `generate` already raises its conflict from the target persistence.

## R4 — Version source

- **Decision**: A `usecase.ReadVersion`, implemented by `persistence.NewVersionPersistence()`, which reads
  `properties.Properties().Build.Version` inline.
- **Rationale**: Application code may not import infra. `architecture.md` allows integration to read properties
  inline. Test binaries are built without ldflags, so the version is `dev` and the manifest bytes stay deterministic
  for the golden.
- **Alternatives considered**: Passing the version through the request DTO. Rejected: the DTO would carry server
  state instead of user input, and the MCP entrypoint would have to repeat it.

## R5 — Re-render through the existing pipeline

- **Decision**: `Manifest.GenerationRequest()` rebuilds a `GenerationRequest` (name, module, language, entrypoint,
  integrations, options; `DryRun`/`Force` unused). It goes through the existing `GenerationValidator` (which
  re-validates and resolves option defaults) and the existing `ProjectRenderer`. The rendered file list is then
  filtered with `GeneratedFile.IsManaged()`.
- **Rationale**: The managed files are identical to what `new` would produce today, by construction, and
  `generation_request.go` (shared with parallel tasks) needs no change. Rendering also produces go.mod/go.sum and
  application files; they are discarded and never compared or written.

## R6 — Writing and removing

- **Decision**: Reuse `TargetPersistence.Write` (rollback of created files) for created and updated files plus the
  manifest, then a new `Remove` for retired files. Empty directories are kept.
- **Rationale**: This matches `new`'s failure semantics, and writes happen before deletes, so a failed write never
  leaves retired files deleted.

## R7 — Manifest format

- **Decision**: JSON, `encoding/json` with a 2-space indent and a trailing newline. Map keys are sorted by the
  encoder. `schemaVersion: "1"`. Only `"1"` is accepted. See contracts/manifest.md.
- **Rationale**: Deterministic bytes (golden), human-diffable in PRs, and the same tooling agents already parse for
  `-o json`.

## R8 — Error codes

- **Decision**: New codes `INIT-21400`, `INIT-22400`, `INIT-23400`, `INIT-21409`, `INIT-21500`, `INIT-21507`, `INIT-22507`, `INIT-24507`,
  `INIT-23507`.
- **Rationale**: Existing codes run up to `INIT-15500`. Parallel tasks are adding codes in the teens, so starting at
  21 avoids collisions on rebase. Codes are unique at their origin (`error-handler.md`).

## R9 — MCP

- **Decision**: If #15 has merged by the time this task rebases, add an `upgrade` tool wired to the same controller.
  Otherwise list it as a follow-up in the PR.

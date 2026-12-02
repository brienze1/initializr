# Data Model: `initializr upgrade`

## Manifest (`entity.Manifest`)

| Field | Type | Rule |
|---|---|---|
| Version | string | initializr version that last wrote the manifest (`new` or `upgrade`) |
| Name | ProjectName | as generated; re-validated on upgrade |
| Module | ModulePath | as generated; re-validated on upgrade |
| Language | string | catalog language id |
| Entrypoint | string | block id |
| Integrations | []string | block ids, verbatim, sorted |
| Options | map[string]string | fully resolved (defaults included) |
| Checksums | map[string]string | managed path → sha256 hex of its managed content |

- `NewManifest(version, request, files)` takes `Checksum()` of every file where `IsManaged()` holds.
- `GenerationRequest()` turns the recorded selection back into a request.
- `ManifestPath = ".initializr.json"`. The manifest is never itself a managed file.

## GeneratedFile additions

- `IsManaged()`: the path starts with `.claude/skills/`, `.claude/commands/` or `.specify/` but not
  `.specify/memory/`, or equals `CLAUDE.md`.
- `ManagedContent()`: for CLAUDE.md, the bytes from the start of the line `<!-- initializr:begin -->` through the end
  of the line `<!-- initializr:end -->` (newline included). `ok=false` unless there is exactly one begin line,
  exactly one end line, and begin comes before end. Marker lines are matched after trimming surrounding whitespace.
  For other files: the whole content, `ok=true`.
- `Checksum()`: sha256 hex of `ManagedContent()`.
- `WithManagedContentOf(rendered)`: for CLAUDE.md, the file's own content with its block replaced by the rendered
  block. For other files: the rendered content.

## UpgradeRequest

`TargetDir` (default `.`), `DryRun`, `Force`.

## ProjectSnapshot

`Path` (absolute repo dir) and `Files` (the requested paths that exist on disk, with their content). `TargetState()`
→ `{Path, Exists: true, IsDirectory: true, Entries: paths of Files}`.

## UpgradePlan — classification

For each path *p* in the union of rendered managed paths (R) and recorded checksums (M). Recorded keys that fail
`IsManaged()` or are not clean relative slash paths (`path.Clean(p) == p`, not absolute, no `..` segment, no `\`)
are ignored entirely and dropped from the next manifest:

| R has p | disk has p | condition | outcome |
|---|---|---|---|
| yes | no | — | **created** (write rendered) |
| yes | yes | p = CLAUDE.md and disk markers missing or malformed | **skipped** (reason); recorded checksum kept |
| yes | yes | disk checksum = rendered checksum | **unchanged** |
| yes | yes | M[p] exists and disk checksum = M[p] | **updated** |
| yes | yes | otherwise | **conflict**; with `--force` → **updated** |
| no | yes | M[p] exists and disk checksum = M[p] | **removed** |
| no | yes | otherwise | **conflict**; with `--force` → **removed** |
| no | no | — | dropped silently |

For CLAUDE.md, "disk checksum" is the checksum of the on-disk block. An update writes `disk.WithManagedContentOf
(rendered)`, which keeps the text outside the block.

- **Next manifest**: the new version and the generation's resolved selection. Checksums = rendered checksums for
  every rendered managed path, except a skipped CLAUDE.md, which keeps its recorded checksum if it had one.
- `HasConflicts()` = conflicts exist and not `Force`.
- `Writes(manifestFile)` = created + updated files (sorted), then **last** the manifest file when its bytes differ
  from the snapshot's `.initializr.json`. Writing it last means a failed write leaves the previous manifest in place.
- `ResultFor(manifestFile)`: `updated` includes `.initializr.json` when it is written. All lists are sorted.

## UpgradeResult

`TargetDir`, `FromVersion` (recorded), `ToVersion` (installed), `Language`, `Entrypoint`, `Integrations`, `Options`,
`Created`, `Updated`, `Removed`, `Skipped []SkippedFile{Path, Reason}` and `DryRun`. `ChangeCount()` =
created + updated + removed.

Skip reason (CLAUDE.md): `"no initializr:begin/initializr:end markers; add them around the generated rules to let upgrade manage this file"`.

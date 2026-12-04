# Data Model: Generated services enforce a 150-character line limit

No domain entity, DTO or persisted model changes. The feature touches generator output only.

| Concept | Where it lives | Shape / rules |
|---|---|---|
| Line-length limit | generated `Makefile` (`wrap-lines`), `.editorconfig`, docs | the constant `150`; a tab counts as 4 columns |
| Generated file (`entity.GeneratedFile`) | `internal/domain/entity/generated_file.go` (unchanged) | `Path`, `Content`; for a `Path` ending in `.go`, `Content` is now gofmt-formatted before it leaves the renderer |
| Render format error | `internal/integration/renderer/project_renderer.go` | `errs.InternalServerError(cause, "INIT-16500", "failed to format generated Go file <path>")` — internal class, same exit code as the other template defects (`INIT-09500`, `INIT-10500`) |

State: none. The renderer is a pure function of (templates, request); formatting is deterministic, so the golden
checksums stay stable run to run.

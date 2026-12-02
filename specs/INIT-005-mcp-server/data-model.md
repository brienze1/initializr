# Data Model: MCP server over the same controllers

No new domain or persistence entities. The tools carry the existing entrypoint DTOs.

| Name | Where | Shape |
|---|---|---|
| `catalog` tool input | — | `{}` (schema `{"type":"object"}`) |
| `new` tool input | `dto.GenerateRequest` | `language`, `name`, `module`, `dir`, `entrypoint`: string · `with`: string[] · `options`: object of string · `dryRun`, `force`: boolean. None is required in the schema; `language`/`name`/`module` are enforced by the controller validator (`INIT-02400`). Unknown keys → `INIT-05400`. |
| Success envelope | `dto.SuccessEnvelope` | `{schemaVersion: "1", command: "<tool>", result: CatalogResponse \| GenerateResponse}` |
| Error envelope | `dto.ErrorEnvelope` | `{schemaVersion: "1", command: "<tool>", error: {code, class, message, field?, details?[]}}` |
| Tool result | MCP `CallToolResult` | `content: [{type: "text", text: <envelope JSON>}]`, `structuredContent: <envelope>`, `isError: true` on failure only |

Error classes come from `errorclass` (`invalid_input`, `target_conflict`, `filesystem`, `internal`), the same as
the CLI.

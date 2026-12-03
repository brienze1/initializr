# Contract: initializr command declarations (CLI + MCP)

## Package `internal/integration/entrypoint/route` (initializr)

```go
type CommandHandler func(ctx context.Context, arguments json.RawMessage) (any, error)

type Input struct {
	Name       string          // JSON / MCP property name, e.g. "dryRun"
	Flag       string          // terminal flag, e.g. "dry-run"; "" = not a flag
	Positional bool            // terminal positional argument (in usage as <Name>)
	Option     string          // block option it sets, e.g. "db-schema"; "" = not a block option
	Kind       enums.InputKind // inputkind.Text | Flag | List | Map
	Help       string
	AgentNote  string          // appended to the MCP description only
}

type Command struct {
	Name             string
	Description      string
	AgentNote        string
	ReadOnly         bool
	Inputs           []Input
	PayloadErrorCode string // "" = arguments are ignored (no decoding)
	Handle           CommandHandler
}
```

Rendering rules (bindings in `internal/infra/server/cli/` and `internal/infra/server/mcp/`):

- Terminal: `Use` = `Name` + ` <Name>` per positional input; `Short` = `Description`; `Args` = at most the number of
  positional inputs (`cobra.NoArgs` when none); one flag per input with `Flag != ""` (Text → string, Flag → bool,
  List → string slice, Map → none in this contract); flag help = `Help`, plus `, comma-separated or repeated` for List.
  RunE builds a JSON object from the positional argument (when given) and every flag with `Changed`, keyed by input
  `Name`, calls `Handle`, and presents the result with the existing presenter.
- Agent: tool `Name`; description = `Description` (+ `. ` + `AgentNote`); `ReadOnlyHint` = `ReadOnly`; input schema
  per research R11; each property description = `Help` (+ `. ` + `AgentNote`). Tool order = declaration order
  (`catalog`, `new`).
- Decoding (`route/arguments.go`, inside `Handle`): empty/`null` arguments = empty request; strict JSON decoding into
  the request DTO with unknown fields rejected; each present input with `Option != ""` is moved into `options[Option]`;
  a different value already in `options` fails. Any failure → `errs.BadRequestError(..., PayloadErrorCode)`
  (class `invalid_input`, exit code 2 / MCP `isError: true`), conflict details `{attribute: <input name>, messages:
  ["conflicts with options.<option>"]}`.

## `route.Catalog(controller adapter.CatalogController) Command`

| Field | Value |
|---|---|
| Name | `catalog` |
| Description | `List the languages, blocks and block options that can be generated` |
| AgentNote | `Same result as ` + "`initializr catalog -o json`" |
| ReadOnly | true |
| Inputs | none (MCP schema stays `{"type":"object"}`) |
| PayloadErrorCode | "" |

## `route.Generate(controller adapter.GenerateController) Command`

| Field | Value |
|---|---|
| Name | `new` |
| Description | `Generate a new repository` |
| AgentNote | `Same as ` + "`initializr new`" + `; errors carry the CLI error contract so the call can be corrected and retried` |
| ReadOnly | false |
| PayloadErrorCode | `INIT-05400` |

Inputs, in this order:

| Name | Flag | Pos. | Option | Kind | Help | AgentNote |
|---|---|---|---|---|---|---|
| language | — | yes | — | Text | `language to generate, e.g. go (see the catalog)` | — |
| name | name | | | Text | `project name (lowercase letters, digits and dashes)` | |
| module | module | | | Text | `Go module path, e.g. github.com/acme/orders` | |
| dir | dir | | | Text | `target directory (default ./<name>)` | `Relative paths resolve against the server's working directory, so prefer absolute paths` |
| entrypoint | entrypoint | | | Text | `entrypoint blocks, comma-separated (default api), e.g. api,worker` | |
| with | with | | | List | `integration blocks` | |
| options | — | | | Map | `block options by name, e.g. {"server": "gin", "auth": "none"} (see the catalog for each block's options)` | |
| auth | auth | | auth | Text | `authentication of the api's authenticated route group: jwt or none (default jwt)` | |
| dbSchema | db-schema | | db-schema | Text | `who owns each database schema: external or owned, for all instances or per instance (orders=owned,catalog=external); default external` | |
| server | server | | server | Text | `HTTP server of the api entrypoint: fiber or gin (default fiber)` | |
| dryRun | dry-run | | | Flag | `list the files without writing anything` | |
| force | force | | | Flag | `generate into a non-empty directory` | |
| git | git | | | Flag | `initialize a git repository on main with one commit of the generated files` | |
| github | github | | | Text | `create the GitHub repository owner/name and push main (implies git; token from GH_TOKEN or GITHUB_TOKEN)` | |
| visibility | visibility | | | Text | `visibility of the GitHub repository: private or public (default private)` | |

Resulting texts (what the BDD scenarios assert):

- `initializr new --help` contains e.g. `integration blocks, comma-separated or repeated`,
  `target directory (default ./<name>)`, `implies git; token from GH_TOKEN or GITHUB_TOKEN`.
- MCP `new` tool description: ``Generate a new repository. Same as `initializr new`; errors carry the CLI error
  contract so the call can be corrected and retried``.
- MCP `catalog` tool description: ``List the languages, blocks and block options that can be generated. Same result
  as `initializr catalog -o json` ``.
- MCP `dir` description: `target directory (default ./<name>). Relative paths resolve against the server's working
  directory, so prefer absolute paths`; `with`: `integration blocks`; every other description equals its Help.

Unchanged: flag names, the `-o/--output` persistent flag, `version` and `mcp` commands (infra only), exit codes,
error codes (`INIT-02400` controller validation, `INIT-05400` payload), envelopes, JSON output.

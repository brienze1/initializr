package route

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
	"github.com/brienze1/initializr/internal/integration/entrypoint/enums/inputkind"
	"github.com/brienze1/initializr/pkg/errs"
)

const generatePayloadErrorCode = "INIT-05400"

var generateInputs = []Input{
	{Name: "language", Positional: true, Kind: inputkind.Text, Help: "language to generate, e.g. go (see the catalog)"},
	{Name: "name", Flag: "name", Kind: inputkind.Text, Help: "project name (lowercase letters, digits and dashes)"},
	{Name: "module", Flag: "module", Kind: inputkind.Text, Help: "Go module path, e.g. github.com/acme/orders"},
	{Name: "dir", Flag: "dir", Kind: inputkind.Text, Help: "target directory (default ./<name>)", AgentNote: "Relative paths resolve against the server's working directory, so prefer absolute paths"},
	{Name: "entrypoint", Flag: "entrypoint", Kind: inputkind.Text, Help: "entrypoint blocks, comma-separated (default api), e.g. api,worker"},
	{Name: "runtime", Flag: "runtime", Kind: inputkind.Text, Help: "hosting runtime: server or lambda (default server)"},
	{Name: "with", Flag: "with", Kind: inputkind.List, Help: "integration blocks"},
	{Name: "options", Kind: inputkind.Map, Help: `block options by name, e.g. {"server": "gin", "auth": "none"} (see the catalog for each block's options)`},
	{Name: "auth", Flag: "auth", Option: "auth", Kind: inputkind.Text, Help: "authentication of the api's authenticated route group: jwt or none (default jwt)"},
	{Name: "dbSchema", Flag: "db-schema", Option: "db-schema", Kind: inputkind.Text, Help: "who owns each database schema: external or owned, for all instances or per instance (orders=owned,catalog=external); default external"},
	{Name: "deploy", Flag: "deploy", Option: "deploy", Kind: inputkind.Text, Help: "deploy artifacts of the lambda runtime: none or lambda-cloudformation (default none)"},
	{Name: "emailProvider", Flag: "email-provider", Option: "email-provider", Kind: inputkind.Text, Help: "email client of the email block: smtp or resend (default smtp)"},
	{Name: "server", Flag: "server", Option: "server", Kind: inputkind.Text, Help: "HTTP server of the api entrypoint: fiber or gin (default fiber)"},
	{Name: "dryRun", Flag: "dry-run", Kind: inputkind.Flag, Help: "list the files without writing anything"},
	{Name: "force", Flag: "force", Kind: inputkind.Flag, Help: "generate into a non-empty directory"},
	{Name: "git", Flag: "git", Kind: inputkind.Flag, Help: "initialize a git repository on main with one commit of the generated files"},
	{Name: "github", Flag: "github", Kind: inputkind.Text, Help: "create the GitHub repository owner/name and push main (implies git; token from GH_TOKEN or GITHUB_TOKEN)"},
	{Name: "visibility", Flag: "visibility", Kind: inputkind.Text, Help: "visibility of the GitHub repository: private or public (default private)"},
}

func Generate(controller adapter.GenerateController) Command {
	return Command{
		Name:        "new",
		Description: "Generate a new repository",
		AgentNote:   "Same as `initializr new`; errors carry the CLI error contract so the call can be corrected and retried",
		Inputs:      generateInputs,
		Handle: func(ctx context.Context, arguments json.RawMessage) (any, error) {
			var request dto.GenerateRequest
			trimmed := bytes.TrimSpace(arguments)
			if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
				return controller.Handle(ctx, request)
			}
			fields := map[string]json.RawMessage{}
			if err := json.Unmarshal(trimmed, &fields); err != nil {
				return nil, errs.BadRequestError(err.Error(), generatePayloadErrorCode)
			}
			if err := mergeOptions(fields, generateInputs, generatePayloadErrorCode); err != nil {
				return nil, err
			}
			merged, err := json.Marshal(fields)
			if err != nil {
				return nil, errs.BadRequestError(err.Error(), generatePayloadErrorCode)
			}
			decoder := json.NewDecoder(bytes.NewReader(merged))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&request); err != nil {
				return nil, errs.BadRequestError(err.Error(), generatePayloadErrorCode)
			}
			return controller.Handle(ctx, request)
		},
	}
}

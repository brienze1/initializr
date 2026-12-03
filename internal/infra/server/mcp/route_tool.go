package mcp

import (
	"context"
	"encoding/json"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/brienze1/initializr/internal/integration/entrypoint/enums/inputkind"
	"github.com/brienze1/initializr/internal/integration/entrypoint/route"
)

const agentNoteSeparator = ". "

func registerRouteTool(server *sdk.Server, command route.Command) {
	server.AddTool(&sdk.Tool{
		Name:        command.Name,
		Description: agentText(command.Description, command.AgentNote),
		InputSchema: inputSchema(command.Inputs),
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: command.ReadOnly},
	}, func(ctx context.Context, request *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		response, err := command.Handle(ctx, request.Params.Arguments)
		if err != nil {
			return failure(ctx, command.Name, err, request.Params.Arguments)
		}
		return success(command.Name, response)
	})
}

func agentText(text, note string) string {
	if note == "" {
		return text
	}
	return text + agentNoteSeparator + note
}

func inputSchema(inputs []route.Input) any {
	if len(inputs) == 0 {
		return json.RawMessage(`{"type":"object"}`)
	}
	properties := make(map[string]*jsonschema.Schema, len(inputs))
	for _, input := range inputs {
		property := kindSchema(input)
		property.Description = agentText(input.Help, input.AgentNote)
		properties[input.Name] = property
	}
	return &jsonschema.Schema{
		Type:                 "object",
		Properties:           properties,
		AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
	}
}

func kindSchema(input route.Input) *jsonschema.Schema {
	switch input.Kind {
	case inputkind.Flag:
		return &jsonschema.Schema{Type: "boolean"}
	case inputkind.List:
		return &jsonschema.Schema{Type: "array", Items: &jsonschema.Schema{Type: "string"}}
	case inputkind.Map:
		return &jsonschema.Schema{Type: "object", AdditionalProperties: &jsonschema.Schema{Type: "string"}}
	default:
		return &jsonschema.Schema{Type: "string"}
	}
}

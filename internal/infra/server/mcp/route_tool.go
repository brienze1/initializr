package mcp

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/brienze1/initializr/internal/infra/dependency/entrypoint"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
	"github.com/brienze1/initializr/internal/integration/entrypoint/enums/inputkind"
	"github.com/brienze1/initializr/internal/integration/entrypoint/route"
	"github.com/brienze1/initializr/pkg/errs"
)

const agentNoteSeparator = ". "

func registerRouteTool(server *sdk.Server, command route.Command) {
	var schema any = json.RawMessage(`{"type":"object"}`)
	if len(command.Inputs) > 0 {
		properties := make(map[string]*jsonschema.Schema, len(command.Inputs))
		for _, input := range command.Inputs {
			property := &jsonschema.Schema{Type: "string"}
			switch input.Kind {
			case inputkind.Flag:
				property = &jsonschema.Schema{Type: "boolean"}
			case inputkind.List:
				property = &jsonschema.Schema{Type: "array", Items: &jsonschema.Schema{Type: "string"}}
			case inputkind.Map:
				property = &jsonschema.Schema{Type: "object", AdditionalProperties: &jsonschema.Schema{Type: "string"}}
			}
			property.Description = agentText(input.Help, input.AgentNote)
			properties[input.Name] = property
		}
		schema = &jsonschema.Schema{
			Type:                 "object",
			Properties:           properties,
			AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
		}
	}
	server.AddTool(&sdk.Tool{
		Name:        command.Name,
		Description: agentText(command.Description, command.AgentNote),
		InputSchema: schema,
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: command.ReadOnly},
	}, func(ctx context.Context, request *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		response, err := command.Handle(ctx, request.Params.Arguments)
		if err == nil {
			return toolResult(dto.NewSuccessEnvelope(command.Name, response), false)
		}
		var baseErr errs.BaseError
		if !errors.As(err, &baseErr) && !errors.As(entrypoint.GetErrorHandler().Handle(ctx, err, request.Params.Arguments), &baseErr) {
			baseErr = errs.InternalServerError(err, "INIT-11500", "unexpected error")
		}
		return toolResult(dto.NewErrorEnvelope(command.Name, dto.NewErrorResponse(baseErr)), true)
	})
}

func agentText(text, note string) string {
	if note == "" {
		return text
	}
	return text + agentNoteSeparator + note
}

package mcp

import (
	"bytes"
	"context"
	"encoding/json"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/brienze1/initializr/pkg/errs"
)

type payloadToolHandler[T any] func(ctx context.Context, payload T) (*sdk.CallToolResult, error)

func validatePayload[T any](command, errCode string, handle payloadToolHandler[T]) sdk.ToolHandler {
	return func(ctx context.Context, request *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		payload, err := decodePayload[T](request.Params.Arguments)
		if err != nil {
			return failure(ctx, command, errs.BadRequestError(err.Error(), errCode), request.Params.Arguments)
		}
		return handle(ctx, payload)
	}
}

func decodePayload[T any](arguments json.RawMessage) (T, error) {
	var payload T
	trimmed := bytes.TrimSpace(arguments)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return payload, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&payload)
	return payload, err
}

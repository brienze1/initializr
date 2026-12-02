package mcp

import (
	"context"
	"encoding/json"
	"errors"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/brienze1/initializr/internal/infra/dependency/entrypoint"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
	"github.com/brienze1/initializr/pkg/errs"
)

func success(command string, result any) (*sdk.CallToolResult, error) {
	return toolResult(dto.NewSuccessEnvelope(command, result), false)
}

func failure(ctx context.Context, command string, err error, input any) (*sdk.CallToolResult, error) {
	return toolResult(dto.NewErrorEnvelope(command, dto.NewErrorResponse(asBaseError(ctx, err, input))), true)
}

func toolResult(envelope any, isError bool) (*sdk.CallToolResult, error) {
	encoded, err := json.Marshal(envelope)
	if err != nil {
		return nil, err
	}
	return &sdk.CallToolResult{
		Content:           []sdk.Content{&sdk.TextContent{Text: string(encoded)}},
		StructuredContent: envelope,
		IsError:           isError,
	}, nil
}

func asBaseError(ctx context.Context, err error, input any) errs.BaseError {
	var baseErr errs.BaseError
	if errors.As(err, &baseErr) {
		return baseErr
	}
	if errors.As(entrypoint.GetErrorHandler().Handle(ctx, err, input), &baseErr) {
		return baseErr
	}
	return errs.InternalServerError(err, "INIT-11500", "unexpected error")
}

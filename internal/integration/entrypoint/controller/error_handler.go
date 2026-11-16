package controller

import (
	"context"
	"errors"

	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/pkg/errs"
	"github.com/brienze1/initializr/pkg/logger"
)

type errorHandler struct{}

func NewErrorHandler() adapter.ErrorHandler {
	return &errorHandler{}
}

func (e *errorHandler) Handle(ctx context.Context, err error, input any) error {
	logger.Error(ctx, err, "Started", input)

	var customErr errs.BaseError
	if !errors.As(err, &customErr) {
		customErr = errs.InternalServerError(err, "UNK-00500", "Unknown error")
	}

	logger.Error(ctx, customErr, "Finished", input)
	return customErr
}

package controller

import (
	"context"
	"fmt"

	"github.com/brienze1/initializr/pkg/errs"
	"github.com/brienze1/initializr/pkg/logger"
)

func handlePanic(ctx context.Context, input any, recovered any) error {
	err := errs.PanicError(fmt.Sprint("recovered panic: ", recovered))
	logger.Error(ctx, err, "Panic occurred", input)
	return err
}

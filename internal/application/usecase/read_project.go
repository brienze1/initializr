package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type ReadProject interface {
	ReadFiles(ctx context.Context, dir string, paths []string) (entity.ProjectSnapshot, error)
}

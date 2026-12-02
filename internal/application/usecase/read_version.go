package usecase

import "context"

type ReadVersion interface {
	Version(ctx context.Context) string
}

package persistence

import (
	"context"

	"github.com/brienze1/initializr/internal/infra/properties"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/pkg/logger"
)

type versionPersistence struct{}

func NewVersionPersistence() adapter.VersionPersistence {
	return &versionPersistence{}
}

func (v *versionPersistence) Version(ctx context.Context) string {
	logger.Debug(ctx, "Started")

	version := properties.Properties().Build.Version

	logger.Debug(ctx, "Finished", version)
	return version
}

package service

import (
	"context"

	"github.com/brienze1/initializr/internal/application/adapter"
	"github.com/brienze1/initializr/internal/application/usecase"
	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/pkg/logger"
)

type upgradeProject struct {
	readManifest       usecase.ReadManifest
	validateGeneration usecase.ValidateGeneration
	renderProject      usecase.RenderProject
	readProject        usecase.ReadProject
	readVersion        usecase.ReadVersion
	validateUpgrade    usecase.ValidateUpgrade
	encodeManifest     usecase.EncodeManifest
	writeProject       usecase.WriteProject
	removeFiles        usecase.RemoveFiles
}

func NewUpgradeProjectService(
	readManifest usecase.ReadManifest,
	validateGeneration usecase.ValidateGeneration,
	renderProject usecase.RenderProject,
	readProject usecase.ReadProject,
	readVersion usecase.ReadVersion,
	validateUpgrade usecase.ValidateUpgrade,
	encodeManifest usecase.EncodeManifest,
	writeProject usecase.WriteProject,
	removeFiles usecase.RemoveFiles,
) adapter.UpgradeProjectService {
	return &upgradeProject{
		readManifest:       readManifest,
		validateGeneration: validateGeneration,
		renderProject:      renderProject,
		readProject:        readProject,
		readVersion:        readVersion,
		validateUpgrade:    validateUpgrade,
		encodeManifest:     encodeManifest,
		writeProject:       writeProject,
		removeFiles:        removeFiles,
	}
}

func (u *upgradeProject) Upgrade(ctx context.Context, request entity.UpgradeRequest) (entity.UpgradeResult, error) {
	logger.Info(ctx, "Started", request)

	request.Normalize()
	manifest, err := u.readManifest.Read(ctx, request.TargetDir)
	if err != nil {
		return entity.UpgradeResult{}, err
	}

	generation := manifest.GenerationRequest()
	generation.Normalize()
	generation, err = u.validateGeneration.Validate(ctx, generation)
	if err != nil {
		return entity.UpgradeResult{}, err
	}

	rendered, err := u.renderProject.Render(ctx, generation)
	if err != nil {
		return entity.UpgradeResult{}, err
	}

	snapshot, err := u.readProject.ReadFiles(ctx, request.TargetDir, manifest.SnapshotPaths(rendered))
	if err != nil {
		return entity.UpgradeResult{}, err
	}

	plan := entity.NewUpgradePlan(request, manifest, generation, rendered, snapshot, u.readVersion.Version(ctx))
	if err := u.validateUpgrade.Validate(ctx, plan); err != nil {
		return entity.UpgradeResult{}, err
	}

	manifestFile, err := u.encodeManifest.Encode(ctx, plan.Next)
	if err != nil {
		return entity.UpgradeResult{}, err
	}

	if request.ShouldWrite() {
		if err := u.writeProject.Write(ctx, plan.Target(), plan.Writes(manifestFile)); err != nil {
			return entity.UpgradeResult{}, err
		}
		if err := u.removeFiles.Remove(ctx, plan.Target(), plan.Removed); err != nil {
			return entity.UpgradeResult{}, err
		}
	}
	result := plan.ResultFor(manifestFile)

	logger.Info(ctx, "Finished", request, result)
	return result, nil
}

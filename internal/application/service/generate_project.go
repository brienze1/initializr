package service

import (
	"context"

	"github.com/brienze1/initializr/internal/application/adapter"
	"github.com/brienze1/initializr/internal/application/usecase"
	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/pkg/logger"
)

type generateProject struct {
	validateGeneration        usecase.ValidateGeneration
	validatePublication       usecase.ValidatePublication
	inspectTarget             usecase.InspectTarget
	renderProject             usecase.RenderProject
	readVersion               usecase.ReadVersion
	encodeManifest            usecase.EncodeManifest
	writeProject              usecase.WriteProject
	restoreTarget             usecase.RestoreTarget
	findAccount               usecase.FindAccount
	ensureRepositoryAvailable usecase.EnsureRepositoryAvailable
	createRepository          usecase.CreateRepository
	deleteRepository          usecase.DeleteRepository
	commitProject             usecase.CommitProject
	pushProject               usecase.PushProject
}

func NewGenerateProjectService(
	validateGeneration usecase.ValidateGeneration,
	validatePublication usecase.ValidatePublication,
	inspectTarget usecase.InspectTarget,
	renderProject usecase.RenderProject,
	readVersion usecase.ReadVersion,
	encodeManifest usecase.EncodeManifest,
	writeProject usecase.WriteProject,
	restoreTarget usecase.RestoreTarget,
	findAccount usecase.FindAccount,
	ensureRepositoryAvailable usecase.EnsureRepositoryAvailable,
	createRepository usecase.CreateRepository,
	deleteRepository usecase.DeleteRepository,
	commitProject usecase.CommitProject,
	pushProject usecase.PushProject,
) adapter.GenerateProjectService {
	return &generateProject{
		validateGeneration:        validateGeneration,
		validatePublication:       validatePublication,
		inspectTarget:             inspectTarget,
		renderProject:             renderProject,
		readVersion:               readVersion,
		encodeManifest:            encodeManifest,
		writeProject:              writeProject,
		restoreTarget:             restoreTarget,
		findAccount:               findAccount,
		ensureRepositoryAvailable: ensureRepositoryAvailable,
		createRepository:          createRepository,
		deleteRepository:          deleteRepository,
		commitProject:             commitProject,
		pushProject:               pushProject,
	}
}

func (g *generateProject) Generate(ctx context.Context, request entity.GenerationRequest, publication entity.PublicationRequest) (entity.GenerationResult, error) {
	logger.Info(ctx, "Started", request, publication)

	validRequest := request
	validRequest.Normalize()
	validPublication := publication
	validPublication.Normalize()
	validRequest, err := g.validateGeneration.Validate(ctx, validRequest)
	if err != nil {
		return entity.GenerationResult{}, err
	}
	validPublication, err = g.validatePublication.Validate(ctx, validPublication)
	if err != nil {
		return entity.GenerationResult{}, err
	}

	target, err := g.inspectTarget.Inspect(ctx, validRequest)
	if err != nil {
		return entity.GenerationResult{}, err
	}
	if err := g.validatePublication.CheckTarget(ctx, validPublication, target); err != nil {
		return entity.GenerationResult{}, err
	}
	account, err := g.preflight(ctx, validPublication)
	if err != nil {
		return entity.GenerationResult{}, err
	}

	files, err := g.renderProject.Render(ctx, validRequest)
	if err != nil {
		return entity.GenerationResult{}, err
	}

	manifest, err := g.encodeManifest.Encode(ctx, entity.NewManifest(g.readVersion.Version(ctx), validRequest, files))
	if err != nil {
		return entity.GenerationResult{}, err
	}
	files = append(files, manifest)

	plan := entity.GenerationPlan{Request: validRequest, Files: files}
	publicationResult := validPublication.ResultFor("", entity.RemoteRepository{})
	if validRequest.ShouldWrite() {
		if err := g.writeProject.Write(ctx, target, files); err != nil {
			return entity.GenerationResult{}, err
		}
		if publicationResult, err = g.publish(ctx, validPublication, account, target, files); err != nil {
			return entity.GenerationResult{}, err
		}
	}
	result := plan.ResultFor(target).WithPublication(publicationResult)

	logger.Info(ctx, "Finished", request, publication, result)
	return result, nil
}

func (g *generateProject) preflight(ctx context.Context, publication entity.PublicationRequest) (entity.Account, error) {
	logger.Info(ctx, "Started", publication)

	account := entity.Account{}
	if publication.ShouldPublish() {
		found, err := g.findAccount.Find(ctx)
		if err != nil {
			return entity.Account{}, err
		}
		if err := g.ensureRepositoryAvailable.EnsureAvailable(ctx, publication.Repository); err != nil {
			return entity.Account{}, err
		}
		account = found
	}

	logger.Info(ctx, "Finished", publication, account)
	return account, nil
}

func (g *generateProject) publish(ctx context.Context, publication entity.PublicationRequest, account entity.Account, target entity.TargetState, files []entity.GeneratedFile) (entity.PublicationResult, error) {
	logger.Info(ctx, "Started", publication, account, map[string]any{"target": target.Path, "files": len(files)})

	var commit string
	var remote entity.RemoteRepository
	var err error
	if publication.ShouldCommit() {
		if commit, err = g.commitProject.Commit(ctx, target, files); err != nil {
			return entity.PublicationResult{}, g.restoreTarget.Restore(ctx, target, files, err)
		}
	}
	if publication.ShouldPublish() {
		if remote, err = g.createRepository.Create(ctx, publication, account); err != nil {
			return entity.PublicationResult{}, g.restoreTarget.Restore(ctx, target, files, err)
		}
		if err = g.pushProject.Push(ctx, target, remote); err != nil {
			return entity.PublicationResult{}, g.deleteRepository.Delete(ctx, remote, g.restoreTarget.Restore(ctx, target, files, err))
		}
	}
	result := publication.ResultFor(commit, remote)

	logger.Info(ctx, "Finished", publication, account, map[string]any{"target": target.Path, "files": len(files)}, result)
	return result, nil
}

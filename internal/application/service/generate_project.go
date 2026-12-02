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

	request.Normalize()
	publication.Normalize()
	request, err := g.validateGeneration.Validate(ctx, request)
	if err != nil {
		return entity.GenerationResult{}, err
	}
	publication, err = g.validatePublication.Validate(ctx, publication)
	if err != nil {
		return entity.GenerationResult{}, err
	}

	target, err := g.inspectTarget.Inspect(ctx, request)
	if err != nil {
		return entity.GenerationResult{}, err
	}
	if err := g.validatePublication.CheckTarget(ctx, publication, target); err != nil {
		return entity.GenerationResult{}, err
	}
	account, err := g.preflight(ctx, publication)
	if err != nil {
		return entity.GenerationResult{}, err
	}

	files, err := g.renderProject.Render(ctx, request)
	if err != nil {
		return entity.GenerationResult{}, err
	}

	plan := entity.GenerationPlan{Request: request, Files: files}
	publicationResult := publication.ResultFor("", entity.RemoteRepository{})
	if request.ShouldWrite() {
		if err := g.writeProject.Write(ctx, target, files); err != nil {
			return entity.GenerationResult{}, err
		}
		if publicationResult, err = g.publish(ctx, publication, account, target, files); err != nil {
			return entity.GenerationResult{}, err
		}
	}
	result := plan.ResultFor(target).WithPublication(publicationResult)

	logger.Info(ctx, "Finished", request, publication, result)
	return result, nil
}

func (g *generateProject) preflight(ctx context.Context, publication entity.PublicationRequest) (entity.Account, error) {
	if !publication.ShouldPublish() {
		return entity.Account{}, nil
	}
	account, err := g.findAccount.Find(ctx)
	if err != nil {
		return entity.Account{}, err
	}
	if err := g.ensureRepositoryAvailable.EnsureAvailable(ctx, publication.Repository); err != nil {
		return entity.Account{}, err
	}
	return account, nil
}

func (g *generateProject) publish(ctx context.Context, publication entity.PublicationRequest, account entity.Account, target entity.TargetState, files []entity.GeneratedFile) (entity.PublicationResult, error) {
	if !publication.ShouldCommit() {
		return publication.ResultFor("", entity.RemoteRepository{}), nil
	}
	commit, err := g.commitProject.Commit(ctx, target, files)
	if err != nil {
		return entity.PublicationResult{}, g.restoreTarget.Restore(ctx, target, files, err)
	}
	if !publication.ShouldPublish() {
		return publication.ResultFor(commit, entity.RemoteRepository{}), nil
	}
	remote, err := g.createRepository.Create(ctx, publication, account)
	if err != nil {
		return entity.PublicationResult{}, g.restoreTarget.Restore(ctx, target, files, err)
	}
	if err := g.pushProject.Push(ctx, target, remote); err != nil {
		return entity.PublicationResult{}, g.deleteRepository.Delete(ctx, remote, g.restoreTarget.Restore(ctx, target, files, err))
	}
	return publication.ResultFor(commit, remote), nil
}

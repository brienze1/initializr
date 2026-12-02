package persistence

import (
	"context"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	gitConfig "github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	gitHttp "github.com/go-git/go-git/v5/plumbing/transport/http"

	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/internal/infra/properties"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/pkg/errs"
	"github.com/brienze1/initializr/pkg/logger"
)

const (
	remoteName      = "origin"
	tokenUsername   = "x-access-token"
	fallbackName    = "initializr"
	fallbackEmail   = "initializr@users.noreply.github.com"
	secureURLPrefix = "https://"
)

type gitPersistence struct{}

func NewGitPersistence() adapter.GitPersistence {
	return &gitPersistence{}
}

func (g *gitPersistence) Commit(ctx context.Context, target entity.TargetState, files []entity.GeneratedFile) (string, error) {
	logger.Debug(ctx, "Started", map[string]any{"target": target.Path, "files": len(files)})

	branch := plumbing.NewBranchReferenceName(entity.DefaultBranch)
	repository, err := git.PlainInitWithOptions(target.Path, &git.PlainInitOptions{InitOptions: git.InitOptions{DefaultBranch: branch}})
	if err != nil {
		return "", commitError(err, "INIT-44502")
	}
	worktree, err := repository.Worktree()
	if err != nil {
		return "", commitError(err, "INIT-44502")
	}
	for _, file := range files {
		if err := worktree.AddWithOptions(&git.AddOptions{Path: file.Path, SkipStatus: true}); err != nil {
			return "", commitError(err, "INIT-44502")
		}
	}
	hash, err := worktree.Commit(entity.CommitMessage, &git.CommitOptions{Author: signature()})
	if err != nil {
		return "", commitError(err, "INIT-44502")
	}

	logger.Debug(ctx, "Finished", map[string]any{"target": target.Path, "commit": hash.String()})
	return hash.String(), nil
}

func (g *gitPersistence) Push(ctx context.Context, target entity.TargetState, repository entity.RemoteRepository) error {
	logger.Debug(ctx, "Started", map[string]any{"target": target.Path}, repository)

	local, err := git.PlainOpen(target.Path)
	if err != nil {
		return pushError(err, repository, "INIT-45502")
	}
	if _, err := local.CreateRemote(&gitConfig.RemoteConfig{Name: remoteName, URLs: []string{repository.CloneURL}}); err != nil {
		return pushError(err, repository, "INIT-45502")
	}
	branch := gitConfig.RefSpec("refs/heads/" + entity.DefaultBranch + ":refs/heads/" + entity.DefaultBranch)
	options := &git.PushOptions{RemoteName: remoteName, RefSpecs: []gitConfig.RefSpec{branch}}
	if strings.HasPrefix(repository.CloneURL, secureURLPrefix) {
		options.Auth = &gitHttp.BasicAuth{Username: tokenUsername, Password: properties.Properties().GitHub.Token}
	}
	if err := local.PushContext(ctx, options); err != nil {
		return pushError(err, repository, "INIT-45502")
	}

	logger.Debug(ctx, "Finished", map[string]any{"target": target.Path}, repository)
	return nil
}

func signature() *object.Signature {
	author := &object.Signature{Name: fallbackName, Email: fallbackEmail, When: time.Now()}
	global, err := gitConfig.LoadConfig(gitConfig.GlobalScope)
	if err == nil && global.User.Name != "" && global.User.Email != "" {
		author.Name, author.Email = global.User.Name, global.User.Email
	}
	return author
}

func commitError(err error, code string) errs.BaseError {
	return errs.RemoteError(err, "failed to commit the generated files", code, errs.ErrorDetails{Attribute: entity.FieldGit, Messages: []string{"commit failed"}})
}

func pushError(err error, repository entity.RemoteRepository, code string) errs.BaseError {
	return errs.RemoteError(err, "failed to push "+entity.DefaultBranch+" to "+repository.FullName, code, errs.ErrorDetails{Attribute: entity.FieldGitHub, Messages: []string{"push failed"}})
}

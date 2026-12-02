package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type GitResult struct {
	Branch string `json:"branch"`
	Commit string `json:"commit,omitempty"`
}

func NewGitResult(publication entity.PublicationResult) *GitResult {
	if !publication.HasGit() {
		return nil
	}
	return &GitResult{Branch: publication.Branch, Commit: publication.Commit}
}

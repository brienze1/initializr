package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type GitHubResult struct {
	Repository string `json:"repository"`
	Visibility string `json:"visibility"`
	URL        string `json:"url"`
	Pushed     bool   `json:"pushed"`
}

func NewGitHubResult(publication entity.PublicationResult) *GitHubResult {
	if !publication.HasGitHub() {
		return nil
	}
	return &GitHubResult{
		Repository: publication.Repository,
		Visibility: publication.Visibility,
		URL:        publication.URL,
		Pushed:     publication.Pushed,
	}
}

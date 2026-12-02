package entity

import (
	"strings"

	"github.com/brienze1/initializr/internal/domain/enums"
	"github.com/brienze1/initializr/internal/domain/enums/visibility"
)

const (
	FieldGit        = "git"
	FieldGitHub     = "github"
	FieldVisibility = "visibility"
	DefaultBranch   = "main"
	CommitMessage   = "Initial commit from initializr"
)

type PublicationRequest struct {
	Repository RepositoryName
	Visibility string
	Git        bool
}

func (p *PublicationRequest) Normalize() {
	p.Repository.Value = strings.TrimSpace(p.Repository.Value)
	p.Visibility = strings.ToLower(strings.TrimSpace(p.Visibility))
	p.Git = p.Git || p.ShouldPublish()
}

func (p *PublicationRequest) Validate() []FieldError {
	fieldErrors := []FieldError{}
	if p.ShouldPublish() {
		fieldErrors = append(fieldErrors, p.Repository.Validate()...)
	}
	switch {
	case p.Visibility == "":
	case !p.ShouldPublish():
		fieldErrors = append(fieldErrors, FieldError{Field: FieldVisibility, Message: "requires --github"})
	case visibility.GetVisibility(p.Visibility) == visibility.Unknown:
		fieldErrors = append(fieldErrors, FieldError{Field: FieldVisibility, Message: "unknown visibility \"" + p.Visibility + "\": use one of private, public"})
	}
	return fieldErrors
}

func (p *PublicationRequest) ShouldCommit() bool {
	return p.Git
}

func (p *PublicationRequest) ShouldPublish() bool {
	return !p.Repository.IsEmpty()
}

func (p *PublicationRequest) RequestedVisibility() enums.Visibility {
	if p.Visibility == "" {
		return visibility.Private
	}
	return visibility.GetVisibility(p.Visibility)
}

func (p *PublicationRequest) IsPrivate() bool {
	return p.RequestedVisibility() == visibility.Private
}

func (p *PublicationRequest) ConflictsWith(target TargetState) bool {
	return p.ShouldCommit() && target.IsRepository()
}

func (p *PublicationRequest) ResultFor(commit string, remote RemoteRepository) PublicationResult {
	if !p.ShouldCommit() {
		return PublicationResult{}
	}
	result := PublicationResult{Branch: DefaultBranch, Commit: commit}
	if !p.ShouldPublish() {
		return result
	}
	result.Repository = p.Repository.Value
	result.Visibility = p.RequestedVisibility().String()
	result.URL = p.Repository.URL()
	if remote.IsCreated() {
		result.URL = remote.URL
		result.Pushed = true
	}
	return result
}

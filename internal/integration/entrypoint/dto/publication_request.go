package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type PublicationRequest struct {
	GitHub     string `json:"github"`
	Visibility string `json:"visibility"`
	Git        bool   `json:"git"`
}

func (p PublicationRequest) ToEntity() entity.PublicationRequest {
	return entity.PublicationRequest{
		Repository: entity.RepositoryName{Value: p.GitHub},
		Visibility: p.Visibility,
		Git:        p.Git,
	}
}

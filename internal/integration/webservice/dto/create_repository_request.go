package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type CreateRepositoryRequest struct {
	Name     string `json:"name"`
	Private  bool   `json:"private"`
	AutoInit bool   `json:"auto_init"`
}

func NewCreateRepositoryRequest(publication entity.PublicationRequest) CreateRepositoryRequest {
	return CreateRepositoryRequest{Name: publication.Repository.Name(), Private: publication.IsPrivate(), AutoInit: false}
}

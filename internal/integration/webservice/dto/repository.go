package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type Repository struct {
	FullName string `json:"full_name"`
	HTMLURL  string `json:"html_url"`
	CloneURL string `json:"clone_url"`
}

func (r Repository) ToEntity() entity.RemoteRepository {
	return entity.RemoteRepository{FullName: r.FullName, URL: r.HTMLURL, CloneURL: r.CloneURL}
}

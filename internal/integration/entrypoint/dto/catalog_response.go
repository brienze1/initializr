package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type CatalogResponse struct {
	Languages []Language `json:"languages"`
}

func NewCatalogResponse(catalog entity.Catalog) CatalogResponse {
	languages := make([]Language, 0, len(catalog.Languages))
	for _, language := range catalog.Languages {
		languages = append(languages, NewLanguage(language))
	}
	return CatalogResponse{Languages: languages}
}

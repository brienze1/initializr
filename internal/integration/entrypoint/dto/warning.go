package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func NewWarnings(warnings []entity.Warning) []Warning {
	converted := make([]Warning, 0, len(warnings))
	for _, warning := range warnings {
		converted = append(converted, Warning{Code: warning.Code, Message: warning.Message})
	}
	return converted
}

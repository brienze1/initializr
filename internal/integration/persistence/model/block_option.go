package model

import "github.com/brienze1/initializr/internal/domain/entity"

type BlockOption struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Default     string   `json:"default"`
	Values      []string `json:"values"`
}

func (b BlockOption) ToEntity() entity.BlockOption {
	return entity.BlockOption{Name: b.Name, Description: b.Description, Default: b.Default, Values: append([]string{}, b.Values...)}
}

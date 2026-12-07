package model

import "github.com/brienze1/initializr/internal/domain/entity"

type BlockOption struct {
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	Default           string   `json:"default"`
	Values            []string `json:"values"`
	PerInstance       bool     `json:"perInstance"`
	DependencyNeutral bool     `json:"dependencyNeutral"`
}

func (b BlockOption) ToEntity() entity.BlockOption {
	return entity.BlockOption{Name: b.Name, Description: b.Description, Default: b.Default, Values: append([]string{}, b.Values...), PerInstance: b.PerInstance, DependencyNeutral: b.DependencyNeutral}
}

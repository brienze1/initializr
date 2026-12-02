package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type BlockOption struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Default     string   `json:"default"`
	Values      []string `json:"values"`
	PerInstance bool     `json:"perInstance"`
}

func NewBlockOption(option entity.BlockOption) BlockOption {
	return BlockOption{Name: option.Name, Description: option.Description, Default: option.Default, Values: append([]string{}, option.Values...), PerInstance: option.PerInstance}
}

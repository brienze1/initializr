package entity

import (
	"slices"
	"strings"
)

type BlockOption struct {
	Name              string
	Description       string
	Default           string
	Values            []string
	PerInstance       bool
	DependencyNeutral bool
}

func (b BlockOption) Allows(value string) bool {
	return slices.Contains(b.Values, value)
}

func (b BlockOption) ValuesText() string {
	return strings.Join(b.Values, ", ")
}

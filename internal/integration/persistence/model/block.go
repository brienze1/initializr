package model

import (
	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/internal/domain/enums/blockkind"
	"github.com/brienze1/initializr/internal/domain/enums/blockstatus"
)

type Block struct {
	Id             string        `json:"id"`
	Kind           string        `json:"kind"`
	Status         string        `json:"status"`
	Description    string        `json:"description"`
	Family         string        `json:"family"`
	Options        []BlockOption `json:"options"`
	Skills         []string      `json:"skills"`
	Requires       []string      `json:"requires"`
	FamilyRequires []string      `json:"familyRequires"`
	Instances      bool          `json:"instances"`
	Pairs          bool          `json:"pairs"`
}

func (b Block) ToEntity() entity.Block {
	options := make([]entity.BlockOption, 0, len(b.Options))
	for _, option := range b.Options {
		options = append(options, option.ToEntity())
	}
	return entity.Block{
		Id:             b.Id,
		Description:    b.Description,
		Kind:           blockkind.GetBlockKind(b.Kind),
		Status:         blockstatus.GetBlockStatus(b.Status),
		Options:        options,
		Family:         b.Family,
		Skills:         append([]string{}, b.Skills...),
		Requires:       append([]string{}, b.Requires...),
		FamilyRequires: append([]string{}, b.FamilyRequires...),
		Instances:      b.Instances,
		Pairs:          b.Pairs,
	}
}

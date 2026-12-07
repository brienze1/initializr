package entity

import (
	"github.com/brienze1/initializr/internal/domain/enums"
	"github.com/brienze1/initializr/internal/domain/enums/blockkind"
	"github.com/brienze1/initializr/internal/domain/enums/blockstatus"
)

type Block struct {
	Id             string
	Description    string
	Kind           enums.BlockKind
	Status         enums.BlockStatus
	Family         string
	Options        []BlockOption
	Skills         []string
	Requires       []string
	FamilyRequires []string
	Instances      bool
	Pairs          bool
}

func (b Block) IsAvailable() bool {
	return b.Status == blockstatus.Available
}

func (b Block) IsEntrypoint() bool {
	return b.Kind == blockkind.Entrypoint
}

func (b Block) IsIntegration() bool {
	return b.Kind == blockkind.Integration
}

func (b Block) IsRuntime() bool {
	return b.Kind == blockkind.Runtime
}

func (b Block) FindOption(name string) (BlockOption, bool) {
	for _, option := range b.Options {
		if option.Name == name {
			return option, true
		}
	}
	return BlockOption{}, false
}

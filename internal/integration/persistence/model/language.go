package model

import "github.com/brienze1/initializr/internal/domain/entity"

type Language struct {
	Id     string  `json:"id"`
	Name   string  `json:"name"`
	Blocks []Block `json:"blocks"`
}

func (l Language) ToEntity() entity.Language {
	blocks := make([]entity.Block, 0, len(l.Blocks))
	for _, block := range l.Blocks {
		blocks = append(blocks, block.ToEntity())
	}
	return entity.Language{Id: l.Id, Name: l.Name, Blocks: blocks}
}

package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type Language struct {
	Id     string  `json:"id"`
	Name   string  `json:"name"`
	Blocks []Block `json:"blocks"`
}

func NewLanguage(language entity.Language) Language {
	blocks := make([]Block, 0, len(language.Blocks))
	for _, block := range language.Blocks {
		blocks = append(blocks, NewBlock(block))
	}
	return Language{Id: language.Id, Name: language.Name, Blocks: blocks}
}

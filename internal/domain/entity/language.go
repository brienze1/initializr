package entity

import "strings"

type Language struct {
	Id     string
	Name   string
	Blocks []Block
}

func (l Language) FindBlock(id string) (Block, bool) {
	for _, block := range l.Blocks {
		if strings.EqualFold(block.Id, id) {
			return block, true
		}
	}
	return Block{}, false
}

func (l Language) BlockIndex(id string) int {
	for index, block := range l.Blocks {
		if strings.EqualFold(block.Id, id) {
			return index
		}
	}
	return len(l.Blocks)
}

func (l Language) RuntimeIds() []string {
	ids := []string{ServerRuntime}
	for _, block := range l.Blocks {
		if block.IsRuntime() && block.IsAvailable() {
			ids = append(ids, block.Id)
		}
	}
	return ids
}

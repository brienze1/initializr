package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type Block struct {
	Id          string        `json:"id"`
	Kind        string        `json:"kind"`
	Status      string        `json:"status"`
	Description string        `json:"description"`
	Options     []BlockOption `json:"options"`
	Requires    []string      `json:"requires,omitempty"`
	Instances   bool          `json:"instances"`
}

func NewBlock(block entity.Block) Block {
	options := make([]BlockOption, 0, len(block.Options))
	for _, option := range block.Options {
		options = append(options, NewBlockOption(option))
	}
	return Block{
		Id:          block.Id,
		Kind:        block.Kind.String(),
		Status:      block.Status.String(),
		Description: block.Description,
		Options:     options,
		Requires:    block.Requires,
		Instances:   block.Instances,
	}
}

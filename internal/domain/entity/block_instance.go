package entity

import (
	"regexp"
	"strings"
)

const DefaultInstanceName = "main"

var instanceNamePattern = regexp.MustCompile(`^[a-z][a-z0-9]{0,19}$`)

type BlockInstance struct {
	Options map[string]string
	Block   string
	Name    string
	Family  string
	Named   bool
}

func ParseBlockInstance(selection string) BlockInstance {
	block, name, named := strings.Cut(selection, ":")
	if !named {
		return BlockInstance{Block: block, Name: DefaultInstanceName}
	}
	return BlockInstance{Block: block, Name: name, Named: true}
}

func (b BlockInstance) HasValidName() bool {
	return instanceNamePattern.MatchString(b.Name)
}

package enums

import "strings"

type BlockKind string

func (b BlockKind) Equals(s string) bool {
	return strings.EqualFold(string(b), s)
}

func (b BlockKind) String() string {
	return string(b)
}

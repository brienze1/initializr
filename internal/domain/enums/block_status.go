package enums

import "strings"

type BlockStatus string

func (b BlockStatus) Equals(s string) bool {
	return strings.EqualFold(string(b), s)
}

func (b BlockStatus) String() string {
	return string(b)
}

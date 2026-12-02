package entity

import (
	"slices"
	"strings"
)

type TargetState struct {
	Path        string
	Entries     []string
	Exists      bool
	IsDirectory bool
}

func (t TargetState) IsFile() bool {
	return t.Exists && !t.IsDirectory
}

func (t TargetState) IsEmpty() bool {
	return !t.Exists || len(t.Entries) == 0
}

func (t TargetState) Contains(path string) bool {
	return slices.Contains(t.Entries, path)
}

func (t TargetState) IsRepository() bool {
	return slices.ContainsFunc(t.Entries, func(entry string) bool {
		return entry == ".git" || strings.HasPrefix(entry, ".git/")
	})
}

package entity

import "strings"

const githubHost = "github.com"

type ModulePath struct {
	Value string
}

func (m ModulePath) IsEmpty() bool {
	return m.Value == ""
}

func (m ModulePath) RepoSlug() (string, bool) {
	segments := strings.Split(m.Value, "/")
	if len(segments) < 3 || segments[0] != githubHost || segments[1] == "" || segments[2] == "" {
		return "", false
	}
	return segments[1] + "/" + segments[2], true
}

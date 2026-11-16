package entity

import (
	"regexp"
	"strings"
	"unicode"
)

var projectNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,48}[a-z0-9]$`)

const issuePrefixLength = 6

const fallbackIssuePrefix = "TASK"

type ProjectName struct {
	Value string
}

func (p ProjectName) IsEmpty() bool {
	return p.Value == ""
}

func (p ProjectName) IsValid() bool {
	return projectNamePattern.MatchString(p.Value)
}

func (p ProjectName) IssuePrefix() string {
	var letters strings.Builder
	for _, char := range p.Value {
		if unicode.IsLetter(char) {
			letters.WriteRune(unicode.ToUpper(char))
		}
	}
	prefix := letters.String()
	if len(prefix) < 2 {
		return fallbackIssuePrefix
	}
	if len(prefix) > issuePrefixLength {
		return prefix[:issuePrefixLength]
	}
	return prefix
}

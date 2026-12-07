package entity

import "strings"

const (
	ownerMaxLength = 39
	nameMaxLength  = 100
	gitHubWebURL   = "https://github.com/"
)

type RepositoryName struct {
	Value string
}

func (r RepositoryName) IsEmpty() bool {
	return r.Value == ""
}

func (r RepositoryName) Owner() string {
	owner, _, _ := strings.Cut(r.Value, "/")
	return owner
}

func (r RepositoryName) Name() string {
	_, name, _ := strings.Cut(r.Value, "/")
	return name
}

func (r RepositoryName) URL() string {
	return gitHubWebURL + r.Value
}

func (r RepositoryName) IsOwnedBy(account Account) bool {
	return strings.EqualFold(r.Owner(), account.Login)
}

func (r RepositoryName) Validate() []FieldError {
	if strings.Count(r.Value, "/") != 1 {
		return []FieldError{{Field: FieldGitHub, Message: "\"" + r.Value + "\" must be owner/name"}}
	}
	fieldErrors := []FieldError{}
	owner := r.Owner()
	if owner == "" || len(owner) > ownerMaxLength || strings.HasPrefix(owner, "-") || strings.HasSuffix(owner, "-") || strings.Contains(owner, "--") || !containsOnly(owner, "-") {
		fieldErrors = append(fieldErrors, FieldError{Field: FieldGitHub, Message: "owner \"" + r.Owner() + "\" must be 1-39 letters, digits or single dashes, not starting or ending with a dash"})
	}
	name := r.Name()
	if name == "" || len(name) > nameMaxLength || name == "." || name == ".." || !containsOnly(name, ".-_") {
		fieldErrors = append(fieldErrors, FieldError{Field: FieldGitHub, Message: "name \"" + r.Name() + "\" must be 1-100 letters, digits, '.', '-' or '_', and not '.' or '..'"})
	}
	return fieldErrors
}

func containsOnly(value, symbols string) bool {
	for _, character := range value {
		isLetter := (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z')
		isDigit := character >= '0' && character <= '9'
		if !isLetter && !isDigit && !strings.ContainsRune(symbols, character) {
			return false
		}
	}
	return true
}

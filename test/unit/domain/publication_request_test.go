package domain_test

import (
	"testing"

	"github.com/brienze1/initializr/internal/domain/entity"
)

func TestRepositoryNameValidate(t *testing.T) {
	cases := []struct {
		value string
		valid bool
	}{
		{value: "acme/orders", valid: true},
		{value: "Acme-Co/orders.api_v2", valid: true},
		{value: "a/b", valid: true},
		{value: "acme", valid: false},
		{value: "acme/", valid: false},
		{value: "/orders", valid: false},
		{value: "acme/orders/extra", valid: false},
		{value: "-acme/orders", valid: false},
		{value: "acme-/orders", valid: false},
		{value: "ac--me/orders", valid: false},
		{value: "acme/.", valid: false},
		{value: "acme/..", valid: false},
		{value: "acme/ord$rs", valid: false},
		{value: "abcdefghijabcdefghijabcdefghijabcdefghij/orders", valid: false},
	}
	for _, c := range cases {
		t.Run(c.value, func(t *testing.T) {
			fieldErrors := (entity.RepositoryName{Value: c.value}).Validate()
			if valid := len(fieldErrors) == 0; valid != c.valid {
				t.Fatalf("Validate(%q) = %v, want valid=%v", c.value, fieldErrors, c.valid)
			}
		})
	}
}

func TestRepositoryNameIsOwnedBy(t *testing.T) {
	name := entity.RepositoryName{Value: "acme/orders"}
	if !name.IsOwnedBy(entity.Account{Login: "ACME"}) {
		t.Fatal("owner must match the login case-insensitively")
	}
	if name.IsOwnedBy(entity.Account{Login: "alice"}) {
		t.Fatal("a different login must not own the repository")
	}
}

func TestPublicationRequestValidate(t *testing.T) {
	cases := []struct {
		name       string
		repository string
		visibility string
		fields     []string
	}{
		{name: "nothing requested", fields: nil},
		{name: "valid public", repository: "acme/orders", visibility: "PUBLIC", fields: nil},
		{name: "default visibility", repository: "acme/orders", fields: nil},
		{name: "unknown visibility", repository: "acme/orders", visibility: "internal", fields: []string{entity.FieldVisibility}},
		{name: "visibility without github", visibility: "public", fields: []string{entity.FieldVisibility}},
		{name: "both invalid", repository: "acme", visibility: "secret", fields: []string{entity.FieldGitHub, entity.FieldVisibility}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			request := entity.PublicationRequest{Repository: entity.RepositoryName{Value: c.repository}, Visibility: c.visibility}
			request.Normalize()
			fieldErrors := request.Validate()
			if len(fieldErrors) != len(c.fields) {
				t.Fatalf("Validate() = %v, want fields %v", fieldErrors, c.fields)
			}
			for index, field := range c.fields {
				if fieldErrors[index].Field != field {
					t.Fatalf("Validate()[%d].Field = %q, want %q", index, fieldErrors[index].Field, field)
				}
			}
		})
	}
}

func TestPublicationRequestNormalizeImpliesGit(t *testing.T) {
	request := entity.PublicationRequest{Repository: entity.RepositoryName{Value: " acme/orders "}}
	request.Normalize()
	if !request.ShouldCommit() || !request.ShouldPublish() || request.Repository.Value != "acme/orders" {
		t.Fatalf("Normalize() = %+v, want git implied and the repository trimmed", request)
	}
	if !request.IsPrivate() {
		t.Fatal("the default visibility must be private")
	}
}

func TestPublicationRequestConflictsWith(t *testing.T) {
	repository := entity.TargetState{Exists: true, IsDirectory: true, Entries: []string{".git/HEAD", "notes.txt"}}
	plain := entity.TargetState{Exists: true, IsDirectory: true, Entries: []string{"notes.txt"}}
	git := entity.PublicationRequest{Git: true}
	none := entity.PublicationRequest{}
	if !git.ConflictsWith(repository) {
		t.Fatal("--git into a git repository must conflict")
	}
	if git.ConflictsWith(plain) || none.ConflictsWith(repository) {
		t.Fatal("only --git into a git repository conflicts")
	}
}

func TestPublicationRequestResultFor(t *testing.T) {
	none := entity.PublicationRequest{}
	if result := none.ResultFor("abc", entity.RemoteRepository{}); result.HasGit() || result.HasGitHub() {
		t.Fatalf("no publication requested must give an empty result, got %+v", result)
	}

	local := entity.PublicationRequest{Git: true}
	if result := local.ResultFor("abc", entity.RemoteRepository{}); result.Branch != "main" || result.Commit != "abc" || result.HasGitHub() {
		t.Fatalf("--git result = %+v", result)
	}

	remote := entity.PublicationRequest{Repository: entity.RepositoryName{Value: "acme/orders"}, Visibility: "public"}
	remote.Normalize()
	planned := remote.ResultFor("", entity.RemoteRepository{})
	if planned.URL != "https://github.com/acme/orders" || planned.Pushed || planned.Visibility != "public" || planned.Commit != "" {
		t.Fatalf("planned result = %+v", planned)
	}
	pushed := remote.ResultFor("abc", entity.RemoteRepository{FullName: "acme/orders", URL: "https://example.test/acme/orders"})
	if pushed.URL != "https://example.test/acme/orders" || !pushed.Pushed || pushed.Repository != "acme/orders" {
		t.Fatalf("pushed result = %+v", pushed)
	}
}

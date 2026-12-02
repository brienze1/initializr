package domain_test

import (
	"testing"

	"github.com/brienze1/initializr/internal/domain/entity"
)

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
				t.Fatalf("Validate() for repository %q visibility %q = %v, want fields %v", c.repository, c.visibility, fieldErrors, c.fields)
			}
			for index, field := range c.fields {
				if fieldErrors[index].Field != field {
					t.Fatalf("Validate()[%d].Field for repository %q visibility %q = %q, want %q", index, c.repository, c.visibility, fieldErrors[index].Field, field)
				}
			}
		})
	}
}

func TestPublicationRequestNormalizeImpliesGit(t *testing.T) {
	request := entity.PublicationRequest{Repository: entity.RepositoryName{Value: " acme/orders "}}
	request.Normalize()
	if !request.ShouldCommit() || !request.ShouldPublish() || request.Repository.Value != "acme/orders" {
		t.Fatalf("Normalize() of repository %q = %+v, want git implied and the repository trimmed", " acme/orders ", request)
	}
	if !request.IsPrivate() {
		t.Fatalf("IsPrivate() with visibility %q = false, want true", request.Visibility)
	}
}

func TestPublicationRequestConflictsWith(t *testing.T) {
	repository := entity.TargetState{Exists: true, IsDirectory: true, Entries: []string{".git/HEAD", "notes.txt"}}
	plain := entity.TargetState{Exists: true, IsDirectory: true, Entries: []string{"notes.txt"}}
	cases := []struct {
		name      string
		request   entity.PublicationRequest
		target    entity.TargetState
		conflicts bool
	}{
		{name: "git into a git repository", request: entity.PublicationRequest{Git: true}, target: repository, conflicts: true},
		{name: "git into a plain directory", request: entity.PublicationRequest{Git: true}, target: plain, conflicts: false},
		{name: "no git into a git repository", request: entity.PublicationRequest{}, target: repository, conflicts: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if conflicts := c.request.ConflictsWith(c.target); conflicts != c.conflicts {
				t.Fatalf("%+v.ConflictsWith(%v) = %v, want %v", c.request, c.target.Entries, conflicts, c.conflicts)
			}
		})
	}
}

func TestPublicationRequestResultFor(t *testing.T) {
	none := entity.PublicationRequest{}
	if result := none.ResultFor("abc", entity.RemoteRepository{}); result.HasGit() || result.HasGitHub() {
		t.Fatalf("ResultFor(%q) without publication = %+v, want an empty result", "abc", result)
	}

	local := entity.PublicationRequest{Git: true}
	if result := local.ResultFor("abc", entity.RemoteRepository{}); result.Branch != "main" || result.Commit != "abc" || result.HasGitHub() {
		t.Fatalf("ResultFor(%q) with --git = %+v, want branch main, commit abc and no GitHub", "abc", result)
	}

	remote := entity.PublicationRequest{Repository: entity.RepositoryName{Value: "acme/orders"}, Visibility: "public"}
	remote.Normalize()
	planned := remote.ResultFor("", entity.RemoteRepository{})
	if planned.URL != "https://github.com/acme/orders" || planned.Pushed || planned.Visibility != "public" || planned.Commit != "" {
		t.Fatalf("ResultFor(%q) for acme/orders public = %+v, want URL https://github.com/acme/orders, visibility public, not pushed, no commit", "", planned)
	}
	pushed := remote.ResultFor("abc", entity.RemoteRepository{FullName: "acme/orders", URL: "https://example.test/acme/orders"})
	if pushed.URL != "https://example.test/acme/orders" || !pushed.Pushed || pushed.Repository != "acme/orders" {
		t.Fatalf("ResultFor(%q) with created remote = %+v, want URL https://example.test/acme/orders, repository acme/orders, pushed", "abc", pushed)
	}
}

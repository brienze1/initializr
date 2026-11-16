package domain_test

import (
	"testing"

	"github.com/brienze1/initializr/internal/domain/entity"
)

func TestProjectNameIsValid(t *testing.T) {
	cases := []struct {
		name  string
		value string
		valid bool
	}{
		{name: "lowercase with dash", value: "orders-api", valid: true},
		{name: "letters and digits", value: "a12", valid: true},
		{name: "uppercase", value: "Orders", valid: false},
		{name: "trailing dash", value: "orders-", valid: false},
		{name: "single letter", value: "o", valid: false},
		{name: "leading digit", value: "1orders", valid: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := (entity.ProjectName{Value: c.value}).IsValid(); got != c.valid {
				t.Fatalf("IsValid(%q) = %v, want %v", c.value, got, c.valid)
			}
		})
	}
}

func TestProjectNameIssuePrefix(t *testing.T) {
	cases := []struct {
		value  string
		prefix string
	}{
		{value: "orders-api", prefix: "ORDERS"},
		{value: "inv", prefix: "INV"},
		{value: "a12", prefix: "TASK"},
	}
	for _, c := range cases {
		t.Run(c.value, func(t *testing.T) {
			if got := (entity.ProjectName{Value: c.value}).IssuePrefix(); got != c.prefix {
				t.Fatalf("IssuePrefix(%q) = %q, want %q", c.value, got, c.prefix)
			}
		})
	}
}

func TestModulePathRepoSlug(t *testing.T) {
	cases := []struct {
		value string
		slug  string
		ok    bool
	}{
		{value: "github.com/acme/orders", slug: "acme/orders", ok: true},
		{value: "github.com/acme/orders/v2", slug: "acme/orders", ok: true},
		{value: "example.com/orders", slug: "", ok: false},
		{value: "github.com/acme", slug: "", ok: false},
	}
	for _, c := range cases {
		t.Run(c.value, func(t *testing.T) {
			slug, ok := (entity.ModulePath{Value: c.value}).RepoSlug()
			if slug != c.slug || ok != c.ok {
				t.Fatalf("RepoSlug(%q) = %q, %v, want %q, %v", c.value, slug, ok, c.slug, c.ok)
			}
		})
	}
}

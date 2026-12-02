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
	cases := []struct {
		login string
		owned bool
	}{
		{login: "acme", owned: true},
		{login: "ACME", owned: true},
		{login: "alice", owned: false},
	}
	name := entity.RepositoryName{Value: "acme/orders"}
	for _, c := range cases {
		t.Run(c.login, func(t *testing.T) {
			if owned := name.IsOwnedBy(entity.Account{Login: c.login}); owned != c.owned {
				t.Fatalf("RepositoryName{%q}.IsOwnedBy(%q) = %v, want %v", name.Value, c.login, owned, c.owned)
			}
		})
	}
}

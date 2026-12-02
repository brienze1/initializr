package domain_test

import (
	"testing"

	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/internal/domain/enums/blockkind"
	"github.com/brienze1/initializr/internal/domain/enums/blockstatus"
)

func databaseLanguage() entity.Language {
	schema := entity.BlockOption{Name: "db-schema", Default: "external", Values: []string{"external", "owned"}, PerInstance: true}
	return entity.Language{Id: "go", Blocks: []entity.Block{
		{Id: "api", Kind: blockkind.Entrypoint, Status: blockstatus.Available},
		{Id: "postgres", Kind: blockkind.Integration, Status: blockstatus.Available, Instances: true, Options: []entity.BlockOption{schema}},
		{Id: "mysql", Kind: blockkind.Integration, Status: blockstatus.Available, Instances: true, Options: []entity.BlockOption{schema}},
		{Id: "redis", Kind: blockkind.Integration, Status: blockstatus.Available},
	}}
}

func databaseRequest(options map[string]string, integrations ...string) entity.GenerationRequest {
	return entity.GenerationRequest{Language: "go", Name: entity.ProjectName{Value: "orders"}, Module: entity.ModulePath{Value: "x.com/o"}, Entrypoint: "api", Integrations: integrations, Options: options}
}

func TestParseBlockInstance(t *testing.T) {
	if got := entity.ParseBlockInstance("mysql"); got.Block != "mysql" || got.Name != "main" || got.Named {
		t.Fatalf("unnamed = %+v", got)
	}
	if got := entity.ParseBlockInstance("mysql:orders"); got.Block != "mysql" || got.Name != "orders" || !got.Named {
		t.Fatalf("named = %+v", got)
	}
}

func TestGenerationRequestValidatesInstances(t *testing.T) {
	catalog := entity.Catalog{Languages: []entity.Language{databaseLanguage()}}
	cases := []struct {
		name    string
		request entity.GenerationRequest
		field   string
	}{
		{name: "named instances", request: databaseRequest(nil, "mysql:catalog", "mysql:orders")},
		{name: "two unnamed databases", request: databaseRequest(nil, "mysql", "postgres"), field: "with"},
		{name: "duplicate name", request: databaseRequest(nil, "mysql:orders", "postgres:orders"), field: "with"},
		{name: "invalid name", request: databaseRequest(nil, "postgres:1orders"), field: "with"},
		{name: "name on a plain block", request: databaseRequest(nil, "redis:cache"), field: "with"},
		{name: "per-instance value", request: databaseRequest(map[string]string{"db-schema": "orders=owned"}, "postgres:orders", "mysql:catalog")},
		{name: "unknown per-instance value", request: databaseRequest(map[string]string{"db-schema": "shared"}, "postgres"), field: "db-schema"},
		{name: "value for an unselected instance", request: databaseRequest(map[string]string{"db-schema": "billing=owned"}, "postgres:orders"), field: "db-schema"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fieldErrors := c.request.Validate(catalog, true)
			if c.field == "" && len(fieldErrors) > 0 || c.field != "" && (len(fieldErrors) == 0 || fieldErrors[0].Field != c.field) {
				t.Fatalf("field errors = %+v, want field %q", fieldErrors, c.field)
			}
		})
	}
}

func TestGenerationRequestResolvesInstanceOptions(t *testing.T) {
	shared := databaseRequest(nil, "postgres")
	shared.ResolveOptions(databaseLanguage())
	if shared.Options["db-schema"] != "external" || shared.InstanceOption("db-schema", "main") != "external" {
		t.Fatalf("shared options = %v", shared.Options)
	}
	mixed := databaseRequest(map[string]string{"db-schema": "orders=owned"}, "mysql:catalog", "postgres:orders")
	mixed.ResolveOptions(databaseLanguage())
	if mixed.InstanceOption("db-schema", "orders") != "owned" || mixed.InstanceOption("db-schema", "catalog") != "external" {
		t.Fatalf("mixed options = %v", mixed.Options)
	}
	if mixed.Options["db-schema"] != "catalog=external,orders=owned" {
		t.Fatalf("canonical db-schema = %q", mixed.Options["db-schema"])
	}
}

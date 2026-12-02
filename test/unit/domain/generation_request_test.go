package domain_test

import (
	"slices"
	"testing"

	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/internal/domain/enums/blockkind"
	"github.com/brienze1/initializr/internal/domain/enums/blockstatus"
)

func catalog() entity.Catalog {
	return entity.Catalog{Languages: []entity.Language{{
		Id: "go",
		Blocks: []entity.Block{
			{Id: "api", Kind: blockkind.Entrypoint, Status: blockstatus.Available, Options: []entity.BlockOption{{Name: "server", Default: "fiber", Values: []string{"fiber", "gin"}}}},
			{Id: "grpc", Kind: blockkind.Entrypoint, Status: blockstatus.Planned},
			{Id: "redis", Kind: blockkind.Integration, Status: blockstatus.Available},
		},
	}}}
}

func TestGenerationRequestNormalize(t *testing.T) {
	request := entity.GenerationRequest{
		Name:         entity.ProjectName{Value: "orders"},
		Language:     "GO",
		Integrations: []string{"Redis", "redis", " REDIS ", ""},
	}
	request.Normalize()
	if request.Language != "go" || request.Entrypoint != "api" || request.TargetDir != "orders" {
		t.Fatalf("unexpected defaults: %+v", request)
	}
	if !slices.Equal(request.Integrations, []string{"redis"}) {
		t.Fatalf("integrations = %v, want [redis]", request.Integrations)
	}
}

func TestGenerationRequestValidate(t *testing.T) {
	cases := []struct {
		name    string
		request entity.GenerationRequest
		fields  []string
	}{
		{name: "valid", request: entity.GenerationRequest{Language: "go", Name: entity.ProjectName{Value: "orders"}, Module: entity.ModulePath{Value: "github.com/acme/orders"}, Entrypoint: "api", Integrations: []string{"redis"}}, fields: []string{}},
		{name: "missing name and module", request: entity.GenerationRequest{Language: "go", Entrypoint: "api"}, fields: []string{"name", "module"}},
		{name: "planned entrypoint", request: entity.GenerationRequest{Language: "go", Name: entity.ProjectName{Value: "orders"}, Module: entity.ModulePath{Value: "x.com/o"}, Entrypoint: "grpc"}, fields: []string{"entrypoint"}},
		{name: "entrypoint as integration", request: entity.GenerationRequest{Language: "go", Name: entity.ProjectName{Value: "orders"}, Module: entity.ModulePath{Value: "x.com/o"}, Entrypoint: "api", Integrations: []string{"api"}}, fields: []string{"with"}},
		{name: "known option value", request: entity.GenerationRequest{Language: "go", Name: entity.ProjectName{Value: "orders"}, Module: entity.ModulePath{Value: "x.com/o"}, Entrypoint: "api", Options: map[string]string{"server": "gin"}}, fields: []string{}},
		{name: "unknown option value", request: entity.GenerationRequest{Language: "go", Name: entity.ProjectName{Value: "orders"}, Module: entity.ModulePath{Value: "x.com/o"}, Entrypoint: "api", Options: map[string]string{"server": "echo"}}, fields: []string{"server"}},
		{name: "option no selected block offers", request: entity.GenerationRequest{Language: "go", Name: entity.ProjectName{Value: "orders"}, Module: entity.ModulePath{Value: "x.com/o"}, Entrypoint: "api", Options: map[string]string{"auth": "none"}}, fields: []string{"auth"}},
		{name: "unknown language", request: entity.GenerationRequest{Language: "java", Name: entity.ProjectName{Value: "orders"}, Module: entity.ModulePath{Value: "x.com/o"}}, fields: []string{"language"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fields := []string{}
			for _, fieldError := range c.request.Validate(catalog(), true) {
				fields = append(fields, fieldError.Field)
			}
			if !slices.Equal(fields, c.fields) {
				t.Fatalf("fields = %v, want %v", fields, c.fields)
			}
		})
	}
}

func TestGenerationRequestRejectsInvalidModule(t *testing.T) {
	request := entity.GenerationRequest{Language: "go", Name: entity.ProjectName{Value: "orders"}, Module: entity.ModulePath{Value: "github.com//orders"}, Entrypoint: "api"}
	fieldErrors := request.Validate(catalog(), false)
	if len(fieldErrors) != 1 || fieldErrors[0].Field != "module" {
		t.Fatalf("field errors = %+v", fieldErrors)
	}
}

func TestGenerationRequestConflictsWith(t *testing.T) {
	busy := entity.TargetState{Exists: true, IsDirectory: true, Entries: []string{"notes.txt"}}
	if !(&entity.GenerationRequest{}).ConflictsWith(busy) {
		t.Fatal("non-empty target without force must conflict")
	}
	if (&entity.GenerationRequest{Force: true}).ConflictsWith(busy) {
		t.Fatal("force must allow a non-empty target")
	}
	if (&entity.GenerationRequest{}).ConflictsWith(entity.TargetState{}) {
		t.Fatal("a missing target never conflicts")
	}
}

func TestGenerationRequestOptionMessages(t *testing.T) {
	request := entity.GenerationRequest{Language: "go", Name: entity.ProjectName{Value: "orders"}, Module: entity.ModulePath{Value: "x.com/o"}, Entrypoint: "api", Options: map[string]string{"server": "echo"}}
	fieldErrors := request.Validate(catalog(), true)
	if len(fieldErrors) != 1 || fieldErrors[0].Message != `unknown server "echo": use one of fiber, gin` {
		t.Fatalf("field errors = %+v", fieldErrors)
	}
}

func TestGenerationRequestNormalizesOptions(t *testing.T) {
	request := entity.GenerationRequest{Name: entity.ProjectName{Value: "orders"}, Options: map[string]string{" Server ": " GIN "}}
	request.Normalize()
	if request.Option("server") != "gin" {
		t.Fatalf("options = %v, want server=gin", request.Options)
	}
}

func TestGenerationRequestResolveOptions(t *testing.T) {
	language := catalog().Languages[0]
	defaulted := entity.GenerationRequest{Entrypoint: "api"}
	defaulted.ResolveOptions(language)
	if defaulted.Option("server") != "fiber" {
		t.Fatalf("default server = %q, want fiber", defaulted.Option("server"))
	}
	chosen := entity.GenerationRequest{Entrypoint: "api", Options: map[string]string{"server": "gin"}}
	chosen.ResolveOptions(language)
	if chosen.Option("server") != "gin" || len(chosen.Options) != 1 {
		t.Fatalf("options = %v, want only server=gin", chosen.Options)
	}
}

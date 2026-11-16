package entity

import (
	"slices"
	"strings"
)

const defaultEntrypoint = "api"

const (
	FieldLanguage   = "language"
	FieldName       = "name"
	FieldModule     = "module"
	FieldDir        = "dir"
	FieldEntrypoint = "entrypoint"
	FieldWith       = "with"
)

type GenerationRequest struct {
	Name         ProjectName
	Module       ModulePath
	Language     string
	TargetDir    string
	Entrypoint   string
	Integrations []string
	DryRun       bool
	Force        bool
}

func (g *GenerationRequest) Normalize() {
	g.Language = strings.ToLower(strings.TrimSpace(g.Language))
	g.Entrypoint = strings.ToLower(strings.TrimSpace(g.Entrypoint))
	if g.Entrypoint == "" {
		g.Entrypoint = defaultEntrypoint
	}
	if strings.TrimSpace(g.TargetDir) == "" {
		g.TargetDir = g.Name.Value
	}
	integrations := []string{}
	for _, integration := range g.Integrations {
		id := strings.ToLower(strings.TrimSpace(integration))
		if id != "" && !slices.Contains(integrations, id) {
			integrations = append(integrations, id)
		}
	}
	slices.Sort(integrations)
	g.Integrations = integrations
}

func (g *GenerationRequest) Validate(catalog Catalog, moduleIsValid bool) []FieldError {
	fieldErrors := []FieldError{}
	language, languageFound := catalog.FindLanguage(g.Language)
	if !languageFound {
		fieldErrors = append(fieldErrors, FieldError{Field: FieldLanguage, Message: "unknown language \"" + g.Language + "\""})
	}
	fieldErrors = append(fieldErrors, g.validateName()...)
	fieldErrors = append(fieldErrors, g.validateModule(moduleIsValid)...)
	if !languageFound {
		return fieldErrors
	}
	fieldErrors = append(fieldErrors, g.validateBlock(language, FieldEntrypoint, g.Entrypoint, true)...)
	for _, integration := range g.Integrations {
		fieldErrors = append(fieldErrors, g.validateBlock(language, FieldWith, integration, false)...)
	}
	return fieldErrors
}

func (g *GenerationRequest) ConflictsWith(target TargetState) bool {
	return !target.IsEmpty() && !g.Force
}

func (g *GenerationRequest) ShouldWrite() bool {
	return !g.DryRun
}

func (g *GenerationRequest) HasIntegration(id string) bool {
	return slices.Contains(g.Integrations, id)
}

func (g *GenerationRequest) validateName() []FieldError {
	if g.Name.IsEmpty() {
		return []FieldError{{Field: FieldName, Message: "required"}}
	}
	if !g.Name.IsValid() {
		return []FieldError{{Field: FieldName, Message: "must be 3-50 lowercase letters, digits or dashes, starting with a letter and not ending with a dash"}}
	}
	return nil
}

func (g *GenerationRequest) validateModule(moduleIsValid bool) []FieldError {
	if g.Module.IsEmpty() {
		return []FieldError{{Field: FieldModule, Message: "required"}}
	}
	if !moduleIsValid {
		return []FieldError{{Field: FieldModule, Message: "\"" + g.Module.Value + "\" is not a valid Go module path"}}
	}
	return nil
}

func (g *GenerationRequest) validateBlock(language Language, field, id string, entrypoint bool) []FieldError {
	block, found := language.FindBlock(id)
	switch {
	case !found:
		return []FieldError{{Field: field, Message: "unknown block \"" + id + "\""}}
	case entrypoint && !block.IsEntrypoint():
		return []FieldError{{Field: field, Message: "block \"" + id + "\" is not an entrypoint"}}
	case !entrypoint && !block.IsIntegration():
		return []FieldError{{Field: field, Message: "block \"" + id + "\" is not an integration"}}
	case !block.IsAvailable():
		return []FieldError{{Field: field, Message: "block \"" + id + "\" is planned and not available yet"}}
	}
	return nil
}

package renderer

import (
	"maps"
	"slices"
	"strings"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type renderContext struct {
	Options      map[string]string
	Name         string
	Module       string
	Prefix       string
	PrefixLower  string
	RepoSlug     string
	RepoFlag     string
	Entrypoint   string
	Integrations []string
}

func newRenderContext(request entity.GenerationRequest) renderContext {
	slug, hasSlug := request.Module.RepoSlug()
	repoFlag := ""
	if hasSlug {
		repoFlag = "--repo " + slug + " "
	}
	return renderContext{
		Name:         request.Name.Value,
		Module:       request.Module.Value,
		Prefix:       request.Name.IssuePrefix(),
		PrefixLower:  strings.ToLower(request.Name.IssuePrefix()),
		RepoSlug:     slug,
		RepoFlag:     repoFlag,
		Entrypoint:   request.Entrypoint,
		Integrations: slices.Clone(request.Integrations),
		Options:      maps.Clone(request.Options),
	}
}

func (r renderContext) has(ids ...string) bool {
	for _, id := range ids {
		if id == r.Entrypoint || slices.Contains(r.Integrations, id) {
			return true
		}
	}
	return false
}

func (r renderContext) option(name string) string {
	return r.Options[name]
}

func (r renderContext) optionNames() []string {
	names := make([]string, 0, len(r.Options))
	for name := range r.Options {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func (r renderContext) lockKey() string {
	return strings.Join(append([]string{r.lockAtoms()[0]}, r.Integrations...), "+")
}

func (r renderContext) lockAtoms() []string {
	base := r.Entrypoint
	for _, name := range r.optionNames() {
		base += "." + name + "-" + r.Options[name]
	}
	atoms := []string{base}
	for _, integration := range r.Integrations {
		atoms = append(atoms, base+"+"+integration)
	}
	return atoms
}

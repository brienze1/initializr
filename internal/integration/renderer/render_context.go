package renderer

import (
	"slices"
	"strings"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type renderContext struct {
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

func (r renderContext) lockKey() string {
	return strings.Join(append([]string{r.Entrypoint}, r.Integrations...), "+")
}

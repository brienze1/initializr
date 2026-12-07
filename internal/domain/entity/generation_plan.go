package entity

import (
	"maps"
	"slices"
)

type GenerationPlan struct {
	Files   []GeneratedFile
	Request GenerationRequest
}

func (g GenerationPlan) Paths() []string {
	paths := make([]string, 0, len(g.Files))
	for _, file := range g.Files {
		paths = append(paths, file.Path)
	}
	slices.Sort(paths)
	return paths
}

func (g GenerationPlan) Overwrites(target TargetState) []string {
	overwritten := []string{}
	for _, path := range g.Paths() {
		if target.Contains(path) {
			overwritten = append(overwritten, path)
		}
	}
	return overwritten
}

func (g GenerationPlan) Creates(target TargetState) []string {
	created := []string{}
	for _, path := range g.Paths() {
		if !target.Contains(path) {
			created = append(created, path)
		}
	}
	return created
}

func (g GenerationPlan) ResultFor(target TargetState) GenerationResult {
	return GenerationResult{
		TargetDir:    target.Path,
		Language:     g.Request.Language,
		Entrypoint:   g.Request.Entrypoint,
		Runtime:      g.Request.RuntimeId(),
		Integrations: slices.Clone(g.Request.Integrations),
		Options:      maps.Clone(g.Request.Options),
		Created:      g.Creates(target),
		Overwritten:  g.Overwrites(target),
		DryRun:       g.Request.DryRun,
	}
}

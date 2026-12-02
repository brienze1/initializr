package entity

import (
	"maps"
	"slices"
)

const ManifestPath = ".initializr.json"

type Manifest struct {
	Options      map[string]string
	Checksums    map[string]string
	Name         ProjectName
	Module       ModulePath
	Version      string
	Language     string
	Entrypoint   string
	Integrations []string
}

func NewManifest(version string, request GenerationRequest, files []GeneratedFile) Manifest {
	checksums := map[string]string{}
	for _, file := range files {
		if !file.IsManaged() {
			continue
		}
		if checksum, found := file.Checksum(); found {
			checksums[file.Path] = checksum
		}
	}
	return Manifest{
		Version:      version,
		Name:         request.Name,
		Module:       request.Module,
		Language:     request.Language,
		Entrypoint:   request.Entrypoint,
		Integrations: slices.Clone(request.Integrations),
		Options:      maps.Clone(request.Options),
		Checksums:    checksums,
	}
}

func (m Manifest) GenerationRequest() GenerationRequest {
	return GenerationRequest{
		Name:         m.Name,
		Module:       m.Module,
		Language:     m.Language,
		Entrypoint:   m.Entrypoint,
		Integrations: slices.Clone(m.Integrations),
		Options:      maps.Clone(m.Options),
	}
}

func (m Manifest) RecordedChecksum(path string) (string, bool) {
	if !isManagedPath(path) {
		return "", false
	}
	checksum, found := m.Checksums[path]
	return checksum, found
}

func (m Manifest) ManagedPaths() []string {
	paths := []string{}
	for path := range m.Checksums {
		if isManagedPath(path) {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)
	return paths
}

func (m Manifest) SnapshotPaths(rendered []GeneratedFile) []string {
	paths := append(m.ManagedPaths(), ManifestPath)
	for _, file := range rendered {
		if file.IsManaged() {
			paths = append(paths, file.Path)
		}
	}
	slices.Sort(paths)
	return slices.Compact(paths)
}

func (m Manifest) WithChecksum(path, checksum string, found bool) Manifest {
	checksums := maps.Clone(m.Checksums)
	delete(checksums, path)
	if found {
		checksums[path] = checksum
	}
	m.Checksums = checksums
	return m
}

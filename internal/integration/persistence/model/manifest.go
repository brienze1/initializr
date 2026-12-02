package model

import (
	"maps"
	"slices"

	"github.com/brienze1/initializr/internal/domain/entity"
)

const ManifestSchemaVersion = "1"

type Manifest struct {
	Options           map[string]string `json:"options"`
	Managed           map[string]string `json:"managed"`
	SchemaVersion     string            `json:"schemaVersion"`
	InitializrVersion string            `json:"initializrVersion"`
	Name              string            `json:"name"`
	Module            string            `json:"module"`
	Language          string            `json:"language"`
	Entrypoint        string            `json:"entrypoint"`
	Integrations      []string          `json:"integrations"`
}

func NewManifest(manifest entity.Manifest) Manifest {
	return Manifest{
		SchemaVersion:     ManifestSchemaVersion,
		InitializrVersion: manifest.Version,
		Name:              manifest.Name.Value,
		Module:            manifest.Module.Value,
		Language:          manifest.Language,
		Entrypoint:        manifest.Entrypoint,
		Integrations:      nonNilSlice(manifest.Integrations),
		Options:           nonNilMap(manifest.Options),
		Managed:           nonNilMap(manifest.Checksums),
	}
}

func (m Manifest) IsSupported() bool {
	return m.SchemaVersion == ManifestSchemaVersion
}

func (m Manifest) ToEntity() entity.Manifest {
	return entity.Manifest{
		Version:      m.InitializrVersion,
		Name:         entity.ProjectName{Value: m.Name},
		Module:       entity.ModulePath{Value: m.Module},
		Language:     m.Language,
		Entrypoint:   m.Entrypoint,
		Integrations: slices.Clone(m.Integrations),
		Options:      nonNilMap(m.Options),
		Checksums:    nonNilMap(m.Managed),
	}
}

func nonNilSlice(values []string) []string {
	if values == nil {
		return []string{}
	}
	return slices.Clone(values)
}

func nonNilMap(values map[string]string) map[string]string {
	if values == nil {
		return map[string]string{}
	}
	return maps.Clone(values)
}

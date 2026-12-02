package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type UpgradeResponse struct {
	Options      map[string]string `json:"options"`
	TargetDir    string            `json:"targetDir"`
	FromVersion  string            `json:"fromVersion"`
	ToVersion    string            `json:"toVersion"`
	Language     string            `json:"language"`
	Entrypoint   string            `json:"entrypoint"`
	Integrations []string          `json:"integrations"`
	Created      []string          `json:"created"`
	Updated      []string          `json:"updated"`
	Removed      []string          `json:"removed"`
	Skipped      []SkippedFile     `json:"skipped"`
	DryRun       bool              `json:"dryRun"`
	UpToDate     bool              `json:"-"`
}

func NewUpgradeResponse(result entity.UpgradeResult) UpgradeResponse {
	return UpgradeResponse{
		TargetDir:    result.TargetDir,
		FromVersion:  result.FromVersion,
		ToVersion:    result.ToVersion,
		Language:     result.Language,
		Entrypoint:   result.Entrypoint,
		Integrations: nonNil(result.Integrations),
		Options:      nonNilOptions(result.Options),
		Created:      nonNil(result.Created),
		Updated:      nonNil(result.Updated),
		Removed:      nonNil(result.Removed),
		Skipped:      NewSkippedFiles(result.Skipped),
		DryRun:       result.DryRun,
		UpToDate:     result.IsUpToDate(),
	}
}

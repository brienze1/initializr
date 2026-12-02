package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type UpgradeRequest struct {
	Dir    string `json:"dir"`
	DryRun bool   `json:"dryRun"`
	Force  bool   `json:"force"`
}

func NewUpgradeRequest(dir string, dryRun, force bool) UpgradeRequest {
	return UpgradeRequest{Dir: dir, DryRun: dryRun, Force: force}
}

func (u UpgradeRequest) ToEntity() entity.UpgradeRequest {
	return entity.UpgradeRequest{TargetDir: u.Dir, DryRun: u.DryRun, Force: u.Force}
}

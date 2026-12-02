package entity

import "strings"

const currentDirectory = "."

type UpgradeRequest struct {
	TargetDir string
	DryRun    bool
	Force     bool
}

func (u *UpgradeRequest) Normalize() {
	if strings.TrimSpace(u.TargetDir) == "" {
		u.TargetDir = currentDirectory
	}
}

func (u *UpgradeRequest) ShouldWrite() bool {
	return !u.DryRun
}

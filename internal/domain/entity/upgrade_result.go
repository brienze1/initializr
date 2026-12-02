package entity

type UpgradeResult struct {
	Options      map[string]string
	TargetDir    string
	FromVersion  string
	ToVersion    string
	Language     string
	Entrypoint   string
	Integrations []string
	Created      []string
	Updated      []string
	Removed      []string
	Skipped      []SkippedFile
	DryRun       bool
}

func (u UpgradeResult) ChangeCount() int {
	return len(u.Created) + len(u.Updated) + len(u.Removed)
}

func (u UpgradeResult) IsUpToDate() bool {
	return u.ChangeCount() == 0 && len(u.Skipped) == 0
}

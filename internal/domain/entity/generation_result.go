package entity

type GenerationResult struct {
	TargetDir    string
	Language     string
	Entrypoint   string
	Integrations []string
	Created      []string
	Overwritten  []string
	DryRun       bool
}

func (g GenerationResult) FileCount() int {
	return len(g.Created) + len(g.Overwritten)
}

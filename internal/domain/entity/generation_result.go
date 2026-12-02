package entity

type GenerationResult struct {
	TargetDir    string
	Language     string
	Entrypoint   string
	Integrations []string
	Options      map[string]string
	Created      []string
	Overwritten  []string
	DryRun       bool
	Publication  PublicationResult
}

func (g GenerationResult) FileCount() int {
	return len(g.Created) + len(g.Overwritten)
}

func (g GenerationResult) WithPublication(publication PublicationResult) GenerationResult {
	g.Publication = publication
	return g
}

package entity

type GenerationResult struct {
	Options      map[string]string
	TargetDir    string
	Language     string
	Entrypoint   string
	Runtime      string
	Publication  PublicationResult
	Integrations []string
	Created      []string
	Overwritten  []string
	DryRun       bool
}

func (g GenerationResult) FileCount() int {
	return len(g.Created) + len(g.Overwritten)
}

func (g GenerationResult) WithPublication(publication PublicationResult) GenerationResult {
	g.Publication = publication
	return g
}

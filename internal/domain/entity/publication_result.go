package entity

type PublicationResult struct {
	Branch     string
	Commit     string
	Repository string
	Visibility string
	URL        string
	Pushed     bool
}

func (p PublicationResult) HasGit() bool {
	return p.Branch != ""
}

func (p PublicationResult) HasGitHub() bool {
	return p.Repository != ""
}

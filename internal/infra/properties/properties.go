package properties

import (
	"os"
	"strings"
)

const defaultGitHubApiURL = "https://api.github.com"

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

type properties struct {
	Build  *build
	GitHub *gitHub
}

type build struct {
	Version string
	Commit  string
	Date    string
}

type gitHub struct {
	ApiURL string
	Token  string
}

func Properties() *properties {
	return &properties{
		Build: &build{
			Version: version,
			Commit:  commit,
			Date:    date,
		},
		GitHub: &gitHub{
			ApiURL: strings.TrimSuffix(firstSet(os.Getenv("INITIALIZR_GITHUB_API_URL"), defaultGitHubApiURL), "/"),
			Token:  firstSet(os.Getenv("GH_TOKEN"), os.Getenv("GITHUB_TOKEN")),
		},
	}
}

func firstSet(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

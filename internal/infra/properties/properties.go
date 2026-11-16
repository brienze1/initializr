package properties

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

type properties struct {
	Build *build
}

type build struct {
	Version string
	Commit  string
	Date    string
}

func Properties() *properties {
	return &properties{
		Build: &build{
			Version: version,
			Commit:  commit,
			Date:    date,
		},
	}
}

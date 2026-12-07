package renderer

import (
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"

	"github.com/brienze1/initializr/pkg/errs"
)

type lockfile struct {
	goMod []byte
	goSum []byte
}

type lockedRequire struct {
	version  string
	indirect bool
}

func collectRequires(goMod []byte, requires map[string]lockedRequire) error {
	parsed, err := modfile.Parse("go.mod", goMod, nil)
	if err != nil {
		return errs.InternalServerError(err, "INIT-13500", "failed to parse a lockfile")
	}
	for _, require := range parsed.Require {
		current, seen := requires[require.Mod.Path]
		requires[require.Mod.Path] = lockedRequire{
			version:  require.Mod.Version,
			indirect: require.Indirect && (!seen || current.indirect),
		}
	}
	return nil
}

func collectSums(goSum []byte, sums map[module.Version]string) {
	for line := range strings.Lines(string(goSum)) {
		fields := strings.Fields(line)
		if len(fields) == 3 {
			sums[module.Version{Path: fields[0], Version: fields[1]}] = fields[2]
		}
	}
}

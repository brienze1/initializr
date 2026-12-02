package renderer

import (
	"bytes"
	"slices"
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

func mergeLockfiles(header []byte, atoms []lockfile, correction lockCorrection) ([]byte, []byte, error) {
	merged, err := modfile.Parse("go.mod", header, nil)
	if err != nil {
		return nil, nil, errs.InternalServerError(err, "INIT-11500", "failed to parse the go.mod template")
	}
	for _, require := range slices.Clone(merged.Require) {
		if err := merged.DropRequire(require.Mod.Path); err != nil {
			return nil, nil, errs.InternalServerError(err, "INIT-14500", "failed to reset the go.mod template")
		}
	}
	merged.Cleanup()
	requires := map[string]lockedRequire{}
	sums := map[module.Version]string{}
	for _, atom := range atoms {
		if err := collectRequires(atom.goMod, requires); err != nil {
			return nil, nil, err
		}
		collectSums(atom.goSum, sums)
	}
	correction.apply(requires, sums)
	merged.SetRequireSeparateIndirect(sortedRequires(requires))
	merged.Cleanup()
	goMod, err := merged.Format()
	if err != nil {
		return nil, nil, errs.InternalServerError(err, "INIT-12500", "failed to format go.mod")
	}
	return goMod, formatSums(sums), nil
}

func (l lockCorrection) apply(requires map[string]lockedRequire, sums map[module.Version]string) {
	for _, path := range l.DropRequire {
		delete(requires, path)
	}
	for _, require := range l.SetRequire {
		requires[require.Path] = lockedRequire{version: require.Version, indirect: require.Indirect}
	}
	dropped := map[module.Version]string{}
	collectSums([]byte(strings.Join(l.DropSum, "\n")), dropped)
	for version := range dropped {
		delete(sums, version)
	}
	collectSums([]byte(strings.Join(l.AddSum, "\n")), sums)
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

func sortedRequires(requires map[string]lockedRequire) []*modfile.Require {
	paths := make([]string, 0, len(requires))
	for path := range requires {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	sorted := make([]*modfile.Require, 0, len(paths))
	for _, path := range paths {
		sorted = append(sorted, &modfile.Require{Mod: module.Version{Path: path, Version: requires[path].version}, Indirect: requires[path].indirect})
	}
	return sorted
}

func collectSums(goSum []byte, sums map[module.Version]string) {
	for line := range strings.Lines(string(goSum)) {
		fields := strings.Fields(line)
		if len(fields) == 3 {
			sums[module.Version{Path: fields[0], Version: fields[1]}] = fields[2]
		}
	}
}

func formatSums(sums map[module.Version]string) []byte {
	versions := make([]module.Version, 0, len(sums))
	for version := range sums {
		versions = append(versions, version)
	}
	module.Sort(versions)
	var buffer bytes.Buffer
	for _, version := range versions {
		buffer.WriteString(version.Path + " " + version.Version + " " + sums[version] + "\n")
	}
	return buffer.Bytes()
}

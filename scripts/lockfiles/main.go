package main

import (
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

type catalog struct {
	Blocks []block `json:"blocks"`
}

type block struct {
	Id        string   `json:"id"`
	Kind      string   `json:"kind"`
	Status    string   `json:"status"`
	Options   []option `json:"options"`
	Requires  []string `json:"requires"`
	Instances bool     `json:"instances"`
	Pairs     bool     `json:"pairs"`
}

type option struct {
	Name              string   `json:"name"`
	Values            []string `json:"values"`
	DependencyNeutral bool     `json:"dependencyNeutral"`
}

type atom struct {
	key          string
	args         []string
	integrations []integrationAtom
}

type integrationAtom struct {
	suffix     string
	block      string
	options    [][2]string
	instances  bool
	entrypoint bool
	runtime    bool
	pairs      bool
}

type correction struct {
	DropRequire []string           `json:"dropRequire,omitempty"`
	SetRequire  []correctedRequire `json:"setRequire,omitempty"`
	DropSum     []string           `json:"dropSum,omitempty"`
	AddSum      []string           `json:"addSum,omitempty"`
}

type correctedRequire struct {
	Path     string `json:"path"`
	Version  string `json:"version"`
	Indirect bool   `json:"indirect"`
}

const maxRounds = 5

func main() {
	repo, err := os.Getwd()
	check(err)
	modules := filepath.Join(repo, "templates", "go", "modules")
	work, err := os.MkdirTemp("", "initializr-lockfiles-")
	check(err)
	if _, err := os.Stat(modules); err == nil {
		check(os.Rename(modules, filepath.Join(work, "previous-modules")))
	}
	binary := filepath.Join(work, "initializr")
	run(repo, "go", "build", "-o", binary, "./cmd/initializr")

	atoms := catalogAtoms(filepath.Join(repo, "templates", "go", "catalog.json"))
	for _, atom := range atoms {
		args := append([]string{"new", "go", "--name", "lockfile", "--module", "example.com/lockfile", "--dir", filepath.Join(work, atom.key), "-o", "json"}, atom.args...)
		run(repo, binary, args...)
		run(filepath.Join(work, atom.key), "go", "mod", "tidy")
	}

	universe := map[string]string{}
	for round := 1; ; round++ {
		if round > maxRounds {
			log.Fatalf("lockfile versions did not settle after %d rounds", maxRounds)
		}
		changed := false
		for _, atom := range atoms {
			changed = raise(universe, requires(filepath.Join(work, atom.key, "go.mod"))) || changed
		}
		if !changed && round > 1 {
			break
		}
		for _, atom := range atoms {
			seed(filepath.Join(work, atom.key, "go.mod"), universe)
			run(filepath.Join(work, atom.key), "go", "mod", "tidy")
		}
	}

	for _, atom := range atoms {
		target := filepath.Join(modules, atom.key)
		check(os.MkdirAll(target, 0o755))
		copyFile(filepath.Join(work, atom.key, "go.mod"), filepath.Join(target, "go.mod.lock"))
		copyFile(filepath.Join(work, atom.key, "go.sum"), filepath.Join(target, "go.sum"))
		fmt.Println("locked", atom.key)
	}
	run(repo, "go", "build", "-o", binary, "./cmd/initializr")
	corrections := verifyCombinations(repo, binary, work, combinations(atoms))
	content, err := json.MarshalIndent(corrections, "", "  ")
	check(err)
	check(os.WriteFile(filepath.Join(modules, "corrections.json"), append(content, '\n'), 0o644))
	fmt.Printf("verified %d combinations, %d need corrections\n", len(combinations(atoms)), len(corrections))
	fmt.Println("previous lockfiles (if any) were moved to", filepath.Join(work, "previous-modules"))
}

func verifyCombinations(repo, binary, work string, combined []atom) map[string]correction {
	corrections := map[string]correction{}
	var mutex sync.Mutex
	var group sync.WaitGroup
	pending := make(chan atom)
	for range runtime.NumCPU() {
		group.Go(func() {
			for combination := range pending {
				directory := filepath.Join(work, "combination", combination.key)
				args := append([]string{"new", "go", "--name", "lockfile", "--module", "example.com/lockfile", "--dir", directory, "-o", "json"}, combination.args...)
				run(repo, binary, args...)
				merged := readLockfile(directory)
				run(directory, "go", "mod", "tidy")
				fix, needed := diffLockfiles(merged, readLockfile(directory))
				check(os.RemoveAll(directory))
				if needed {
					mutex.Lock()
					corrections[combination.key] = fix
					mutex.Unlock()
					fmt.Println("corrected", combination.key)
				}
			}
		})
	}
	for _, combination := range combined {
		pending <- combination
	}
	close(pending)
	group.Wait()
	return corrections
}

type lockfile struct {
	requires map[string]correctedRequire
	sums     []string
}

func readLockfile(directory string) lockfile {
	parsed := parse(filepath.Join(directory, "go.mod"))
	requires := map[string]correctedRequire{}
	for _, require := range parsed.Require {
		requires[require.Mod.Path] = correctedRequire{Path: require.Mod.Path, Version: require.Mod.Version, Indirect: require.Indirect}
	}
	content, err := os.ReadFile(filepath.Join(directory, "go.sum"))
	check(err)
	return lockfile{requires: requires, sums: strings.Split(strings.TrimSpace(string(content)), "\n")}
}

func diffLockfiles(merged, tidy lockfile) (correction, bool) {
	fix := correction{}
	for path := range merged.requires {
		if _, kept := tidy.requires[path]; !kept {
			fix.DropRequire = append(fix.DropRequire, path)
		}
	}
	for path, require := range tidy.requires {
		if merged.requires[path] != require {
			fix.SetRequire = append(fix.SetRequire, require)
		}
	}
	for _, line := range merged.sums {
		if !slices.Contains(tidy.sums, line) {
			fix.DropSum = append(fix.DropSum, line)
		}
	}
	for _, line := range tidy.sums {
		if !slices.Contains(merged.sums, line) {
			fix.AddSum = append(fix.AddSum, line)
		}
	}
	slices.Sort(fix.DropRequire)
	slices.SortFunc(fix.SetRequire, func(a, b correctedRequire) int { return strings.Compare(a.Path, b.Path) })
	slices.Sort(fix.DropSum)
	slices.Sort(fix.AddSum)
	return fix, len(fix.DropRequire)+len(fix.SetRequire)+len(fix.DropSum)+len(fix.AddSum) > 0
}

func combinations(atoms []atom) []atom {
	combined := []atom{}
	for _, base := range atoms {
		if len(base.integrations) > 0 {
			continue
		}
		candidates := []integrationAtom{}
		for _, candidate := range atoms {
			if len(candidate.integrations) == 1 && strings.HasPrefix(candidate.key, base.key+"+") {
				candidates = append(candidates, candidate.integrations[0])
			}
		}
		subsets := [][]integrationAtom{{}}
		for _, candidate := range candidates {
			for _, subset := range slices.Clone(subsets) {
				if !candidate.instances && slices.ContainsFunc(subset, func(chosen integrationAtom) bool { return chosen.block == candidate.block }) {
					continue
				}
				subsets = append(subsets, append(slices.Clone(subset), candidate))
			}
		}
		for _, subset := range subsets[1:] {
			combined = append(combined, withIntegrations(base, subset))
		}
	}
	return combined
}

func catalogAtoms(path string) []atom {
	content, err := os.ReadFile(path)
	check(err)
	var language catalog
	check(json.Unmarshal(content, &language))
	integrations := []integrationAtom{}
	for _, block := range language.Blocks {
		if block.Status == "available" && block.Kind == "integration" {
			for _, assignment := range optionAssignments(block) {
				integrations = append(integrations, integrationAtom{suffix: assignment.key, block: block.Id, options: assignment.options, instances: block.Instances, pairs: block.Pairs})
			}
		}
	}
	slices.SortFunc(integrations, func(a, b integrationAtom) int { return strings.Compare(a.suffix, b.suffix) })
	atoms := []atom{}
	for _, entrypoint := range language.Blocks {
		if entrypoint.Status != "available" || entrypoint.Kind != "entrypoint" || len(entrypoint.Requires) > 0 {
			continue
		}
		addOns := append(slices.Clone(integrations), addOnEntrypoints(language, entrypoint.Id)...)
		slices.SortFunc(addOns, func(a, b integrationAtom) int { return strings.Compare(a.suffix, b.suffix) })
		for _, assignment := range optionAssignments(entrypoint) {
			base := atom{key: assignment.key, args: append([]string{"--entrypoint", entrypoint.Id}, optionArgs(assignment.options)...)}
			atoms = append(atoms, base)
			for _, addOn := range addOns {
				atoms = append(atoms, withIntegrations(base, []integrationAtom{addOn}))
			}
			atoms = append(atoms, pairAtoms(base, addOns)...)
		}
	}
	return atoms
}

func pairAtoms(base atom, addOns []integrationAtom) []atom {
	pairs := []atom{}
	for _, pairing := range addOns {
		if !pairing.pairs {
			continue
		}
		for _, other := range addOns {
			if other.suffix != pairing.suffix {
				pairs = append(pairs, withIntegrations(base, []integrationAtom{pairing, other}))
			}
		}
	}
	return pairs
}

func addOnEntrypoints(language catalog, base string) []integrationAtom {
	addOns := []integrationAtom{}
	for _, block := range language.Blocks {
		if block.Status == "available" && block.Kind == "entrypoint" && slices.Contains(block.Requires, base) {
			addOns = append(addOns, integrationAtom{suffix: block.Id, block: block.Id, entrypoint: true})
		}
		if block.Status == "available" && block.Kind == "runtime" && slices.Contains(block.Requires, base) {
			addOns = append(addOns, integrationAtom{suffix: block.Id, block: block.Id, runtime: true})
		}
	}
	return addOns
}

func withIntegrations(base atom, integrations []integrationAtom) atom {
	suffixes := []string{}
	selections := []string{}
	perInstance := map[string][]string{}
	args := slices.Clone(base.args)
	for index, integration := range integrations {
		suffixes = append(suffixes, integration.suffix)
		if integration.entrypoint {
			entrypointArg := slices.Index(args, "--entrypoint") + 1
			args[entrypointArg] += "," + integration.block
			continue
		}
		if integration.runtime {
			args = append(args, "--runtime", integration.block)
			continue
		}
		if !integration.instances {
			selections = append(selections, integration.block)
			args = append(args, optionArgs(integration.options)...)
			continue
		}
		name := fmt.Sprintf("db%d", index+1)
		selections = append(selections, integration.block+":"+name)
		for _, option := range integration.options {
			perInstance[option[0]] = append(perInstance[option[0]], name+"="+option[1])
		}
	}
	for _, name := range slices.Sorted(maps.Keys(perInstance)) {
		args = append(args, "--"+name, strings.Join(perInstance[name], ","))
	}
	slices.Sort(suffixes)
	return atom{
		key:          base.key + "+" + strings.Join(suffixes, "+"),
		args:         append(args, "--with", strings.Join(selections, ",")),
		integrations: integrations,
	}
}

func optionArgs(options [][2]string) []string {
	args := []string{}
	for _, option := range options {
		args = append(args, "--"+option[0], option[1])
	}
	return args
}

type assignment struct {
	key     string
	options [][2]string
}

func optionAssignments(block block) []assignment {
	options := slices.DeleteFunc(slices.Clone(block.Options), func(candidate option) bool { return candidate.DependencyNeutral })
	slices.SortFunc(options, func(a, b option) int { return strings.Compare(a.Name, b.Name) })
	assignments := []assignment{{key: block.Id}}
	for _, option := range options {
		next := []assignment{}
		for _, current := range assignments {
			for _, value := range option.Values {
				next = append(next, assignment{
					key:     current.key + "." + option.Name + "-" + value,
					options: append(slices.Clone(current.options), [2]string{option.Name, value}),
				})
			}
		}
		assignments = next
	}
	return assignments
}

func requires(goMod string) map[string]string {
	parsed := parse(goMod)
	versions := map[string]string{}
	for _, require := range parsed.Require {
		versions[require.Mod.Path] = require.Mod.Version
	}
	return versions
}

func raise(universe, versions map[string]string) bool {
	changed := false
	for path, version := range versions {
		if current, found := universe[path]; !found || semver.Compare(version, current) > 0 {
			universe[path] = version
			changed = true
		}
	}
	return changed
}

func seed(goMod string, universe map[string]string) {
	parsed := parse(goMod)
	for path, version := range universe {
		check(parsed.AddRequire(path, version))
	}
	parsed.Cleanup()
	formatted, err := parsed.Format()
	check(err)
	check(os.WriteFile(goMod, formatted, 0o644))
}

func parse(goMod string) *modfile.File {
	content, err := os.ReadFile(goMod)
	check(err)
	parsed, err := modfile.Parse(goMod, content, nil)
	check(err)
	return parsed
}

func copyFile(from, to string) {
	content, err := os.ReadFile(from)
	check(err)
	check(os.WriteFile(to, content, 0o644))
}

func run(dir, name string, args ...string) {
	command := exec.Command(name, args...)
	command.Dir = dir
	command.Stderr = os.Stderr
	if output, err := command.Output(); err != nil {
		log.Fatalf("%s %s in %s: %v\n%s", name, strings.Join(args, " "), dir, err, output)
	}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

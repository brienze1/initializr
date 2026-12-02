package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

type catalog struct {
	Blocks []block `json:"blocks"`
}

type block struct {
	Id      string   `json:"id"`
	Kind    string   `json:"kind"`
	Status  string   `json:"status"`
	Options []option `json:"options"`
}

type option struct {
	Name   string   `json:"name"`
	Values []string `json:"values"`
}

type atom struct {
	key  string
	args []string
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
	fmt.Println("previous lockfiles (if any) were moved to", filepath.Join(work, "previous-modules"))
}

func catalogAtoms(path string) []atom {
	content, err := os.ReadFile(path)
	check(err)
	var language catalog
	check(json.Unmarshal(content, &language))
	integrations := []string{}
	for _, block := range language.Blocks {
		if block.Status == "available" && block.Kind == "integration" {
			integrations = append(integrations, block.Id)
		}
	}
	slices.Sort(integrations)
	atoms := []atom{}
	for _, entrypoint := range language.Blocks {
		if entrypoint.Status != "available" || entrypoint.Kind != "entrypoint" {
			continue
		}
		for _, base := range optionAssignments(entrypoint) {
			atoms = append(atoms, base)
			for _, integration := range integrations {
				atoms = append(atoms, atom{key: base.key + "+" + integration, args: append(slices.Clone(base.args), "--with", integration)})
			}
		}
	}
	return atoms
}

func optionAssignments(entrypoint block) []atom {
	options := slices.Clone(entrypoint.Options)
	slices.SortFunc(options, func(a, b option) int { return strings.Compare(a.Name, b.Name) })
	assignments := []atom{{key: entrypoint.Id, args: []string{"--entrypoint", entrypoint.Id}}}
	for _, option := range options {
		next := []atom{}
		for _, assignment := range assignments {
			for _, value := range option.Values {
				next = append(next, atom{
					key:  assignment.key + "." + option.Name + "-" + value,
					args: append(slices.Clone(assignment.args), "--"+option.Name, value),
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

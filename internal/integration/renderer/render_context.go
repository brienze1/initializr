package renderer

import (
	"maps"
	"slices"
	"strings"

	"github.com/brienze1/initializr/internal/domain/entity"
)

const (
	itemsInMemory   = "memory"
	itemsInSql      = "sql"
	itemsInDynamoDb = "dynamodb"
)

type renderContext struct {
	Options         map[string]string
	optionOwners    map[string]string
	instanceOptions map[string]bool
	neutralOptions  []string
	instanceAtoms   []string
	pairings        []string
	Instances       []databaseContext
	Databases       []databaseContext
	DynamoDbs       []databaseContext
	PrimaryDb       databaseContext
	OwnedDatabases  []databaseContext
	Db              databaseContext
	Name            string
	Module          string
	Prefix          string
	PrefixLower     string
	RepoSlug        string
	RepoFlag        string
	ItemsStore      string
	Entrypoint      string
	RuntimeBlock    string
	Entrypoints     []string
	Integrations    []string
	Families        []string
}

func instanceAtoms(instances []entity.BlockInstance) []string {
	atoms := []string{}
	for _, instance := range instances {
		atom := instance.Block
		names := slices.Sorted(maps.Keys(instance.Options))
		for _, name := range names {
			atom += "." + name + "-" + instance.Options[name]
		}
		if !slices.Contains(atoms, atom) {
			atoms = append(atoms, atom)
		}
	}
	return atoms
}

func (r renderContext) has(ids ...string) bool {
	for _, id := range ids {
		if slices.Contains(r.Entrypoints, id) || slices.Contains(r.Integrations, id) || (r.RuntimeBlock != "" && r.RuntimeBlock == id) {
			return true
		}
	}
	return false
}

func (r renderContext) option(name string) string {
	return r.Options[name]
}

func (r renderContext) optionNames() []string {
	names := make([]string, 0, len(r.Options))
	for name := range r.Options {
		if !r.instanceOptions[name] {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func (r renderContext) lockOptionNames() []string {
	return slices.DeleteFunc(r.optionNames(), func(name string) bool { return slices.Contains(r.neutralOptions, name) })
}

func (r renderContext) lockAtoms() []string {
	base := r.Entrypoints[0]
	for _, name := range r.lockOptionNames() {
		if owner, owned := r.optionOwners[name]; !owned || slices.Contains(r.Entrypoints, owner) {
			base += "." + name + "-" + r.Options[name]
		}
	}
	atoms := []string{base}
	suffixes := slices.Clone(r.instanceAtoms)
	for _, integration := range r.Integrations {
		if !slices.ContainsFunc(r.Instances, func(instance databaseContext) bool { return instance.Kind == integration }) {
			suffixes = append(suffixes, r.integrationAtom(integration))
		}
	}
	suffixes = append(suffixes, r.Entrypoints[1:]...)
	if r.RuntimeBlock != "" {
		suffixes = append(suffixes, r.RuntimeBlock)
	}
	slices.Sort(suffixes)
	for _, suffix := range suffixes {
		atoms = append(atoms, base+"+"+suffix)
	}
	for _, pairing := range r.pairings {
		pairing = r.integrationAtom(pairing)
		for _, suffix := range suffixes {
			if suffix != pairing {
				pair := []string{pairing, suffix}
				slices.Sort(pair)
				atoms = append(atoms, base+"+"+strings.Join(pair, "+"))
			}
		}
	}
	return atoms
}

func (r renderContext) integrationAtom(integration string) string {
	atom := integration
	for _, name := range r.lockOptionNames() {
		if r.optionOwners[name] == integration {
			atom += "." + name + "-" + r.Options[name]
		}
	}
	return atom
}

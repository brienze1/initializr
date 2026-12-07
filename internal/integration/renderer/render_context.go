package renderer

import (
	"maps"
	"slices"
	"strings"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type renderContext struct {
	Options         map[string]string
	optionOwners    map[string]string
	instanceOptions map[string]bool
	neutralOptions  []string
	instanceAtoms   []string
	pairings        []string
	Databases       []databaseContext
	PrimaryDb       databaseContext
	OwnedDatabases  []databaseContext
	Db              databaseContext
	Name            string
	Module          string
	Prefix          string
	PrefixLower     string
	RepoSlug        string
	RepoFlag        string
	Entrypoint      string
	RuntimeBlock    string
	Entrypoints     []string
	Integrations    []string
	Families        []string
}

func newRenderContext(request entity.GenerationRequest) renderContext {
	slug, hasSlug := request.Module.RepoSlug()
	repoFlag := ""
	if hasSlug {
		repoFlag = "--repo " + slug + " "
	}
	context := renderContext{
		Name:            request.Name.Value,
		Module:          request.Module.Value,
		Prefix:          request.Name.IssuePrefix(),
		PrefixLower:     strings.ToLower(request.Name.IssuePrefix()),
		RepoSlug:        slug,
		RepoFlag:        repoFlag,
		Entrypoint:      request.Entrypoint,
		RuntimeBlock:    request.RuntimeBlockId(),
		Entrypoints:     slices.Clone(request.Entrypoints),
		Families:        slices.Clone(request.Families),
		Integrations:    blockIds(request.Integrations),
		pairings:        slices.Clone(request.Pairings),
		Options:         maps.Clone(request.Options),
		optionOwners:    maps.Clone(request.OptionOwners),
		instanceOptions: instanceOptionNames(request.Instances),
		neutralOptions:  slices.Clone(request.NeutralOptions),
		instanceAtoms:   instanceAtoms(request.Instances),
		Databases:       newDatabaseContexts(request.Instances),
	}
	if len(context.Databases) > 0 {
		context.PrimaryDb = context.Databases[0]
	}
	for _, database := range context.Databases {
		if database.Owned {
			context.OwnedDatabases = append(context.OwnedDatabases, database)
		}
	}
	return context
}

func blockIds(integrations []string) []string {
	ids := []string{}
	for _, integration := range integrations {
		if id := entity.ParseBlockInstance(integration).Block; !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

func instanceOptionNames(instances []entity.BlockInstance) map[string]bool {
	names := map[string]bool{}
	for _, instance := range instances {
		for name := range instance.Options {
			names[name] = true
		}
	}
	return names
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

func (r renderContext) lockKey() string {
	return strings.Join(append([]string{r.lockBase()}, r.lockSuffixes()...), "+")
}

func (r renderContext) lockAtoms() []string {
	base := r.lockBase()
	atoms := []string{base}
	suffixes := r.lockSuffixes()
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

func (r renderContext) lockBase() string {
	base := r.Entrypoints[0]
	for _, name := range r.lockOptionNames() {
		if owner, owned := r.optionOwners[name]; !owned || slices.Contains(r.Entrypoints, owner) {
			base += "." + name + "-" + r.Options[name]
		}
	}
	return base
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

func (r renderContext) lockSuffixes() []string {
	suffixes := slices.Clone(r.instanceAtoms)
	for _, integration := range r.Integrations {
		if !slices.ContainsFunc(r.Databases, func(database databaseContext) bool { return database.Kind == integration }) {
			suffixes = append(suffixes, r.integrationAtom(integration))
		}
	}
	suffixes = append(suffixes, r.Entrypoints[1:]...)
	if r.RuntimeBlock != "" {
		suffixes = append(suffixes, r.RuntimeBlock)
	}
	slices.Sort(suffixes)
	return suffixes
}

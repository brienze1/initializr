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

func newRenderContext(request entity.GenerationRequest) renderContext {
	slug, hasSlug := request.Module.RepoSlug()
	repoFlag := ""
	if hasSlug {
		repoFlag = "--repo " + slug + " "
	}
	integrations := []string{}
	for _, integration := range request.Integrations {
		if id := entity.ParseBlockInstance(integration).Block; !slices.Contains(integrations, id) {
			integrations = append(integrations, id)
		}
	}
	instanceOptions := map[string]bool{}
	instances := make([]databaseContext, 0, len(request.Instances))
	for index, instance := range request.Instances {
		for name := range instance.Options {
			instanceOptions[name] = true
		}
		database := databaseContext{
			Kind:              instance.Block,
			Family:            instance.Family,
			Name:              instance.Name,
			Title:             strings.ToUpper(instance.Name[:1]) + instance.Name[1:],
			Env:               strings.ToUpper(instance.Name) + "_DB",
			Owned:             instance.Options[schemaOption] == schemaOwned,
			Primary:           index == 0,
			MigrationsDir:     primaryMigrationsDir,
			MigrationsPackage: primaryMigrationsDir,
		}
		if database.Kind == dynamoDbBlock {
			database.Env = strings.ToUpper(instance.Name) + "_DYNAMODB"
		}
		if !database.Primary {
			database.MigrationsDir = primaryMigrationsDir + "/" + instance.Name
			database.MigrationsPackage = instance.Name
		}
		instances = append(instances, database)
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
		Integrations:    integrations,
		pairings:        slices.Clone(request.Pairings),
		Options:         maps.Clone(request.Options),
		optionOwners:    maps.Clone(request.OptionOwners),
		instanceOptions: instanceOptions,
		neutralOptions:  slices.Clone(request.NeutralOptions),
		instanceAtoms:   instanceAtoms(request.Instances),
		Instances:       instances,
		ItemsStore:      itemsInMemory,
	}
	for _, instance := range context.Instances {
		switch {
		case instance.Family == sqlFamily:
			context.Databases = append(context.Databases, instance)
		case instance.Kind == dynamoDbBlock:
			context.DynamoDbs = append(context.DynamoDbs, instance)
		}
	}
	if len(context.Instances) > 0 {
		context.PrimaryDb = context.Instances[0]
		context.ItemsStore = itemsInSql
		if context.PrimaryDb.Kind == dynamoDbBlock {
			context.ItemsStore = itemsInDynamoDb
		}
	}
	for _, database := range context.Databases {
		if database.Owned {
			context.OwnedDatabases = append(context.OwnedDatabases, database)
		}
	}
	return context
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

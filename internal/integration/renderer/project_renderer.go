package renderer

import (
	"bytes"
	"context"
	"errors"
	"go/format"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"text/template"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"

	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/pkg/errs"
	"github.com/brienze1/initializr/pkg/logger"
)

const (
	templateSuffix = ".tmpl"
	goSuffix       = ".go"
)

type projectRenderer struct {
	templates fs.FS
}

func NewProjectRenderer(templates fs.FS) adapter.ProjectRenderer {
	return &projectRenderer{templates: templates}
}

func (p *projectRenderer) Render(ctx context.Context, request entity.GenerationRequest) ([]entity.GeneratedFile, error) {
	logger.Debug(ctx, "Started", request)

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
	data := renderContext{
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
	for _, instance := range data.Instances {
		switch {
		case instance.Family == sqlFamily:
			data.Databases = append(data.Databases, instance)
		case instance.Kind == dynamoDbBlock:
			data.DynamoDbs = append(data.DynamoDbs, instance)
		}
	}
	if len(data.Instances) > 0 {
		data.PrimaryDb = data.Instances[0]
		data.ItemsStore = itemsInSql
		if data.PrimaryDb.Kind == dynamoDbBlock {
			data.ItemsStore = itemsInDynamoDb
		}
	}
	for _, database := range data.Databases {
		if database.Owned {
			data.OwnedDatabases = append(data.OwnedDatabases, database)
		}
	}
	root := "templates/" + request.Language
	sources := []source{
		{directory: "templates/shared/files", destination: ""},
		{directory: "templates/shared/claude/skills", destination: ".claude/skills"},
		{directory: root + "/base", destination: ""},
		{directory: root + "/claude/root", destination: ""},
		{directory: root + "/claude/commands", destination: ".claude/commands"},
		{directory: root + "/claude/skills/core", destination: ".claude/skills"},
	}
	for _, entrypoint := range data.Entrypoints {
		sources = append(sources, blockSources(root, entrypoint)...)
	}
	if data.RuntimeBlock != "" {
		sources = append(sources, blockSources(root, data.RuntimeBlock)...)
	}
	for _, name := range data.optionNames() {
		value := data.option(name)
		sources = append(sources,
			source{directory: root + "/options/" + name + "/" + value, destination: ""},
			source{directory: root + "/claude/skills/options/" + name + "/" + value, destination: ".claude/skills"},
		)
	}
	for _, family := range data.Families {
		sources = append(sources, blockSources(root, family)...)
	}
	for _, integration := range data.Integrations {
		sources = append(sources, blockSources(root, integration)...)
	}
	output := &renderOutput{files: map[string][]byte{}}
	for _, source := range sources {
		if err := p.renderSource(source, data, output); err != nil {
			return nil, err
		}
	}
	if err := p.lockDependencies(request.Language, data, output); err != nil {
		return nil, err
	}
	files := make([]entity.GeneratedFile, 0, len(output.files))
	for _, file := range slices.Sorted(maps.Keys(output.files)) {
		files = append(files, entity.GeneratedFile{Path: file, Content: output.files[file]})
	}

	logger.Debug(ctx, "Finished", map[string]any{"files": len(files)})
	return files, nil
}

func (p *projectRenderer) renderSource(source source, data renderContext, output *renderOutput) error {
	err := fs.WalkDir(p.templates, source.directory, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(p.templates, file)
		if err != nil {
			return errs.InternalServerError(err, "INIT-07500", "failed to read template "+file)
		}
		destination := path.Join(source.destination, strings.TrimPrefix(file, source.directory+"/"))
		instances := data.Databases
		switch {
		case strings.Contains(destination, "__dynamodb__"):
			instances = data.DynamoDbs
		case !strings.Contains(destination, "__db"):
			return p.addFile(destination, content, data, output)
		}
		for _, database := range instances {
			instanceData := data
			instanceData.Db = database
			instanceDestination := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(destination, "__dbmigrations__", database.MigrationsDir), "__dynamodb__", database.Name), "__db__", database.Name)
			if err := p.addFile(instanceDestination, content, instanceData, output); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (p *projectRenderer) addFile(destination string, content []byte, data renderContext, output *renderOutput) error {
	if strings.HasSuffix(destination, templateSuffix) {
		destination = strings.TrimSuffix(destination, templateSuffix)
		parsed, err := template.New(destination).
			Delims("[[", "]]").
			Option("missingkey=error").
			Funcs(template.FuncMap{"has": data.has, "option": data.option}).
			Parse(string(content))
		if err != nil {
			return errs.InternalServerError(err, "INIT-09500", "failed to parse template "+destination)
		}
		var rendered bytes.Buffer
		if err := parsed.Execute(&rendered, data); err != nil {
			return errs.InternalServerError(err, "INIT-10500", "failed to render template "+destination)
		}
		if len(bytes.TrimSpace(rendered.Bytes())) == 0 {
			return nil
		}
		content = rendered.Bytes()
	}
	if strings.HasSuffix(destination, goSuffix) {
		formatted, err := format.Source(content)
		if err != nil {
			return errs.InternalServerError(err, "INIT-16500", "failed to format generated Go file "+destination)
		}
		content = formatted
	}
	if _, exists := output.files[destination]; exists {
		return errs.InternalServerError(errors.New(destination), "INIT-08500", "two templates produce the same file "+destination)
	}
	output.files[destination] = content
	return nil
}

func (p *projectRenderer) lockDependencies(language string, data renderContext, output *renderOutput) error {
	atoms := make([]lockfile, 0, len(data.lockAtoms()))
	for _, atom := range data.lockAtoms() {
		directory := "templates/" + language + "/modules/" + atom
		goMod, modErr := fs.ReadFile(p.templates, directory+"/go.mod.lock")
		goSum, sumErr := fs.ReadFile(p.templates, directory+"/go.sum")
		if modErr != nil || sumErr != nil {
			return nil
		}
		atoms = append(atoms, lockfile{goMod: goMod, goSum: goSum})
	}
	merged, err := modfile.Parse("go.mod", output.files["go.mod"], nil)
	if err != nil {
		return errs.InternalServerError(err, "INIT-11500", "failed to parse the go.mod template")
	}
	for _, require := range slices.Clone(merged.Require) {
		if err := merged.DropRequire(require.Mod.Path); err != nil {
			return errs.InternalServerError(err, "INIT-14500", "failed to reset the go.mod template")
		}
	}
	merged.Cleanup()
	requires := map[string]lockedRequire{}
	sums := map[module.Version]string{}
	for _, atom := range atoms {
		if err := collectRequires(atom.goMod, requires); err != nil {
			return err
		}
		collectSums(atom.goSum, sums)
	}
	requirePaths := slices.Sorted(maps.Keys(requires))
	sorted := make([]*modfile.Require, 0, len(requirePaths))
	for _, requirePath := range requirePaths {
		sorted = append(sorted, &modfile.Require{Mod: module.Version{Path: requirePath, Version: requires[requirePath].version}, Indirect: requires[requirePath].indirect})
	}
	merged.SetRequireSeparateIndirect(sorted)
	merged.Cleanup()
	goMod, err := merged.Format()
	if err != nil {
		return errs.InternalServerError(err, "INIT-12500", "failed to format go.mod")
	}
	versions := slices.Collect(maps.Keys(sums))
	module.Sort(versions)
	var goSum bytes.Buffer
	for _, version := range versions {
		goSum.WriteString(version.Path + " " + version.Version + " " + sums[version] + "\n")
	}
	output.files["go.mod"] = goMod
	output.files["go.sum"] = goSum.Bytes()
	return nil
}

type renderOutput struct {
	files map[string][]byte
}

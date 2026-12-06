package entity

import (
	"slices"
	"strings"
)

const (
	defaultEntrypoint   = "api"
	entrypointSeparator = ","
	ServerRuntime       = "server"
)

const (
	FieldLanguage   = "language"
	FieldName       = "name"
	FieldModule     = "module"
	FieldDir        = "dir"
	FieldEntrypoint = "entrypoint"
	FieldWith       = "with"
	FieldRuntime    = "runtime"
)

type GenerationRequest struct {
	Options        map[string]string
	OptionOwners   map[string]string
	Name           ProjectName
	Module         ModulePath
	Language       string
	TargetDir      string
	Entrypoint     string
	Runtime        string
	Entrypoints    []string
	Integrations   []string
	Families       []string
	Pairings       []string
	NeutralOptions []string
	Instances      []BlockInstance
	DryRun         bool
	Force          bool
}

func (g *GenerationRequest) Normalize() {
	g.Language = strings.ToLower(strings.TrimSpace(g.Language))
	g.parseEntrypoints()
	g.Runtime = g.RuntimeId()
	if strings.TrimSpace(g.TargetDir) == "" {
		g.TargetDir = g.Name.Value
	}
	integrations := uniqueIds(g.Integrations)
	slices.Sort(integrations)
	g.Integrations = integrations
	options := map[string]string{}
	for name, value := range g.Options {
		options[strings.ToLower(strings.TrimSpace(name))] = strings.ToLower(strings.TrimSpace(value))
	}
	g.Options = options
}

func (g *GenerationRequest) parseEntrypoints() {
	g.Entrypoints = uniqueIds(strings.Split(g.Entrypoint, entrypointSeparator))
	if len(g.Entrypoints) == 0 {
		g.Entrypoints = []string{defaultEntrypoint}
	}
	g.Entrypoint = strings.Join(g.Entrypoints, entrypointSeparator)
}

func (g *GenerationRequest) RuntimeId() string {
	runtime := strings.ToLower(strings.TrimSpace(g.Runtime))
	if runtime == "" {
		return ServerRuntime
	}
	return runtime
}

func (g *GenerationRequest) RuntimeBlockId() string {
	if runtime := g.RuntimeId(); runtime != ServerRuntime {
		return runtime
	}
	return ""
}

func (g *GenerationRequest) ensureEntrypoints() {
	if len(g.Entrypoints) == 0 {
		g.parseEntrypoints()
	}
}

func (g *GenerationRequest) Validate(catalog Catalog, moduleIsValid bool) []FieldError {
	g.ensureEntrypoints()
	fieldErrors := []FieldError{}
	language, languageFound := catalog.FindLanguage(g.Language)
	if !languageFound {
		fieldErrors = append(fieldErrors, FieldError{Field: FieldLanguage, Message: "unknown language \"" + g.Language + "\""})
	}
	fieldErrors = append(fieldErrors, g.validateName()...)
	fieldErrors = append(fieldErrors, g.validateModule(moduleIsValid)...)
	if !languageFound {
		return fieldErrors
	}
	for _, entrypoint := range g.Entrypoints {
		fieldErrors = append(fieldErrors, g.validateBlock(language, FieldEntrypoint, entrypoint, true)...)
	}
	for _, integration := range g.Integrations {
		fieldErrors = append(fieldErrors, g.validateIntegration(language, ParseBlockInstance(integration))...)
	}
	fieldErrors = append(fieldErrors, g.validateRuntime(language)...)
	if len(fieldErrors) > 0 {
		return fieldErrors
	}
	if fieldErrors := g.validateRequires(language); len(fieldErrors) > 0 {
		return fieldErrors
	}
	if fieldErrors := g.validateInstances(language); len(fieldErrors) > 0 {
		return fieldErrors
	}
	return g.validateOptions(language)
}

func (g *GenerationRequest) validateRequires(language Language) []FieldError {
	for _, entrypoint := range g.Entrypoints {
		block, _ := language.FindBlock(entrypoint)
		for _, required := range block.Requires {
			if !g.selects(required) {
				return []FieldError{{Field: FieldEntrypoint, Message: "entrypoint \"" + entrypoint + "\" needs \"" + required + "\": use --entrypoint " + strings.Join(append([]string{required}, g.Entrypoints...), entrypointSeparator)}}
			}
		}
	}
	if runtime := g.RuntimeBlockId(); runtime != "" {
		block, _ := language.FindBlock(runtime)
		for _, required := range block.Requires {
			if !g.selects(required) {
				return []FieldError{{Field: FieldRuntime, Message: "runtime \"" + runtime + "\" needs \"" + required + "\": use --entrypoint " + required}}
			}
		}
	}
	return nil
}

func (g *GenerationRequest) validateRuntime(language Language) []FieldError {
	runtime := g.RuntimeBlockId()
	if runtime == "" {
		return nil
	}
	block, found := language.FindBlock(runtime)
	switch {
	case !found || !block.IsRuntime():
		return []FieldError{{Field: FieldRuntime, Message: "unknown runtime \"" + runtime + "\": use one of " + strings.Join(language.RuntimeIds(), ", ")}}
	case !block.IsAvailable():
		return []FieldError{{Field: FieldRuntime, Message: "block \"" + runtime + "\" is planned and not available yet"}}
	}
	return nil
}

func (g *GenerationRequest) selects(id string) bool {
	if runtime := g.RuntimeBlockId(); runtime != "" && runtime == id {
		return true
	}
	return slices.Contains(g.Entrypoints, id) || slices.ContainsFunc(g.Integrations, func(integration string) bool { return ParseBlockInstance(integration).Block == id })
}

func (g *GenerationRequest) selectsAll(ids []string) bool {
	for _, id := range ids {
		if !g.selects(id) {
			return false
		}
	}
	return true
}

func (g *GenerationRequest) sortEntrypoints(language Language) {
	slices.SortStableFunc(g.Entrypoints, func(a, b string) int {
		return language.BlockIndex(a) - language.BlockIndex(b)
	})
	g.Entrypoint = strings.Join(g.Entrypoints, entrypointSeparator)
}

func (g *GenerationRequest) families(language Language) []string {
	families := []string{}
	for _, block := range language.Blocks {
		if block.Family != "" && g.selects(block.Id) && g.selectsAll(block.FamilyRequires) && !slices.Contains(families, block.Family) {
			families = append(families, block.Family)
		}
	}
	return families
}

func (g *GenerationRequest) pairings(language Language) []string {
	pairings := []string{}
	for _, block := range language.Blocks {
		if block.Pairs && block.IsIntegration() && g.selects(block.Id) {
			pairings = append(pairings, block.Id)
		}
	}
	slices.Sort(pairings)
	return pairings
}

func uniqueIds(values []string) []string {
	ids := []string{}
	for _, value := range values {
		id := strings.ToLower(strings.TrimSpace(value))
		if id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (g *GenerationRequest) instances(language Language) []BlockInstance {
	instances := []BlockInstance{}
	for _, integration := range g.Integrations {
		instance := ParseBlockInstance(integration)
		if block, found := language.FindBlock(instance.Block); found && block.Instances {
			instance.Family = block.Family
			instances = append(instances, instance)
		}
	}
	return instances
}

func (g *GenerationRequest) InstanceOption(name, instance string) string {
	shared, perInstance := splitInstanceValues(g.Options[name])
	if value, found := perInstance[instance]; found {
		return value
	}
	return shared
}

func (g *GenerationRequest) ResolveOptions(language Language) {
	g.ensureEntrypoints()
	g.sortEntrypoints(language)
	options := map[string]string{}
	owners := map[string]string{}
	neutral := []string{}
	for _, block := range g.selectedBlocks(language) {
		for _, option := range block.Options {
			if option.PerInstance {
				options[option.Name] = g.resolveInstanceOption(language, option)
				continue
			}
			owners[option.Name] = block.Id
			options[option.Name] = option.Default
			if option.DependencyNeutral && !slices.Contains(neutral, option.Name) {
				neutral = append(neutral, option.Name)
			}
			if value, chosen := g.Options[option.Name]; chosen {
				options[option.Name] = value
			}
		}
	}
	g.Options = options
	g.OptionOwners = owners
	g.NeutralOptions = neutral
	g.Families = g.families(language)
	g.Pairings = g.pairings(language)
	g.Instances = g.instances(language)
	for index, instance := range g.Instances {
		g.Instances[index].Options = map[string]string{}
		block, _ := language.FindBlock(instance.Block)
		for _, option := range block.Options {
			if option.PerInstance {
				g.Instances[index].Options[option.Name] = g.InstanceOption(option.Name, instance.Name)
			}
		}
	}
}

func (g *GenerationRequest) resolveInstanceOption(language Language, option BlockOption) string {
	shared, perInstance := splitInstanceValues(g.Options[option.Name])
	if shared == "" {
		shared = option.Default
	}
	values := []string{}
	distinct := map[string]bool{}
	for _, instance := range g.instancesOffering(language, option.Name) {
		value := shared
		if chosen, found := perInstance[instance.Name]; found {
			value = chosen
		}
		values = append(values, instance.Name+"="+value)
		distinct[value] = true
	}
	if len(distinct) == 1 {
		for value := range distinct {
			return value
		}
	}
	return strings.Join(values, ",")
}

func (g *GenerationRequest) instancesOffering(language Language, option string) []BlockInstance {
	instances := []BlockInstance{}
	for _, instance := range g.instances(language) {
		if block, found := language.FindBlock(instance.Block); found {
			if _, offered := block.FindOption(option); offered {
				instances = append(instances, instance)
			}
		}
	}
	return instances
}

func splitInstanceValues(raw string) (string, map[string]string) {
	shared := ""
	perInstance := map[string]string{}
	for _, entry := range strings.Split(raw, ",") {
		if name, value, scoped := strings.Cut(entry, "="); scoped {
			perInstance[name] = value
		} else if entry != "" {
			shared = entry
		}
	}
	return shared, perInstance
}

func (g *GenerationRequest) Option(name string) string {
	return g.Options[name]
}

func (g *GenerationRequest) ConflictsWith(target TargetState) bool {
	return !target.IsEmpty() && !g.Force
}

func (g *GenerationRequest) ShouldWrite() bool {
	return !g.DryRun
}

func (g *GenerationRequest) HasIntegration(id string) bool {
	return slices.Contains(g.Integrations, id)
}

func (g *GenerationRequest) validateOptions(language Language) []FieldError {
	names := make([]string, 0, len(g.Options))
	for name := range g.Options {
		names = append(names, name)
	}
	slices.Sort(names)
	fieldErrors := []FieldError{}
	for _, name := range names {
		option, found := g.findOption(language, name)
		switch {
		case !found:
			fieldErrors = append(fieldErrors, FieldError{Field: name, Message: "option \"" + name + "\" is not offered by the selected blocks"})
		case option.PerInstance:
			fieldErrors = append(fieldErrors, g.validateInstanceOption(language, option)...)
		case !option.Allows(g.Options[name]):
			fieldErrors = append(fieldErrors, FieldError{Field: name, Message: "unknown " + name + " \"" + g.Options[name] + "\": use one of " + option.ValuesText()})
		}
	}
	return fieldErrors
}

func (g *GenerationRequest) validateInstanceOption(language Language, option BlockOption) []FieldError {
	shared, perInstance := splitInstanceValues(g.Options[option.Name])
	names := []string{}
	for _, instance := range g.instancesOffering(language, option.Name) {
		names = append(names, instance.Name)
	}
	values := []string{}
	if shared != "" {
		values = append(values, shared)
	}
	instanceNames := make([]string, 0, len(perInstance))
	for name, value := range perInstance {
		instanceNames = append(instanceNames, name)
		values = append(values, value)
	}
	slices.Sort(instanceNames)
	for _, value := range values {
		if !option.Allows(value) {
			return []FieldError{{Field: option.Name, Message: "unknown " + option.Name + " \"" + value + "\": use one of " + option.ValuesText()}}
		}
	}
	for _, name := range instanceNames {
		if !slices.Contains(names, name) {
			return []FieldError{{Field: option.Name, Message: "no instance named \"" + name + "\" offers " + option.Name}}
		}
	}
	return nil
}

func (g *GenerationRequest) validateIntegration(language Language, instance BlockInstance) []FieldError {
	if fieldErrors := g.validateBlock(language, FieldWith, instance.Block, false); len(fieldErrors) > 0 {
		return fieldErrors
	}
	block, _ := language.FindBlock(instance.Block)
	switch {
	case instance.Named && !block.Instances:
		return []FieldError{{Field: FieldWith, Message: "block \"" + instance.Block + "\" does not take an instance name"}}
	case !instance.HasValidName():
		return []FieldError{{Field: FieldWith, Message: "invalid instance name \"" + instance.Name + "\": use 1-20 lowercase letters or digits, starting with a letter"}}
	}
	return nil
}

func (g *GenerationRequest) validateInstances(language Language) []FieldError {
	seen := map[string]BlockInstance{}
	for _, instance := range g.instances(language) {
		previous, taken := seen[instance.Name]
		switch {
		case taken && !instance.Named && !previous.Named:
			return []FieldError{{Field: FieldWith, Message: "\"" + previous.Block + "\" and \"" + instance.Block + "\" would both be the instance \"" + DefaultInstanceName + "\": name them, e.g. " + instance.Block + ":<name>"}}
		case taken:
			return []FieldError{{Field: FieldWith, Message: "instance name \"" + instance.Name + "\" is used twice"}}
		}
		seen[instance.Name] = instance
	}
	return nil
}

func (g *GenerationRequest) findOption(language Language, name string) (BlockOption, bool) {
	for _, block := range g.selectedBlocks(language) {
		if option, found := block.FindOption(name); found {
			return option, true
		}
	}
	return BlockOption{}, false
}

func (g *GenerationRequest) selectedBlocks(language Language) []Block {
	blocks := []Block{}
	ids := slices.Clone(g.Entrypoints)
	for _, integration := range g.Integrations {
		ids = append(ids, ParseBlockInstance(integration).Block)
	}
	if runtime := g.RuntimeBlockId(); runtime != "" {
		ids = append(ids, runtime)
	}
	for _, id := range ids {
		if block, found := language.FindBlock(id); found && !slices.ContainsFunc(blocks, func(selected Block) bool { return selected.Id == block.Id }) {
			blocks = append(blocks, block)
		}
	}
	return blocks
}

func (g *GenerationRequest) validateName() []FieldError {
	if g.Name.IsEmpty() {
		return []FieldError{{Field: FieldName, Message: "required"}}
	}
	if !g.Name.IsValid() {
		return []FieldError{{Field: FieldName, Message: "must be 3-50 lowercase letters, digits or dashes, starting with a letter and not ending with a dash"}}
	}
	return nil
}

func (g *GenerationRequest) validateModule(moduleIsValid bool) []FieldError {
	if g.Module.IsEmpty() {
		return []FieldError{{Field: FieldModule, Message: "required"}}
	}
	if !moduleIsValid {
		return []FieldError{{Field: FieldModule, Message: "\"" + g.Module.Value + "\" is not a valid Go module path"}}
	}
	return nil
}

func (g *GenerationRequest) validateBlock(language Language, field, id string, entrypoint bool) []FieldError {
	block, found := language.FindBlock(id)
	switch {
	case !found:
		return []FieldError{{Field: field, Message: "unknown block \"" + id + "\""}}
	case entrypoint && !block.IsEntrypoint():
		return []FieldError{{Field: field, Message: "block \"" + id + "\" is not an entrypoint"}}
	case !entrypoint && !block.IsIntegration():
		return []FieldError{{Field: field, Message: "block \"" + id + "\" is not an integration"}}
	case !block.IsAvailable():
		return []FieldError{{Field: field, Message: "block \"" + id + "\" is planned and not available yet"}}
	}
	return nil
}

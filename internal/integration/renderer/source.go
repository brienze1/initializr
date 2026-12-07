package renderer

type source struct {
	directory   string
	destination string
}

func sourcesFor(context renderContext, language string) []source {
	root := "templates/" + language
	sources := []source{
		{directory: "templates/shared/files", destination: ""},
		{directory: "templates/shared/claude/skills", destination: ".claude/skills"},
		{directory: root + "/base", destination: ""},
		{directory: root + "/claude/root", destination: ""},
		{directory: root + "/claude/commands", destination: ".claude/commands"},
		{directory: root + "/claude/skills/core", destination: ".claude/skills"},
	}
	for _, entrypoint := range context.Entrypoints {
		sources = append(sources, blockSources(root, entrypoint)...)
	}
	if context.RuntimeBlock != "" {
		sources = append(sources, blockSources(root, context.RuntimeBlock)...)
	}
	for _, name := range context.optionNames() {
		value := context.option(name)
		sources = append(sources,
			source{directory: root + "/options/" + name + "/" + value, destination: ""},
			source{directory: root + "/claude/skills/options/" + name + "/" + value, destination: ".claude/skills"},
		)
	}
	for _, family := range context.Families {
		sources = append(sources, blockSources(root, family)...)
	}
	for _, integration := range context.Integrations {
		sources = append(sources, blockSources(root, integration)...)
	}
	return sources
}

func blockSources(root, block string) []source {
	return []source{
		{directory: root + "/blocks/" + block, destination: ""},
		{directory: root + "/claude/skills/blocks/" + block, destination: ".claude/skills"},
	}
}

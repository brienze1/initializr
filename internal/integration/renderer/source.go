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
		{directory: root + "/blocks/" + context.Entrypoint, destination: ""},
		{directory: root + "/claude/root", destination: ""},
		{directory: root + "/claude/commands", destination: ".claude/commands"},
		{directory: root + "/claude/skills/core", destination: ".claude/skills"},
		{directory: root + "/claude/skills/blocks/" + context.Entrypoint, destination: ".claude/skills"},
	}
	for _, name := range context.optionNames() {
		value := context.option(name)
		sources = append(sources,
			source{directory: root + "/options/" + name + "/" + value, destination: ""},
			source{directory: root + "/claude/skills/options/" + name + "/" + value, destination: ".claude/skills"},
		)
	}
	if len(context.Databases) > 0 {
		sources = append(sources,
			source{directory: root + "/blocks/sql", destination: ""},
			source{directory: root + "/claude/skills/blocks/sql", destination: ".claude/skills"},
		)
	}
	for _, integration := range context.Integrations {
		sources = append(sources,
			source{directory: root + "/blocks/" + integration, destination: ""},
			source{directory: root + "/claude/skills/blocks/" + integration, destination: ".claude/skills"},
		)
	}
	return sources
}

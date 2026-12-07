package renderer

type source struct {
	directory   string
	destination string
}

func blockSources(root, block string) []source {
	return []source{
		{directory: root + "/blocks/" + block, destination: ""},
		{directory: root + "/claude/skills/blocks/" + block, destination: ".claude/skills"},
	}
}

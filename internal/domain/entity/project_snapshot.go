package entity

type ProjectSnapshot struct {
	Path  string
	Files []GeneratedFile
}

func (p ProjectSnapshot) Find(path string) (GeneratedFile, bool) {
	for _, file := range p.Files {
		if file.Path == path {
			return file, true
		}
	}
	return GeneratedFile{}, false
}

func (p ProjectSnapshot) TargetState() TargetState {
	entries := make([]string, 0, len(p.Files))
	for _, file := range p.Files {
		entries = append(entries, file.Path)
	}
	return TargetState{Path: p.Path, Entries: entries, Exists: true, IsDirectory: true}
}

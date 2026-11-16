package entity

import (
	"io/fs"
	"strings"
)

const (
	regularFileMode    fs.FileMode = 0o644
	executableFileMode fs.FileMode = 0o755
)

type GeneratedFile struct {
	Path    string
	Content []byte
}

func (g GeneratedFile) Mode() fs.FileMode {
	if strings.HasSuffix(g.Path, ".sh") {
		return executableFileMode
	}
	return regularFileMode
}

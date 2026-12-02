package entity

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"path"
	"slices"
	"strings"
)

const (
	regularFileMode    fs.FileMode = 0o644
	executableFileMode fs.FileMode = 0o755
)

const (
	ClaudeFilePath    = "CLAUDE.md"
	managedBlockBegin = "<!-- initializr:begin -->"
	managedBlockEnd   = "<!-- initializr:end -->"
)

var managedDirectories = []string{".claude/skills/", ".claude/commands/", ".specify/"}

var projectOwnedDirectories = []string{".specify/memory/"}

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

func (g GeneratedFile) IsManaged() bool {
	return isManagedPath(g.Path)
}

func (g GeneratedFile) ManagedContent() ([]byte, bool) {
	if g.Path != ClaudeFilePath {
		return g.Content, true
	}
	start, end, found := managedBlock(g.Content)
	if !found {
		return nil, false
	}
	return g.Content[start:end], true
}

func (g GeneratedFile) Checksum() (string, bool) {
	content, found := g.ManagedContent()
	if !found {
		return "", false
	}
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:]), true
}

func (g GeneratedFile) WithManagedContentOf(rendered GeneratedFile) GeneratedFile {
	start, end, found := managedBlock(g.Content)
	block, rendersBlock := rendered.ManagedContent()
	if g.Path != ClaudeFilePath || !found || !rendersBlock {
		return GeneratedFile{Path: g.Path, Content: slices.Clone(rendered.Content)}
	}
	content := slices.Concat(g.Content[:start], block, g.Content[end:])
	return GeneratedFile{Path: g.Path, Content: content}
}

func isManagedPath(file string) bool {
	if file == "" || file != path.Clean(file) || path.IsAbs(file) || strings.Contains(file, `\`) || strings.HasPrefix(file, "../") {
		return false
	}
	if file == ClaudeFilePath {
		return true
	}
	if hasAnyPrefix(file, projectOwnedDirectories) {
		return false
	}
	return hasAnyPrefix(file, managedDirectories)
}

func hasAnyPrefix(file string, prefixes []string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool {
		return strings.HasPrefix(file, prefix)
	})
}

func managedBlock(content []byte) (int, int, bool) {
	start, end, begins, ends, offset := 0, 0, 0, 0, 0
	for line := range bytes.Lines(content) {
		switch strings.TrimSpace(string(line)) {
		case managedBlockBegin:
			start, begins = offset, begins+1
		case managedBlockEnd:
			end, ends = offset+len(line), ends+1
		}
		offset += len(line)
	}
	return start, end, begins == 1 && ends == 1 && end > start
}

package domain_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/brienze1/initializr/internal/domain/entity"
)

const claudeContent = "<!-- initializr:begin -->\n# Rules\n<!-- initializr:end -->\n\nProject rules\n"

func TestGeneratedFileIsManaged(t *testing.T) {
	cases := []struct {
		path    string
		managed bool
	}{
		{path: "CLAUDE.md", managed: true},
		{path: ".claude/skills/services.md", managed: true},
		{path: ".claude/skills/speckit-plan/SKILL.md", managed: true},
		{path: ".claude/commands/spec-task.md", managed: true},
		{path: ".specify/scripts/bash/common.sh", managed: true},
		{path: ".specify/memory/constitution.md", managed: false},
		{path: ".initializr.json", managed: false},
		{path: "go.mod", managed: false},
		{path: "README.md", managed: false},
		{path: "specs/.gitkeep", managed: false},
		{path: "docs/CLAUDE.md", managed: false},
		{path: ".claude/settings.json", managed: false},
		{path: ".claude/skills/../../go.mod", managed: false},
		{path: "../.claude/skills/x.md", managed: false},
		{path: "/.claude/skills/x.md", managed: false},
		{path: `.claude\skills\x.md`, managed: false},
		{path: "", managed: false},
	}
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			if got := (entity.GeneratedFile{Path: c.path}).IsManaged(); got != c.managed {
				t.Fatalf("IsManaged(%q) = %v, want %v", c.path, got, c.managed)
			}
		})
	}
}

func TestGeneratedFileManagedContent(t *testing.T) {
	cases := []struct {
		name    string
		path    string
		content string
		block   string
		found   bool
	}{
		{name: "regular file is whole", path: "README.md", content: "x\n", block: "x\n", found: true},
		{name: "claude block only", path: "CLAUDE.md", content: claudeContent, block: "<!-- initializr:begin -->\n# Rules\n<!-- initializr:end -->\n", found: true},
		{name: "indented markers", path: "CLAUDE.md", content: "  <!-- initializr:begin -->\r\nA\n<!-- initializr:end -->", block: "  <!-- initializr:begin -->\r\nA\n<!-- initializr:end -->", found: true},
		{name: "no markers", path: "CLAUDE.md", content: "# Rules\n", found: false},
		{name: "no end", path: "CLAUDE.md", content: "<!-- initializr:begin -->\n# Rules\n", found: false},
		{name: "end before begin", path: "CLAUDE.md", content: "<!-- initializr:end -->\n<!-- initializr:begin -->\n", found: false},
		{name: "two begins", path: "CLAUDE.md", content: "<!-- initializr:begin -->\n<!-- initializr:begin -->\n<!-- initializr:end -->\n", found: false},
		{name: "marker inside a line", path: "CLAUDE.md", content: "text <!-- initializr:begin -->\n<!-- initializr:end -->\n", found: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			block, found := entity.GeneratedFile{Path: c.path, Content: []byte(c.content)}.ManagedContent()
			if found != c.found || string(block) != c.block {
				t.Fatalf("ManagedContent() = %q, %v, want %q, %v", block, found, c.block, c.found)
			}
		})
	}
}

func TestGeneratedFileChecksumCoversTheBlock(t *testing.T) {
	sum := sha256.Sum256([]byte("<!-- initializr:begin -->\n# Rules\n<!-- initializr:end -->\n"))
	checksum, found := entity.GeneratedFile{Path: "CLAUDE.md", Content: []byte(claudeContent)}.Checksum()
	if !found || checksum != hex.EncodeToString(sum[:]) {
		t.Fatalf("Checksum() = %q, %v, want the block's sha256", checksum, found)
	}
	if _, found := (entity.GeneratedFile{Path: "CLAUDE.md", Content: []byte("# Rules\n")}).Checksum(); found {
		t.Fatal("Checksum() without markers must report not found")
	}
}

func TestGeneratedFileWithManagedContentOf(t *testing.T) {
	cases := []struct {
		name     string
		path     string
		current  string
		rendered string
		want     string
	}{
		{name: "regular file takes the rendering", path: "x.md", current: "old\n", rendered: "new\n", want: "new\n"},
		{name: "claude keeps the outside text", path: "CLAUDE.md", current: "Top\n<!-- initializr:begin -->\nold\n<!-- initializr:end -->\nBottom\n", rendered: "<!-- initializr:begin -->\nnew\n<!-- initializr:end -->\nTemplate tail\n", want: "Top\n<!-- initializr:begin -->\nnew\n<!-- initializr:end -->\nBottom\n"},
		{name: "claude without markers takes the rendering", path: "CLAUDE.md", current: "old\n", rendered: claudeContent, want: claudeContent},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			current := entity.GeneratedFile{Path: c.path, Content: []byte(c.current)}
			got := current.WithManagedContentOf(entity.GeneratedFile{Path: c.path, Content: []byte(c.rendered)})
			if got.Path != c.path || string(got.Content) != c.want {
				t.Fatalf("WithManagedContentOf() = %q, want %q", got.Content, c.want)
			}
		})
	}
}

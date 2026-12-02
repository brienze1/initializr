package domain_test

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"testing"

	"github.com/brienze1/initializr/internal/domain/entity"
)

func checksumOf(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func file(path, content string) entity.GeneratedFile {
	return entity.GeneratedFile{Path: path, Content: []byte(content)}
}

type planCase struct {
	name      string
	rendered  []entity.GeneratedFile
	disk      []entity.GeneratedFile
	recorded  map[string]string
	created   []string
	updated   []string
	removed   []string
	conflicts []string
	skipped   []string
	force     bool
}

func TestUpgradePlanClassification(t *testing.T) {
	for _, c := range planCases() {
		t.Run(c.name, func(t *testing.T) {
			recorded := entity.Manifest{Version: "0.1.0", Checksums: c.recorded}
			request := entity.UpgradeRequest{TargetDir: ".", Force: c.force}
			snapshot := entity.ProjectSnapshot{Path: "/repo", Files: c.disk}
			plan := entity.NewUpgradePlan(request, recorded, entity.GenerationRequest{Language: "go"}, c.rendered, snapshot, "0.2.0")
			assertPaths(t, "created", plan.Created, c.created)
			assertPaths(t, "updated", plan.Updated, c.updated)
			assertPaths(t, "removed", plan.Removed, c.removed)
			assertPaths(t, "conflicts", plan.Conflicts, c.conflicts)
			skipped := []string{}
			for _, skip := range plan.Skipped {
				skipped = append(skipped, skip.Path)
			}
			assertPaths(t, "skipped", skipped, c.skipped)
			if plan.HasConflicts() != (len(c.conflicts) > 0 && !c.force) {
				t.Fatalf("HasConflicts() = %v", plan.HasConflicts())
			}
		})
	}
}

func planCases() []planCase {
	const skill = ".claude/skills/a.md"
	return []planCase{
		{name: "missing on disk is created", rendered: []entity.GeneratedFile{file(skill, "new")}, created: []string{skill}},
		{name: "equal to the rendering is unchanged", rendered: []entity.GeneratedFile{file(skill, "new")}, disk: []entity.GeneratedFile{file(skill, "new")}, recorded: map[string]string{skill: checksumOf("other")}},
		{name: "untouched since recorded is updated", rendered: []entity.GeneratedFile{file(skill, "new")}, disk: []entity.GeneratedFile{file(skill, "old")}, recorded: map[string]string{skill: checksumOf("old")}, updated: []string{skill}},
		{name: "modified is a conflict", rendered: []entity.GeneratedFile{file(skill, "new")}, disk: []entity.GeneratedFile{file(skill, "edited")}, recorded: map[string]string{skill: checksumOf("old")}, conflicts: []string{skill}},
		{name: "modified with force is updated", rendered: []entity.GeneratedFile{file(skill, "new")}, disk: []entity.GeneratedFile{file(skill, "edited")}, recorded: map[string]string{skill: checksumOf("old")}, conflicts: []string{skill}, updated: []string{skill}, force: true},
		{name: "unmanaged at a managed path is a conflict", rendered: []entity.GeneratedFile{file(skill, "new")}, disk: []entity.GeneratedFile{file(skill, "mine")}, conflicts: []string{skill}},
		{name: "retired untouched is removed", disk: []entity.GeneratedFile{file(skill, "old")}, recorded: map[string]string{skill: checksumOf("old")}, removed: []string{skill}},
		{name: "retired modified is a conflict", disk: []entity.GeneratedFile{file(skill, "edited")}, recorded: map[string]string{skill: checksumOf("old")}, conflicts: []string{skill}},
		{name: "retired modified with force is removed", disk: []entity.GeneratedFile{file(skill, "edited")}, recorded: map[string]string{skill: checksumOf("old")}, conflicts: []string{skill}, removed: []string{skill}, force: true},
		{name: "retired already deleted is dropped", recorded: map[string]string{skill: checksumOf("old")}},
		{name: "tampered keys are ignored", disk: []entity.GeneratedFile{file("go.mod", "m"), file("../x", "m")}, recorded: map[string]string{"go.mod": checksumOf("m"), "../x": checksumOf("m"), ".claude/skills/../../go.mod": checksumOf("m")}},
		{name: "claude without markers is skipped even with force", rendered: []entity.GeneratedFile{file("CLAUDE.md", claudeContent)}, disk: []entity.GeneratedFile{file("CLAUDE.md", "# mine\n")}, skipped: []string{"CLAUDE.md"}, force: true},
		{name: "claude outside text is not a change", rendered: []entity.GeneratedFile{file("CLAUDE.md", claudeContent)}, disk: []entity.GeneratedFile{file("CLAUDE.md", claudeContent+"mine\n")}},
	}
}

func TestUpgradePlanNextManifestAndWrites(t *testing.T) {
	const skill = ".claude/skills/a.md"
	recorded := entity.Manifest{Version: "0.1.0", Checksums: map[string]string{"CLAUDE.md": "kept", skill: checksumOf("old"), "go.mod": "x"}}
	rendered := []entity.GeneratedFile{file("CLAUDE.md", claudeContent), file(skill, "new"), file("go.mod", "module x")}
	snapshot := entity.ProjectSnapshot{Path: "/repo", Files: []entity.GeneratedFile{file("CLAUDE.md", "# mine\n"), file(skill, "old"), file(entity.ManifestPath, "{}")}}
	plan := entity.NewUpgradePlan(entity.UpgradeRequest{TargetDir: "."}, recorded, entity.GenerationRequest{Language: "go"}, rendered, snapshot, "0.2.0")
	if plan.Next.Version != "0.2.0" || plan.Next.Checksums["CLAUDE.md"] != "kept" || plan.Next.Checksums[skill] != checksumOf("new") {
		t.Fatalf("next manifest = %+v", plan.Next)
	}
	if _, found := plan.Next.Checksums["go.mod"]; found {
		t.Fatal("next manifest must not record go.mod")
	}
	writes := plan.Writes(file(entity.ManifestPath, "{\"v\":2}"))
	if len(writes) != 2 || writes[0].Path != skill || writes[1].Path != entity.ManifestPath {
		t.Fatalf("writes = %v, want the skill then the manifest last", writes)
	}
	if unchanged := plan.Writes(file(entity.ManifestPath, "{}")); len(unchanged) != 1 {
		t.Fatalf("an identical manifest must not be written, got %v", unchanged)
	}
	result := plan.ResultFor(file(entity.ManifestPath, "{\"v\":2}"))
	assertPaths(t, "result updated", result.Updated, []string{skill, entity.ManifestPath})
	if result.FromVersion != "0.1.0" || result.ToVersion != "0.2.0" || result.TargetDir != "/repo" || result.IsUpToDate() {
		t.Fatalf("result = %+v", result)
	}
}

func assertPaths(t *testing.T, name string, got, want []string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s = %v, want %v", name, got, want)
	}
}

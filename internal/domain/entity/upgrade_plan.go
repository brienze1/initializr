package entity

import (
	"bytes"
	"maps"
	"slices"
)

const missingMarkersReason = "no initializr:begin/initializr:end markers; add them around the generated rules to let upgrade manage this file"

type UpgradePlan struct {
	Snapshot  ProjectSnapshot
	Recorded  Manifest
	Next      Manifest
	Files     []GeneratedFile
	Created   []string
	Updated   []string
	Removed   []string
	Conflicts []string
	Skipped   []SkippedFile
	Request   UpgradeRequest
}

func NewUpgradePlan(request UpgradeRequest, recorded Manifest, generation GenerationRequest, rendered []GeneratedFile, snapshot ProjectSnapshot, version string) UpgradePlan {
	plan := UpgradePlan{
		Request:   request,
		Recorded:  recorded,
		Next:      NewManifest(version, generation, rendered),
		Snapshot:  snapshot,
		Files:     []GeneratedFile{},
		Created:   []string{},
		Updated:   []string{},
		Removed:   []string{},
		Conflicts: []string{},
		Skipped:   []SkippedFile{},
	}
	managed := managedFiles(rendered)
	for _, path := range plan.paths(managed) {
		current, onDisk := snapshot.Find(path)
		if file, isRendered := managed[path]; isRendered {
			plan.classifyRendered(file, current, onDisk)
		} else if onDisk {
			plan.classifyRetired(current)
		}
	}
	return plan
}

func (u UpgradePlan) HasConflicts() bool {
	return len(u.Conflicts) > 0 && !u.Request.Force
}

func (u UpgradePlan) Writes(manifest GeneratedFile) []GeneratedFile {
	writes := slices.Clone(u.Files)
	if u.changesManifest(manifest) {
		writes = append(writes, manifest)
	}
	return writes
}

func (u UpgradePlan) Target() TargetState {
	return u.Snapshot.TargetState()
}

func (u UpgradePlan) ResultFor(manifest GeneratedFile) UpgradeResult {
	updated := slices.Clone(u.Updated)
	if u.changesManifest(manifest) {
		updated = append(updated, ManifestPath)
		slices.Sort(updated)
	}
	return UpgradeResult{
		TargetDir:    u.Snapshot.Path,
		FromVersion:  u.Recorded.Version,
		ToVersion:    u.Next.Version,
		Language:     u.Next.Language,
		Entrypoint:   u.Next.Entrypoint,
		Integrations: slices.Clone(u.Next.Integrations),
		Options:      maps.Clone(u.Next.Options),
		Created:      slices.Clone(u.Created),
		Updated:      updated,
		Removed:      slices.Clone(u.Removed),
		Skipped:      slices.Clone(u.Skipped),
		DryRun:       u.Request.DryRun,
	}
}

func (u *UpgradePlan) classifyRendered(rendered, current GeneratedFile, onDisk bool) {
	if !onDisk {
		u.Created = append(u.Created, rendered.Path)
		u.Files = append(u.Files, rendered)
		return
	}
	currentChecksum, managed := current.Checksum()
	if !managed {
		u.Skipped = append(u.Skipped, SkippedFile{Path: current.Path, Reason: missingMarkersReason})
		recordedChecksum, recorded := u.Recorded.RecordedChecksum(current.Path)
		u.Next = u.Next.WithChecksum(current.Path, recordedChecksum, recorded)
		return
	}
	if renderedChecksum, _ := rendered.Checksum(); currentChecksum == renderedChecksum {
		return
	}
	if !u.isUntouched(current.Path, currentChecksum) {
		u.Conflicts = append(u.Conflicts, current.Path)
		if !u.Request.Force {
			return
		}
	}
	u.Updated = append(u.Updated, current.Path)
	u.Files = append(u.Files, current.WithManagedContentOf(rendered))
}

func (u *UpgradePlan) classifyRetired(current GeneratedFile) {
	currentChecksum, _ := current.Checksum()
	if !u.isUntouched(current.Path, currentChecksum) {
		u.Conflicts = append(u.Conflicts, current.Path)
		if !u.Request.Force {
			return
		}
	}
	u.Removed = append(u.Removed, current.Path)
}

func (u UpgradePlan) isUntouched(path, checksum string) bool {
	recordedChecksum, recorded := u.Recorded.RecordedChecksum(path)
	return recorded && recordedChecksum == checksum
}

func (u UpgradePlan) changesManifest(manifest GeneratedFile) bool {
	current, found := u.Snapshot.Find(ManifestPath)
	return !found || !bytes.Equal(current.Content, manifest.Content)
}

func (u UpgradePlan) paths(managed map[string]GeneratedFile) []string {
	paths := u.Recorded.ManagedPaths()
	for path := range managed {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	return slices.Compact(paths)
}

func managedFiles(files []GeneratedFile) map[string]GeneratedFile {
	managed := map[string]GeneratedFile{}
	for _, file := range files {
		if file.IsManaged() {
			managed[file.Path] = file
		}
	}
	return managed
}

package persistence

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/pkg/errs"
	"github.com/brienze1/initializr/pkg/logger"
)

const (
	directoryMode fs.FileMode = 0o755
	gitDirectory              = ".git"
)

type targetPersistence struct{}

func NewTargetPersistence() adapter.TargetPersistence {
	return &targetPersistence{}
}

func (t *targetPersistence) Inspect(ctx context.Context, request entity.GenerationRequest) (entity.TargetState, error) {
	logger.Debug(ctx, "Started", request)

	absolute, err := filepath.Abs(request.TargetDir)
	if err != nil {
		return entity.TargetState{}, errs.StorageError(err, "failed to resolve target path", "INIT-04507", targetDetail("cannot be resolved"))
	}
	info, err := os.Stat(absolute)
	if errors.Is(err, fs.ErrNotExist) {
		state := entity.TargetState{Path: absolute}
		logger.Debug(ctx, "Finished", state)
		return state, nil
	}
	if err != nil {
		return entity.TargetState{}, errs.StorageError(err, "failed to inspect target path", "INIT-05507", targetDetail("cannot be inspected"))
	}
	state := entity.TargetState{Path: absolute, Exists: true, IsDirectory: info.IsDir()}
	if state.IsDirectory {
		if state.Entries, err = listFiles(absolute); err != nil {
			return entity.TargetState{}, errs.StorageError(err, "failed to read target directory", "INIT-06507", targetDetail("cannot be read"))
		}
	}

	if state.IsFile() {
		return entity.TargetState{}, errs.StorageError(errors.New(absolute), "target path is a file", "INIT-02507", targetDetail("is a file"))
	}
	if request.ConflictsWith(state) {
		return entity.TargetState{}, errs.ConflictError("target directory is not empty; use --force to generate into it", "INIT-01409", targetDetail("is not empty"))
	}

	logger.Debug(ctx, "Finished", state)
	return state, nil
}

func (t *targetPersistence) Write(ctx context.Context, target entity.TargetState, files []entity.GeneratedFile) error {
	logger.Debug(ctx, "Started", map[string]any{"target": target.Path, "files": len(files)})

	writer := &trackingWriter{root: target.Path}
	for _, file := range files {
		if err := writer.write(file, target.Contains(file.Path)); err != nil {
			writer.rollback()
			return errs.StorageError(err, "failed to write "+file.Path+"; generated files were removed", "INIT-03507", writer.details()...)
		}
	}

	logger.Debug(ctx, "Finished", map[string]any{"target": target.Path, "files": len(files)})
	return nil
}

func (t *targetPersistence) Restore(ctx context.Context, target entity.TargetState, files []entity.GeneratedFile, cause error) error {
	logger.Debug(ctx, "Started", map[string]any{"target": target.Path, "files": len(files)})

	restored := errs.WithDetails(errs.AsBaseError(cause, "INIT-43500", "unexpected failure before the rollback"), targetDetail("rolled back"))
	if !target.Exists {
		_ = os.RemoveAll(target.Path)
		logger.Debug(ctx, "Finished", map[string]any{"target": target.Path})
		return restored
	}
	directories := map[string]bool{}
	for _, file := range files {
		if target.Contains(file.Path) {
			continue
		}
		_ = os.Remove(filepath.Join(target.Path, filepath.FromSlash(file.Path)))
		for directory := path.Dir(file.Path); directory != "."; directory = path.Dir(directory) {
			directories[directory] = true
		}
	}
	if !target.IsRepository() {
		_ = os.RemoveAll(filepath.Join(target.Path, gitDirectory))
	}
	removeEmptyDirectories(target.Path, directories)

	logger.Debug(ctx, "Finished", map[string]any{"target": target.Path})
	return restored
}

func removeEmptyDirectories(root string, directories map[string]bool) {
	ordered := slices.Collect(maps.Keys(directories))
	slices.SortFunc(ordered, func(a, b string) int {
		return strings.Count(b, "/") - strings.Count(a, "/")
	})
	for _, directory := range ordered {
		_ = os.Remove(filepath.Join(root, filepath.FromSlash(directory)))
	}
}

func (t *targetPersistence) ReadFiles(ctx context.Context, dir string, paths []string) (entity.ProjectSnapshot, error) {
	logger.Debug(ctx, "Started", map[string]any{"dir": dir, "paths": len(paths)})

	absolute, err := filepath.Abs(dir)
	if err != nil {
		return entity.ProjectSnapshot{}, errs.StorageError(err, "failed to resolve target path", "INIT-24507", targetDetail("cannot be resolved"))
	}
	snapshot := entity.ProjectSnapshot{Path: absolute, Files: []entity.GeneratedFile{}}
	for _, path := range paths {
		content, err := os.ReadFile(filepath.Join(absolute, filepath.FromSlash(path)))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return entity.ProjectSnapshot{}, errs.StorageError(err, "failed to read "+path, "INIT-22507", targetDetail("cannot be read"))
		}
		snapshot.Files = append(snapshot.Files, entity.GeneratedFile{Path: path, Content: content})
	}

	logger.Debug(ctx, "Finished", map[string]any{"dir": absolute, "files": len(snapshot.Files)})
	return snapshot, nil
}

func (t *targetPersistence) Remove(ctx context.Context, target entity.TargetState, paths []string) error {
	logger.Debug(ctx, "Started", map[string]any{"target": target.Path, "paths": paths})

	for _, path := range paths {
		err := os.Remove(filepath.Join(target.Path, filepath.FromSlash(path)))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return errs.StorageError(err, "failed to remove "+path, "INIT-23507", targetDetail("cannot remove "+path))
		}
	}

	logger.Debug(ctx, "Finished", map[string]any{"target": target.Path, "paths": paths})
	return nil
}

func listFiles(root string) ([]string, error) {
	entries := []string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		entries = append(entries, filepath.ToSlash(relative))
		return nil
	})
	slices.Sort(entries)
	return entries, err
}

func targetDetail(message string) errs.ErrorDetails {
	return errs.ErrorDetails{Attribute: entity.FieldDir, Messages: []string{message}}
}

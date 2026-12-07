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
		state.Entries = []string{}
		err = filepath.WalkDir(absolute, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			relative, err := filepath.Rel(absolute, path)
			if err != nil {
				return err
			}
			state.Entries = append(state.Entries, filepath.ToSlash(relative))
			return nil
		})
		slices.Sort(state.Entries)
		if err != nil {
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
	ordered := slices.Collect(maps.Keys(directories))
	slices.SortFunc(ordered, func(a, b string) int {
		return strings.Count(b, "/") - strings.Count(a, "/")
	})
	for _, directory := range ordered {
		_ = os.Remove(filepath.Join(target.Path, filepath.FromSlash(directory)))
	}

	logger.Debug(ctx, "Finished", map[string]any{"target": target.Path})
	return restored
}

func targetDetail(message string) errs.ErrorDetails {
	return errs.ErrorDetails{Attribute: entity.FieldDir, Messages: []string{message}}
}

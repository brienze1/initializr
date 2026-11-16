package persistence

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/pkg/errs"
)

type trackingWriter struct {
	root               string
	createdFiles       []string
	createdDirectories []string
	overwritten        []string
}

func (t *trackingWriter) write(file entity.GeneratedFile, exists bool) error {
	path := filepath.Join(t.root, filepath.FromSlash(file.Path))
	if err := t.ensureDirectory(filepath.Dir(path)); err != nil {
		return err
	}
	if err := os.WriteFile(path, file.Content, file.Mode()); err != nil {
		return err
	}
	if exists {
		t.overwritten = append(t.overwritten, file.Path)
	} else {
		t.createdFiles = append(t.createdFiles, path)
	}
	return os.Chmod(path, file.Mode())
}

func (t *trackingWriter) ensureDirectory(directory string) error {
	info, err := os.Stat(directory)
	if err == nil {
		if !info.IsDir() {
			return errors.New(directory + " is not a directory")
		}
		return nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := t.ensureDirectory(filepath.Dir(directory)); err != nil {
		return err
	}
	if err := os.Mkdir(directory, directoryMode); err != nil {
		return err
	}
	t.createdDirectories = append(t.createdDirectories, directory)
	return os.Chmod(directory, directoryMode)
}

func (t *trackingWriter) rollback() {
	for _, file := range t.createdFiles {
		_ = os.Remove(file)
	}
	directories := slices.Clone(t.createdDirectories)
	slices.Reverse(directories)
	for _, directory := range directories {
		_ = os.Remove(directory)
	}
}

func (t *trackingWriter) details() []errs.ErrorDetails {
	details := []errs.ErrorDetails{{Attribute: entity.FieldDir, Messages: []string{"write failed and was rolled back"}}}
	if len(t.overwritten) > 0 {
		details = append(details, errs.ErrorDetails{Attribute: "overwritten", Messages: slices.Clone(t.overwritten)})
	}
	return details
}

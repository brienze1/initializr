package mock

import (
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

type Filesystem struct {
	base     string
	root     string
	readOnly []string
	mu       sync.RWMutex
}

var filesystemInstance *Filesystem
var filesystemOnce sync.Once

func NewFilesystem() *Filesystem {
	filesystemOnce.Do(func() {
		created, err := os.MkdirTemp("", "initializr-bdd-")
		if err != nil {
			panic("failed to create bdd temp base: " + err.Error())
		}
		base, err := filepath.EvalSymlinks(created)
		if err != nil {
			panic("failed to resolve bdd temp base: " + err.Error())
		}
		filesystemInstance = &Filesystem{base: base}
	})
	return filesystemInstance
}

func (f *Filesystem) Reset() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.restorePermissions()
	if f.root != "" {
		makeWritable(f.root)
		if err := os.RemoveAll(f.root); err != nil {
			return err
		}
	}
	root, err := os.MkdirTemp(f.base, "scenario-")
	if err != nil {
		return err
	}
	f.root = root
	return nil
}

func (f *Filesystem) Root() string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.root
}

func (f *Filesystem) WriteFile(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o644)
}

func (f *Filesystem) MakeReadOnly(dir string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		return err
	}
	f.readOnly = append(f.readOnly, dir)
	return nil
}

func (f *Filesystem) Files(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	return files, err
}

func (f *Filesystem) Cleanup() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.restorePermissions()
	makeWritable(f.base)
	_ = os.RemoveAll(f.base)
}

func (f *Filesystem) restorePermissions() {
	for _, dir := range f.readOnly {
		_ = os.Chmod(dir, 0o755)
	}
	f.readOnly = nil
}

func makeWritable(root string) {
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() {
			_ = os.Chmod(path, 0o755)
		}
		return nil
	})
}

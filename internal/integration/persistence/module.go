package persistence

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/pkg/logger"
)

const (
	tidyTimeout                = 5 * time.Minute
	moduleFileMode fs.FileMode = 0o644
)

var moduleFiles = []string{"go.mod", "go.sum"}

type modulePersistence struct{}

func NewModulePersistence() adapter.ModulePersistence {
	return &modulePersistence{}
}

func (m *modulePersistence) Tidy(ctx context.Context, target entity.TargetState) []entity.Warning {
	logger.Debug(ctx, "Started", map[string]any{"target": target.Path})

	snapshot := readModuleFiles(target.Path)
	timeoutCtx, cancel := context.WithTimeout(ctx, tidyTimeout)
	defer cancel()
	var stderr bytes.Buffer
	command := exec.CommandContext(timeoutCtx, "go", "mod", "tidy")
	command.Dir = target.Path
	command.Stderr = &stderr
	err := command.Run()
	if err == nil {
		logger.Debug(ctx, "Finished", map[string]any{"target": target.Path, "tidied": true})
		return nil
	}
	if restoreErr := writeModuleFiles(target.Path, snapshot); restoreErr != nil {
		logger.Error(ctx, restoreErr, "failed to restore the locked module files", map[string]any{"target": target.Path})
	}
	warning := entity.TidyWarning(target.Path, tidyFailureReason(timeoutCtx, err, stderr.String()))

	logger.Debug(ctx, "Finished", map[string]any{"target": target.Path, "tidied": false}, warning)
	return []entity.Warning{warning}
}

func tidyFailureReason(ctx context.Context, err error, stderr string) string {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "timed out after " + tidyTimeout.String()
	}
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	if last := strings.TrimSpace(lines[len(lines)-1]); last != "" {
		return last
	}
	return err.Error()
}

func readModuleFiles(directory string) map[string][]byte {
	snapshot := map[string][]byte{}
	for _, name := range moduleFiles {
		if content, err := os.ReadFile(filepath.Join(directory, name)); err == nil {
			snapshot[name] = content
		}
	}
	return snapshot
}

func writeModuleFiles(directory string, snapshot map[string][]byte) error {
	for name, content := range snapshot {
		if err := os.WriteFile(filepath.Join(directory, name), content, moduleFileMode); err != nil {
			return err
		}
	}
	return nil
}

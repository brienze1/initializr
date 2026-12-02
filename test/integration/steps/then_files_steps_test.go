package steps

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/cucumber/godog"
)

func registerThenFileSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^the file "([^"]*)" should exist$`, test.theFileShouldExist)
	ctx.Step(`^the path "([^"]*)" should not exist$`, test.thePathShouldNotExist)
	ctx.Step(`^the directory "([^"]*)" should exist$`, test.theDirectoryShouldExist)
	ctx.Step(`^the file "([^"]*)" should contain "([^"]*)"$`, test.theFileShouldContain)
	ctx.Step(`^the file "([^"]*)" should not contain "([^"]*)"$`, test.theFileShouldNotContain)
	ctx.Step(`^the path "([^"]*)" should have mode "([0-7]+)"$`, test.thePathShouldHaveMode)
	ctx.Step(`^the directory "([^"]*)" should contain only the files$`, test.theDirectoryShouldContainOnlyTheFiles)
	ctx.Step(`^no file under "([^"]*)" should match "([^"]*)"$`, test.noFileUnderShouldMatch)
	ctx.Step(`^the file "([^"]*)" should contain the text$`, test.theFileShouldContainTheText)
}

func (t *testUtils) theFileShouldExist(path string) error {
	info, err := os.Stat(t.path(path))
	if err != nil {
		return fmt.Errorf("file %q does not exist: %w", path, err)
	}
	if info.IsDir() {
		return fmt.Errorf("%q is a directory, expected a file", path)
	}
	return nil
}

func (t *testUtils) thePathShouldNotExist(path string) error {
	if _, err := os.Lstat(t.path(path)); err == nil {
		return fmt.Errorf("path %q exists but should not", path)
	}
	return nil
}

func (t *testUtils) theDirectoryShouldExist(path string) error {
	info, err := os.Stat(t.path(path))
	if err != nil || !info.IsDir() {
		return fmt.Errorf("directory %q does not exist", path)
	}
	return nil
}

func (t *testUtils) theFileShouldContain(path, text string) error {
	content, err := os.ReadFile(t.path(path))
	if err != nil {
		return err
	}
	if !strings.Contains(string(content), t.expand(text)) {
		return fmt.Errorf("file %q does not contain %q", path, text)
	}
	return nil
}

func (t *testUtils) theFileShouldNotContain(path, text string) error {
	content, err := os.ReadFile(t.path(path))
	if err != nil {
		return err
	}
	if strings.Contains(string(content), t.expand(text)) {
		return fmt.Errorf("file %q contains %q", path, text)
	}
	return nil
}

func (t *testUtils) thePathShouldHaveMode(path, mode string) error {
	info, err := os.Stat(t.path(path))
	if err != nil {
		return err
	}
	if actual := fmt.Sprintf("%04o", info.Mode().Perm()); actual != fmt.Sprintf("%04s", mode) {
		return fmt.Errorf("path %q has mode %s, expected %s", path, actual, mode)
	}
	return nil
}

func (t *testUtils) theDirectoryShouldContainOnlyTheFiles(dir string, expected *godog.DocString) error {
	actual, err := t.filesystem.Files(t.path(dir))
	if err != nil {
		return err
	}
	var wanted []string
	for _, line := range strings.Split(expected.Content, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			wanted = append(wanted, trimmed)
		}
	}
	slices.Sort(actual)
	slices.Sort(wanted)
	if !slices.Equal(actual, wanted) {
		return fmt.Errorf("directory %q contains %v, expected only %v", dir, actual, wanted)
	}
	return nil
}

func (t *testUtils) noFileUnderShouldMatch(dir, pattern string) error {
	expression, err := regexp.Compile(pattern)
	if err != nil {
		return err
	}
	root := t.path(dir)
	files, err := t.filesystem.Files(root)
	if err != nil {
		return err
	}
	for _, file := range files {
		content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
		if err != nil {
			return err
		}
		if expression.Match(content) {
			return fmt.Errorf("file %q matches %q", file, pattern)
		}
	}
	return nil
}

func (t *testUtils) theFileShouldContainTheText(path string, expected *godog.DocString) error {
	content, err := os.ReadFile(t.path(path))
	if err != nil {
		return err
	}
	if !strings.Contains(string(content), expected.Content) {
		return fmt.Errorf("file %q does not contain:\n%s\n--- actual ---\n%s", path, expected.Content, content)
	}
	return nil
}

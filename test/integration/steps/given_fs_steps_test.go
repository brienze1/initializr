package steps

import (
	"fmt"
	"os"
	"strings"

	"github.com/cucumber/godog"
)

func registerGivenFilesystemSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^an empty directory "([^"]*)"$`, test.anEmptyDirectory)
	ctx.Step(`^the file "([^"]*)" exists with content$`, test.theFileExistsWithContent)
	ctx.Step(`^the directory "([^"]*)" is read-only$`, test.theDirectoryIsReadOnly)
	ctx.Step(`^I copy "([^"]*)" to "([^"]*)"$`, test.iCopyTo)
	ctx.Step(`^I append "([^"]*)" to the file "([^"]*)"$`, test.iAppendToTheFile)
	ctx.Step(`^I replace in the file "([^"]*)"$`, test.iReplaceInTheFile)
	ctx.Step(`^I copy the file "([^"]*)" to "([^"]*)"$`, test.iCopyTheFileTo)
	ctx.Step(`^I delete the path "([^"]*)"$`, test.iDeleteThePath)
}

func (t *testUtils) anEmptyDirectory(dir string) error {
	return os.MkdirAll(t.path(dir), 0o755)
}

func (t *testUtils) theFileExistsWithContent(path string, content *godog.DocString) error {
	return t.filesystem.WriteFile(t.path(path), []byte(content.Content))
}

func (t *testUtils) theDirectoryIsReadOnly(dir string) error {
	return t.filesystem.MakeReadOnly(t.path(dir))
}

func (t *testUtils) iCopyTo(source, destination string) error {
	return os.CopyFS(t.path(destination), os.DirFS(t.path(source)))
}

func (t *testUtils) iAppendToTheFile(text, path string) error {
	file, err := os.OpenFile(t.path(path), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.WriteString(text)
	return err
}

func (t *testUtils) iReplaceInTheFile(path string, replacements *godog.Table) error {
	content, err := os.ReadFile(t.path(path))
	if err != nil {
		return err
	}
	text := string(content)
	for _, row := range replacements.Rows[1:] {
		from, to := t.expand(row.Cells[0].Value), t.expand(row.Cells[1].Value)
		if !strings.Contains(text, from) {
			return fmt.Errorf("file %q does not contain %q", path, from)
		}
		text = strings.ReplaceAll(text, from, to)
	}
	return os.WriteFile(t.path(path), []byte(text), 0o644)
}

func (t *testUtils) iCopyTheFileTo(source, destination string) error {
	content, err := os.ReadFile(t.path(source))
	if err != nil {
		return err
	}
	return t.filesystem.WriteFile(t.path(destination), content)
}

func (t *testUtils) iDeleteThePath(path string) error {
	if _, err := os.Lstat(t.path(path)); err != nil {
		return fmt.Errorf("path %q does not exist: %w", path, err)
	}
	return os.RemoveAll(t.path(path))
}

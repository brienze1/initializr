package steps

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/cucumber/godog"
)

func registerThenCompareSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^I save the (stdout|stderr|response) JSON field "([^"]*)" as "([^"]*)"$`, test.iSaveTheStreamJSONFieldAs)
	ctx.Step(`^the (stdout|stderr|response) JSON field "([^"]*)" should equal the saved "([^"]*)"$`, test.theStreamJSONFieldShouldEqualTheSaved)
	ctx.Step(`^I save the content of the file "([^"]*)" as "([^"]*)"$`, test.iSaveTheContentOfTheFileAs)
	ctx.Step(`^I save the sha256 of the file "([^"]*)" as "([^"]*)"$`, test.iSaveTheSha256OfTheFileAs)
	ctx.Step(`^the file "([^"]*)" should have the saved content "([^"]*)"$`, test.theFileShouldHaveTheSavedContent)
	ctx.Step(`^every match of "([^"]*)" in the file "([^"]*)" should exist under "([^"]*)"$`, test.everyMatchShouldExistUnder)
	ctx.Step(`^every match of "([^"]*)" in the file "([^"]*)" should exist under "([^"]*)" with suffix "([^"]*)"$`, test.everyMatchShouldExistUnderWithSuffix)
	ctx.Step(`^no file under "([^"]*)" has the same relative path as a file under "([^"]*)"$`, test.noFileUnderHasTheSameRelativePathAs)
	ctx.Step(`^I compare the files under "([^"]*)" with the files of the same (name|relative path) under "([^"]*)"$`, test.iCompareTheFiles)
	ctx.Step(`^the comparison should report no differences$`, test.theComparisonShouldReportNoDifferences)
	ctx.Step(`^the comparison should report a difference for "([^"]*)"$`, test.theComparisonShouldReportADifferenceFor)
}

func (t *testUtils) iSaveTheStreamJSONFieldAs(stream, field, name string) error {
	value, err := t.streamField(stream, field)
	if err != nil {
		return err
	}
	t.saved[name] = renderJSONValue(value)
	return nil
}

func (t *testUtils) theStreamJSONFieldShouldEqualTheSaved(stream, field, name string) error {
	value, err := t.streamField(stream, field)
	if err != nil {
		return err
	}
	if actual := renderJSONValue(value); actual != t.saved[name] {
		return fmt.Errorf("%s field %q is %s, saved %q is %s", stream, field, actual, name, t.saved[name])
	}
	return nil
}

func (t *testUtils) iSaveTheContentOfTheFileAs(file, name string) error {
	content, err := os.ReadFile(t.path(file))
	if err != nil {
		return err
	}
	t.saved[name] = string(content)
	return nil
}

func (t *testUtils) iSaveTheSha256OfTheFileAs(file, name string) error {
	content, err := os.ReadFile(t.path(file))
	if err != nil {
		return err
	}
	sum := sha256.Sum256(content)
	t.saved[name] = hex.EncodeToString(sum[:])
	return nil
}

func (t *testUtils) theFileShouldHaveTheSavedContent(file, name string) error {
	content, err := os.ReadFile(t.path(file))
	if err != nil {
		return err
	}
	if string(content) != t.saved[name] {
		return fmt.Errorf("file %q changed from the saved %q", file, name)
	}
	return nil
}

func (t *testUtils) everyMatchShouldExistUnder(pattern, file, dir string) error {
	return t.everyMatchShouldExistUnderWithSuffix(pattern, file, dir, "")
}

func (t *testUtils) everyMatchShouldExistUnderWithSuffix(pattern, file, dir, suffix string) error {
	expression, err := regexp.Compile(pattern)
	if err != nil {
		return err
	}
	content, err := os.ReadFile(t.path(file))
	if err != nil {
		return err
	}
	matches := expression.FindAllStringSubmatch(string(content), -1)
	if len(matches) == 0 {
		return fmt.Errorf("no match of %q in %q", pattern, file)
	}
	for _, match := range matches {
		reference := match[len(match)-1] + suffix
		if _, err := os.Stat(filepath.Join(t.path(dir), filepath.FromSlash(reference))); err != nil {
			return fmt.Errorf("%q references %q, which does not exist under %q", file, reference, dir)
		}
	}
	return nil
}

func (t *testUtils) iCompareTheFiles(source, mode, target string) error {
	sourceRoot := t.path(source)
	files, err := t.filesystem.Files(sourceRoot)
	if err != nil {
		return err
	}
	t.comparison = []string{}
	for _, file := range files {
		if strings.HasSuffix(file, ".tmpl") {
			continue
		}
		counterpart := file
		if mode == "name" {
			counterpart = path.Base(file)
		}
		expected, err := os.ReadFile(filepath.Join(sourceRoot, filepath.FromSlash(file)))
		if err != nil {
			return err
		}
		actual, err := os.ReadFile(filepath.Join(t.path(target), filepath.FromSlash(counterpart)))
		if err != nil || !bytes.Equal(expected, actual) {
			t.comparison = append(t.comparison, counterpart)
		}
	}
	if len(files) == 0 {
		return fmt.Errorf("no files under %q to compare", source)
	}
	return nil
}

func (t *testUtils) theComparisonShouldReportNoDifferences() error {
	if t.comparison == nil {
		return fmt.Errorf("no comparison has been run in this scenario")
	}
	if len(t.comparison) > 0 {
		return fmt.Errorf("files differ: %v", t.comparison)
	}
	return nil
}

func (t *testUtils) theComparisonShouldReportADifferenceFor(file string) error {
	for _, differing := range t.comparison {
		if differing == file {
			return nil
		}
	}
	return fmt.Errorf("expected a difference for %q, got %v", file, t.comparison)
}

func (t *testUtils) noFileUnderHasTheSameRelativePathAs(first, second string) error {
	files, err := t.filesystem.Files(t.path(first))
	if err != nil {
		return err
	}
	for _, file := range files {
		if _, err := os.Stat(filepath.Join(t.path(second), filepath.FromSlash(file))); err == nil {
			return fmt.Errorf("%q exists under both %q and %q", file, first, second)
		}
	}
	return nil
}

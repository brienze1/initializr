package steps

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/cucumber/godog"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

var requireLine = regexp.MustCompile(`^\s+(\S+) (v\S+)$`)

func registerThenLockfileSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^the requires in the file "([^"]*)" should (all|not all) have the highest version of their module among the files matching "([^"]*)"$`, test.theRequiresShouldHaveTheHighestVersion)
}

func (t *testUtils) theRequiresShouldHaveTheHighestVersion(path, expectation, pattern string) error {
	highest, err := t.highestVersions(pattern)
	if err != nil {
		return err
	}
	content, err := os.ReadFile(t.path(path))
	if err != nil {
		return err
	}
	mismatches := []string{}
	for _, line := range strings.Split(string(content), "\n") {
		match := requireLine.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		if locked, found := highest[match[1]]; found && locked != match[2] {
			mismatches = append(mismatches, fmt.Sprintf("%s %s (locked %s)", match[1], match[2], locked))
		}
	}
	if expectation == "all" && len(mismatches) > 0 {
		return fmt.Errorf("requires in %q differ from the highest locked version, run make templates-gomod:\n%s", path, strings.Join(mismatches, "\n"))
	}
	if expectation == "not all" && len(mismatches) == 0 {
		return fmt.Errorf("every require in %q has the highest locked version", path)
	}
	return nil
}

func (t *testUtils) highestVersions(pattern string) (map[string]string, error) {
	files, err := filepath.Glob(t.path(pattern))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no file matches %q", pattern)
	}
	slices.Sort(files)
	highest := map[string]string{}
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		parsed, err := modfile.Parse(file, content, nil)
		if err != nil {
			return nil, err
		}
		for _, require := range parsed.Require {
			if current, found := highest[require.Mod.Path]; !found || semver.Compare(require.Mod.Version, current) > 0 {
				highest[require.Mod.Path] = require.Mod.Version
			}
		}
	}
	return highest, nil
}

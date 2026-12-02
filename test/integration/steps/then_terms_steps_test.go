package steps

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/cucumber/godog"
)

type termFixture struct {
	Terms      []fixtureTerm      `json:"terms"`
	Exemptions []fixtureExemption `json:"exemptions"`
}

type fixtureTerm struct {
	expression *regexp.Regexp
	Term       string   `json:"term"`
	AllowedBy  []string `json:"allowedBy"`
}

type fixtureExemption struct {
	Path  string   `json:"path"`
	Terms []string `json:"terms"`
}

func registerThenTermSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^no file under "([^"]*)" should contain a term of the fixture "([^"]*)" not allowed by "([^"]*)"$`, test.noFileUnderShouldContainATermNotAllowedBy)
}

func (t *testUtils) noFileUnderShouldContainATermNotAllowedBy(dir, fixtureName, selection string) error {
	fixture, err := t.loadTermFixture(fixtureName)
	if err != nil {
		return err
	}
	tokens := strings.Split(selection, ",")
	root := t.path(dir)
	files, err := t.filesystem.Files(root)
	if err != nil {
		return err
	}
	var findings []string
	for _, file := range files {
		if file == "go.mod" || file == "go.sum" || strings.HasPrefix(file, ".git/") {
			continue
		}
		content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
		if err != nil {
			return err
		}
		if bytes.IndexByte(content, 0) >= 0 {
			continue
		}
		findings = append(findings, fixture.findings(file, string(content), tokens)...)
	}
	if len(findings) > 0 {
		return fmt.Errorf("%d terms not allowed by %q:\n%s", len(findings), selection, strings.Join(findings, "\n"))
	}
	return nil
}

func (t *testUtils) loadTermFixture(name string) (*termFixture, error) {
	content, err := os.ReadFile(filepath.Join(t.repo, "test", "integration", "testdata", name+".json"))
	if err != nil {
		return nil, err
	}
	var fixture termFixture
	if err := json.Unmarshal(content, &fixture); err != nil {
		return nil, fmt.Errorf("fixture %q is not valid JSON: %w", name, err)
	}
	for i := range fixture.Terms {
		fixture.Terms[i].expression = regexp.MustCompile(`\b` + regexp.QuoteMeta(fixture.Terms[i].Term) + `\b`)
	}
	return &fixture, nil
}

func (f *termFixture) findings(file, content string, tokens []string) []string {
	var findings []string
	for _, term := range f.Terms {
		if term.allowed(tokens) || f.exempt(file, term.Term) {
			continue
		}
		for number, line := range strings.Split(content, "\n") {
			if term.expression.MatchString(line) {
				findings = append(findings, fmt.Sprintf("%s:%d: %s", file, number+1, term.Term))
			}
		}
	}
	return findings
}

func (f fixtureTerm) allowed(tokens []string) bool {
	for _, token := range f.AllowedBy {
		if slices.Contains(tokens, token) {
			return true
		}
	}
	return false
}

func (f *termFixture) exempt(file, term string) bool {
	for _, exemption := range f.Exemptions {
		if matchesGlob(strings.Split(exemption.Path, "/"), strings.Split(file, "/")) &&
			(slices.Contains(exemption.Terms, term) || slices.Contains(exemption.Terms, "*")) {
			return true
		}
	}
	return false
}

func matchesGlob(pattern, segments []string) bool {
	if len(pattern) == 0 {
		return len(segments) == 0
	}
	if pattern[0] == "**" {
		for skip := 0; skip <= len(segments); skip++ {
			if matchesGlob(pattern[1:], segments[skip:]) {
				return true
			}
		}
		return false
	}
	if len(segments) == 0 {
		return false
	}
	matched, err := path.Match(pattern[0], segments[0])
	return err == nil && matched && matchesGlob(pattern[1:], segments[1:])
}

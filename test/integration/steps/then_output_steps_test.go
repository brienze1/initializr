package steps

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/cucumber/godog"
)

func registerThenOutputSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^the exit code should be (\d+)$`, test.theExitCodeShouldBe)
	ctx.Step(`^the (stdout|stderr|response) should contain "([^"]*)"$`, test.theStreamShouldContain)
	ctx.Step(`^the (stdout|stderr|response) should not contain "([^"]*)"$`, test.theStreamShouldNotContain)
	ctx.Step(`^the (stdout|stderr) should match "([^"]*)"$`, test.theStreamShouldMatch)
	ctx.Step(`^the (stdout|stderr) should not match "([^"]*)"$`, test.theStreamShouldNotMatch)
	ctx.Step(`^the (stdout|stderr) should be empty$`, test.theStreamShouldBeEmpty)
	ctx.Step(`^every line of the (stdout|stderr) should be valid JSON$`, test.everyLineOfTheStreamShouldBeValidJSON)
	ctx.Step(`^the (stdout|stderr) should contain the saved "([^"]*)"$`, test.theStreamShouldContainTheSaved)
	ctx.Step(`^the (stdout|stderr) lines should equal the saved "([^"]*)"$`, test.theStreamLinesShouldEqualTheSaved)
}

func (t *testUtils) theExitCodeShouldBe(expected int) error {
	result, err := t.requireResult()
	if err != nil {
		return err
	}
	if result.exitCode != expected {
		return fmt.Errorf("expected exit code %d, got %d\nstdout:\n%s\nstderr:\n%s", expected, result.exitCode, result.stdout, result.stderr)
	}
	return nil
}

func (t *testUtils) theStreamShouldContain(stream, text string) error {
	content, err := t.stream(stream)
	if err != nil {
		return err
	}
	if !strings.Contains(content, t.expand(text)) {
		return fmt.Errorf("%s does not contain %q:\n%s", stream, text, content)
	}
	return nil
}

func (t *testUtils) theStreamShouldNotContain(stream, text string) error {
	content, err := t.stream(stream)
	if err != nil {
		return err
	}
	if strings.Contains(content, t.expand(text)) {
		return fmt.Errorf("%s contains %q:\n%s", stream, text, content)
	}
	return nil
}

func (t *testUtils) theStreamShouldMatch(stream, pattern string) error {
	content, err := t.stream(stream)
	if err != nil {
		return err
	}
	matched, err := regexp.MatchString(pattern, content)
	if err != nil {
		return err
	}
	if !matched {
		return fmt.Errorf("%s does not match %q:\n%s", stream, pattern, content)
	}
	return nil
}

func (t *testUtils) theStreamShouldNotMatch(stream, pattern string) error {
	content, err := t.stream(stream)
	if err != nil {
		return err
	}
	matched, err := regexp.MatchString(pattern, content)
	if err != nil {
		return err
	}
	if matched {
		return fmt.Errorf("%s matches %q:\n%s", stream, pattern, content)
	}
	return nil
}

func (t *testUtils) theStreamShouldBeEmpty(stream string) error {
	content, err := t.stream(stream)
	if err != nil {
		return err
	}
	if strings.TrimSpace(content) != "" {
		return fmt.Errorf("%s is not empty:\n%s", stream, content)
	}
	return nil
}

func (t *testUtils) everyLineOfTheStreamShouldBeValidJSON(stream string) error {
	content, err := t.stream(stream)
	if err != nil {
		return err
	}
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("%s is empty", stream)
	}
	for number, line := range strings.Split(strings.TrimRight(content, "\n"), "\n") {
		if !json.Valid([]byte(line)) {
			return fmt.Errorf("%s line %d is not valid JSON: %q", stream, number+1, line)
		}
	}
	return nil
}

func (t *testUtils) theStreamShouldContainTheSaved(stream, name string) error {
	saved, found := t.saved[name]
	if !found || saved == "" {
		return fmt.Errorf("nothing saved as %q", name)
	}
	return t.theStreamShouldContain(stream, saved)
}

func (t *testUtils) theStreamLinesShouldEqualTheSaved(stream, name string) error {
	content, err := t.stream(stream)
	if err != nil {
		return err
	}
	saved, found := t.saved[name]
	if !found {
		return fmt.Errorf("nothing saved as %q", name)
	}
	var expected []string
	if err := json.Unmarshal([]byte(saved), &expected); err != nil {
		return fmt.Errorf("saved %q is not a JSON array of strings: %w", name, err)
	}
	actual := []string{}
	for _, line := range strings.Split(content, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			actual = append(actual, line)
		}
	}
	slices.Sort(actual)
	slices.Sort(expected)
	if !slices.Equal(actual, expected) {
		return fmt.Errorf("%s lines differ from the saved %q\nactual:   %v\nexpected: %v", stream, name, actual, expected)
	}
	return nil
}

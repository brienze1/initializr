package steps

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/cucumber/godog"
)

func registerThenOutputSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^the exit code should be (\d+)$`, test.theExitCodeShouldBe)
	ctx.Step(`^the (stdout|stderr) should contain "([^"]*)"$`, test.theStreamShouldContain)
	ctx.Step(`^the (stdout|stderr) should not contain "([^"]*)"$`, test.theStreamShouldNotContain)
	ctx.Step(`^the (stdout|stderr) should match "([^"]*)"$`, test.theStreamShouldMatch)
	ctx.Step(`^the (stdout|stderr) should not match "([^"]*)"$`, test.theStreamShouldNotMatch)
	ctx.Step(`^the (stdout|stderr) should be empty$`, test.theStreamShouldBeEmpty)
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

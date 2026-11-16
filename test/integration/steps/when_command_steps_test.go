package steps

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"

	"github.com/cucumber/godog"
)

func registerWhenCommandSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^I run initializr with args "([^"]*)"$`, test.iRunInitializrWithArgs)
	ctx.Step(`^I run initializr with no args$`, test.iRunInitializrWithNoArgs)
	ctx.Step(`^I run "([^"]*)" in "([^"]*)"$`, test.iRunIn)
}

func (t *testUtils) iRunInitializrWithArgs(args string) error {
	return t.runInitializr(strings.Fields(t.expand(args)))
}

func (t *testUtils) iRunInitializrWithNoArgs() error {
	return t.runInitializr(nil)
}

func (t *testUtils) runInitializr(args []string) error {
	if binaryErr != nil {
		return binaryErr
	}
	cmd := exec.Command(binaryPath, args...)
	cmd.Dir = t.filesystem.Root()
	return t.run(cmd, true)
}

func (t *testUtils) iRunIn(command, dir string) error {
	cmd := exec.Command("sh", "-c", t.expand(command))
	cmd.Dir = t.path(dir)
	return t.run(cmd, false)
}

func (t *testUtils) run(cmd *exec.Cmd, collectCoverage bool) error {
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.Env = t.environment(collectCoverage)
	err := cmd.Run()
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			return err
		}
		exitCode = exitErr.ExitCode()
	}
	t.result = &commandResult{exitCode: exitCode, stdout: stdout.String(), stderr: stderr.String()}
	return nil
}

func (t *testUtils) environment(collectCoverage bool) []string {
	var environment []string
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if name == "GOCOVERDIR" && !collectCoverage {
			continue
		}
		if _, overridden := t.env[name]; !overridden {
			environment = append(environment, entry)
		}
	}
	for name, value := range t.env {
		if value != unsetMarker {
			environment = append(environment, name+"="+value)
		}
	}
	return environment
}

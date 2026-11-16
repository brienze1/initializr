package steps

import (
	"github.com/cucumber/godog"
)

func registerGivenEnvSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^the "([^"]*)" env var is set to "([^"]*)"$`, test.theEnvVarIsSetTo)
	ctx.Step(`^the "([^"]*)" env var is unset$`, test.theEnvVarIsUnset)
}

func (t *testUtils) theEnvVarIsSetTo(name, value string) error {
	t.env[name] = t.expand(value)
	return nil
}

func (t *testUtils) theEnvVarIsUnset(name string) error {
	t.env[name] = unsetMarker
	return nil
}

const unsetMarker = "\x00unset"

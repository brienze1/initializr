package steps

import (
	"github.com/cucumber/godog"
)

func registerGivenApiSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^the "([^"]*)" env var is set to the mocked api url$`, test.theEnvVarIsSetToTheMockedApiUrl)
	ctx.Step(`^the (\d+) "([^"]*)" request to "([^"]*)" returns status (\d+) with the following response$`, test.theRequestToReturnsStatusWithTheFollowingResponse)
	ctx.Step(`^the (\d+) "([^"]*)" request to "([^"]*)" returns status (\d+)$`, test.theRequestToReturnsStatus)
}

func (t *testUtils) theEnvVarIsSetToTheMockedApiUrl(name string) error {
	t.env[name] = t.api.URL()
	return nil
}

func (t *testUtils) theRequestToReturnsStatusWithTheFollowingResponse(index int, method, path string, status int, body *godog.DocString) error {
	t.api.SetResponse(index, method, t.expand(path), status, []byte(t.expand(body.Content)))
	return nil
}

func (t *testUtils) theRequestToReturnsStatus(index int, method, path string, status int) error {
	t.api.SetResponse(index, method, t.expand(path), status, nil)
	return nil
}

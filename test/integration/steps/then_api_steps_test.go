package steps

import (
	"encoding/json"
	"fmt"

	"github.com/cucumber/godog"
)

func registerThenApiSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^the (\d+) "([^"]*)" request for "([^"]*)" headers should have the variable "([^"]*)" with value "([^"]*)"$`, test.theRequestHeadersShouldHaveTheVariableWithValue)
	ctx.Step(`^the (\d+) "([^"]*)" request for "([^"]*)" json body should have the variable "([^"]*)" with value "([^"]*)"$`, test.theRequestJSONBodyShouldHaveTheVariableWithValue)
	ctx.Step(`^the mocked api should have received (\d+) "([^"]*)" requests? to "([^"]*)"$`, test.theMockedApiShouldHaveReceivedRequestsTo)
	ctx.Step(`^the mocked api should have received (\d+) "([^"]*)" requests?$`, test.theMockedApiShouldHaveReceivedRequests)
}

func (t *testUtils) theRequestHeadersShouldHaveTheVariableWithValue(index int, method, path, name, expected string) error {
	headers, found := t.api.GetRequestHeaders(index, method, t.expand(path))
	if !found {
		return fmt.Errorf("the mocked api received no request %d for %s %s", index, method, path)
	}
	if actual, want := headers[name], t.expand(expected); actual != want {
		return fmt.Errorf("request %d for %s %s header %q is %q, expected %q", index, method, path, name, actual, want)
	}
	return nil
}

func (t *testUtils) theRequestJSONBodyShouldHaveTheVariableWithValue(index int, method, path, field, expected string) error {
	body, found := t.api.GetRequestBody(index, method, t.expand(path))
	if !found {
		return fmt.Errorf("the mocked api received no request %d for %s %s", index, method, path)
	}
	var document any
	if err := json.Unmarshal(body, &document); err != nil {
		return fmt.Errorf("request %d for %s %s body is not JSON: %w\n%s", index, method, path, err, body)
	}
	value, err := jsonPath(document, field)
	if err != nil {
		return err
	}
	if actual, want := renderJSONValue(value), t.expand(expected); actual != want {
		return fmt.Errorf("request %d for %s %s body field %q is %s, expected %s", index, method, path, field, actual, want)
	}
	return nil
}

func (t *testUtils) theMockedApiShouldHaveReceivedRequestsTo(count int, method, path string) error {
	if actual := t.api.GetCallCount(method, t.expand(path)); actual != count {
		return fmt.Errorf("the mocked api received %d %s requests to %s, expected %d", actual, method, path, count)
	}
	return nil
}

func (t *testUtils) theMockedApiShouldHaveReceivedRequests(count int, method string) error {
	if actual := t.api.GetMethodCount(method); actual != count {
		return fmt.Errorf("the mocked api received %d %s requests, expected %d", actual, method, count)
	}
	return nil
}

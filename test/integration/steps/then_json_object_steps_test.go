package steps

import (
	"fmt"

	"github.com/cucumber/godog"
)

func registerThenJSONObjectSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^the (stdout|stderr|response) JSON object "([^"]*)" should have the key "([^"]*)"$`, test.theStreamJSONObjectShouldHaveTheKey)
	ctx.Step(`^the (stdout|stderr|response) JSON object "([^"]*)" should not have the key "([^"]*)"$`, test.theStreamJSONObjectShouldNotHaveTheKey)
	ctx.Step(`^the (stdout|stderr|response) JSON object "([^"]*)" key "([^"]*)" should equal the saved "([^"]*)"$`, test.theStreamJSONObjectKeyShouldEqualTheSaved)
}

func (t *testUtils) streamObject(stream, path string) (map[string]any, error) {
	value, err := t.streamField(stream, path)
	if err != nil {
		return nil, err
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s field %q is not an object: %s", stream, path, renderJSONValue(value))
	}
	return object, nil
}

func (t *testUtils) theStreamJSONObjectShouldHaveTheKey(stream, path, key string) error {
	object, err := t.streamObject(stream, path)
	if err != nil {
		return err
	}
	if _, found := object[key]; !found {
		return fmt.Errorf("%s object %q has no key %q", stream, path, key)
	}
	return nil
}

func (t *testUtils) theStreamJSONObjectShouldNotHaveTheKey(stream, path, key string) error {
	object, err := t.streamObject(stream, path)
	if err != nil {
		return err
	}
	if _, found := object[key]; found {
		return fmt.Errorf("%s object %q has the key %q", stream, path, key)
	}
	return nil
}

func (t *testUtils) theStreamJSONObjectKeyShouldEqualTheSaved(stream, path, key, name string) error {
	object, err := t.streamObject(stream, path)
	if err != nil {
		return err
	}
	if actual := renderJSONValue(object[key]); actual != t.saved[name] {
		return fmt.Errorf("%s object %q key %q is %s, saved %q is %s", stream, path, key, actual, name, t.saved[name])
	}
	return nil
}

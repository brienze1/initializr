package steps

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/cucumber/godog"
)

func registerThenJSONSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^the (stdout|stderr|response) should be valid JSON$`, test.theStreamShouldBeValidJSON)
	ctx.Step(`^the (stdout|stderr|response) JSON field "([^"]*)" should be "([^"]*)"$`, test.theStreamJSONFieldShouldBe)
	ctx.Step(`^the (stdout|stderr|response) JSON field "([^"]*)" should exist$`, test.theStreamJSONFieldShouldExist)
	ctx.Step(`^the (stdout|stderr|response) JSON field "([^"]*)" should not exist$`, test.theStreamJSONFieldShouldNotExist)
	ctx.Step(`^the (stdout|stderr|response) JSON array "([^"]*)" should have (\d+) items$`, test.theStreamJSONArrayShouldHaveItems)
	ctx.Step(`^the (stdout|stderr|response) JSON array "([^"]*)" should contain "([^"]*)"$`, test.theStreamJSONArrayShouldContain)
	ctx.Step(`^the (stdout|stderr|response) JSON array "([^"]*)" should not contain "([^"]*)"$`, test.theStreamJSONArrayShouldNotContain)
	ctx.Step(`^the (stdout|stderr|response) JSON array "([^"]*)" should have (\d+) items where "([^"]*)" is "([^"]*)"$`, test.theStreamJSONArrayShouldHaveItemsWhere)
	ctx.Step(`^the (stdout|stderr|response) JSON field "([^"]*)" should hold the JSON of the field "([^"]*)"$`, test.theStreamJSONFieldShouldHoldTheJSONOfTheField)
	ctx.Step(`^the (stdout|stderr|response) JSON array "([^"]*)" should contain an item where "([^"]*)" is "([^"]*)" and "([^"]*)" is "([^"]*)"$`, test.theStreamJSONArrayShouldContainItemWhere)
}

func (t *testUtils) theStreamShouldBeValidJSON(stream string) error {
	_, err := t.streamJSON(stream)
	return err
}

func (t *testUtils) theStreamJSONFieldShouldBe(stream, path, expected string) error {
	value, err := t.streamField(stream, path)
	if err != nil {
		return err
	}
	if actual := renderJSONValue(value); actual != t.expand(expected) {
		return fmt.Errorf("%s field %q: expected %q, got %q", stream, path, t.expand(expected), actual)
	}
	return nil
}

func (t *testUtils) theStreamJSONFieldShouldExist(stream, path string) error {
	_, err := t.streamField(stream, path)
	return err
}

func (t *testUtils) theStreamJSONFieldShouldNotExist(stream, path string) error {
	document, err := t.streamJSON(stream)
	if err != nil {
		return err
	}
	if value, err := jsonPath(document, path); err == nil {
		return fmt.Errorf("%s field %q exists: %s", stream, path, renderJSONValue(value))
	}
	return nil
}

func (t *testUtils) theStreamJSONArrayShouldHaveItems(stream, path string, expected int) error {
	items, err := t.streamArray(stream, path)
	if err != nil {
		return err
	}
	if len(items) != expected {
		return fmt.Errorf("%s array %q: expected %d items, got %d", stream, path, expected, len(items))
	}
	return nil
}

func (t *testUtils) theStreamJSONArrayShouldContain(stream, path, expected string) error {
	items, err := t.streamArray(stream, path)
	if err != nil {
		return err
	}
	for _, item := range items {
		if renderJSONValue(item) == expected {
			return nil
		}
	}
	return fmt.Errorf("%s array %q does not contain %q: %s", stream, path, expected, renderJSONValue(items))
}

func (t *testUtils) theStreamJSONArrayShouldNotContain(stream, path, unexpected string) error {
	items, err := t.streamArray(stream, path)
	if err != nil {
		return err
	}
	for _, item := range items {
		if renderJSONValue(item) == unexpected {
			return fmt.Errorf("%s array %q contains %q", stream, path, unexpected)
		}
	}
	return nil
}

func (t *testUtils) theStreamJSONArrayShouldHaveItemsWhere(stream, path string, expected int, key, value string) error {
	items, err := t.streamArray(stream, path)
	if err != nil {
		return err
	}
	count := 0
	for _, item := range items {
		if fieldEquals(item, key, value) {
			count++
		}
	}
	if count != expected {
		return fmt.Errorf("%s array %q: expected %d items where %q is %q, got %d", stream, path, expected, key, value, count)
	}
	return nil
}

func (t *testUtils) theStreamJSONArrayShouldContainItemWhere(stream, path, key1, value1, key2, value2 string) error {
	items, err := t.streamArray(stream, path)
	if err != nil {
		return err
	}
	for _, item := range items {
		if fieldEquals(item, key1, value1) && fieldEquals(item, key2, value2) {
			return nil
		}
	}
	return fmt.Errorf("%s array %q has no item where %q is %q and %q is %q", stream, path, key1, value1, key2, value2)
}

func fieldEquals(item any, key, expected string) bool {
	value, err := jsonPath(item, key)
	return err == nil && renderJSONValue(value) == expected
}

func (t *testUtils) theStreamJSONFieldShouldHoldTheJSONOfTheField(stream, encodedPath, path string) error {
	encoded, err := t.streamField(stream, encodedPath)
	if err != nil {
		return err
	}
	text, ok := encoded.(string)
	if !ok {
		return fmt.Errorf("%s field %q is not a string: %s", stream, encodedPath, renderJSONValue(encoded))
	}
	var decoded any
	if err := json.Unmarshal([]byte(text), &decoded); err != nil {
		return fmt.Errorf("%s field %q is not JSON: %w", stream, encodedPath, err)
	}
	expected, err := t.streamField(stream, path)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(decoded, expected) {
		return fmt.Errorf("%s field %q holds %s, field %q is %s", stream, encodedPath, renderJSONValue(decoded), path, renderJSONValue(expected))
	}
	return nil
}

package steps

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

func (t *testUtils) expand(value string) string {
	value = strings.ReplaceAll(value, "{{root}}", t.filesystem.Root())
	value = strings.ReplaceAll(value, "{{repo}}", t.repo)
	for name, saved := range t.saved {
		value = strings.ReplaceAll(value, "{{saved."+name+"}}", saved)
	}
	return value
}

func (t *testUtils) path(value string) string {
	expanded := filepath.FromSlash(t.expand(value))
	if filepath.IsAbs(expanded) {
		return expanded
	}
	return filepath.Join(t.filesystem.Root(), expanded)
}

func (t *testUtils) requireResult() (*commandResult, error) {
	if t.result == nil {
		return nil, fmt.Errorf("no command has been run in this scenario")
	}
	return t.result, nil
}

func (t *testUtils) stream(name string) (string, error) {
	if name == "response" {
		if t.response == "" {
			return "", fmt.Errorf("no MCP response has been received in this scenario")
		}
		return t.response, nil
	}
	result, err := t.requireResult()
	if err != nil {
		return "", err
	}
	switch name {
	case "stdout":
		return result.stdout, nil
	case "stderr":
		return result.stderr, nil
	}
	return "", fmt.Errorf("unknown stream %q", name)
}

func (t *testUtils) streamJSON(name string) (any, error) {
	content, err := t.stream(name)
	if err != nil {
		return nil, err
	}
	var parsed any
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil, fmt.Errorf("%s is not valid JSON: %w\n%s", name, err, content)
	}
	return parsed, nil
}

func jsonPath(document any, path string) (any, error) {
	current := document
	if path == "" {
		return current, nil
	}
	for _, segment := range strings.Split(path, ".") {
		switch node := current.(type) {
		case map[string]any:
			next, ok := node[segment]
			if !ok {
				return nil, fmt.Errorf("field %q not found in path %q", segment, path)
			}
			current = next
		case []any:
			index, err := strconv.Atoi(segment)
			if err != nil || index < 0 || index >= len(node) {
				return nil, fmt.Errorf("index %q out of range in path %q", segment, path)
			}
			current = node[index]
		default:
			return nil, fmt.Errorf("cannot descend into %q in path %q", segment, path)
		}
	}
	return current, nil
}

func renderJSONValue(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(encoded)
}

func (t *testUtils) streamField(stream, path string) (any, error) {
	document, err := t.streamJSON(stream)
	if err != nil {
		return nil, err
	}
	return jsonPath(document, path)
}

func (t *testUtils) streamArray(stream, path string) ([]any, error) {
	value, err := t.streamField(stream, path)
	if err != nil {
		return nil, err
	}
	items, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("%s field %q is not an array: %s", stream, path, renderJSONValue(value))
	}
	return items, nil
}

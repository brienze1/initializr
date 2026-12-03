package route

import (
	"bytes"
	"encoding/json"

	"github.com/brienze1/initializr/pkg/errs"
)

const optionsField = "options"

func decodeArguments[T any](arguments json.RawMessage, inputs []Input, errorCode string) (T, error) {
	var payload T
	trimmed := bytes.TrimSpace(arguments)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return payload, nil
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(trimmed, &fields); err != nil {
		return payload, errs.BadRequestError(err.Error(), errorCode)
	}
	if err := mergeOptions(fields, inputs, errorCode); err != nil {
		return payload, err
	}
	merged, err := json.Marshal(fields)
	if err != nil {
		return payload, errs.BadRequestError(err.Error(), errorCode)
	}
	decoder := json.NewDecoder(bytes.NewReader(merged))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		return payload, errs.BadRequestError(err.Error(), errorCode)
	}
	return payload, nil
}

func mergeOptions(fields map[string]json.RawMessage, inputs []Input, errorCode string) error {
	options := map[string]string{}
	if raw, found := fields[optionsField]; found && !bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		if err := json.Unmarshal(raw, &options); err != nil {
			return errs.BadRequestError(err.Error(), errorCode)
		}
	}
	merged := false
	for _, input := range inputs {
		raw, found := fields[input.Name]
		if input.Option == "" || !found {
			continue
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return errs.BadRequestError(err.Error(), errorCode)
		}
		if current, chosen := options[input.Option]; chosen && current != value {
			message := "conflicts with " + optionsField + "." + input.Option
			return errs.BadRequestError(input.Name+" "+message, errorCode, errs.ErrorDetails{Attribute: input.Name, Messages: []string{message}})
		}
		options[input.Option] = value
		delete(fields, input.Name)
		merged = true
	}
	if !merged {
		return nil
	}
	encoded, err := json.Marshal(options)
	if err != nil {
		return errs.BadRequestError(err.Error(), errorCode)
	}
	fields[optionsField] = encoded
	return nil
}

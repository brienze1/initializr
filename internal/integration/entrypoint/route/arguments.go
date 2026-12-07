package route

import (
	"bytes"
	"encoding/json"

	"github.com/brienze1/initializr/pkg/errs"
)

const optionsField = "options"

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

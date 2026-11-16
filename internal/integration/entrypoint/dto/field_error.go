package dto

import "github.com/brienze1/initializr/pkg/errs"

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func NewFieldError(detail errs.ErrorDetails) FieldError {
	return FieldError{Field: detail.Attribute, Message: firstMessage(detail.Messages)}
}

func firstMessage(messages []string) string {
	if len(messages) == 0 {
		return ""
	}
	return messages[0]
}

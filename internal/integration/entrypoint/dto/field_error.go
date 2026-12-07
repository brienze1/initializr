package dto

import "github.com/brienze1/initializr/pkg/errs"

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func NewFieldError(detail errs.ErrorDetails) FieldError {
	fieldError := FieldError{Field: detail.Attribute}
	if len(detail.Messages) > 0 {
		fieldError.Message = detail.Messages[0]
	}
	return fieldError
}

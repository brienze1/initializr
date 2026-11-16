package dto

import (
	"github.com/brienze1/initializr/internal/integration/entrypoint/enums/errorclass"
	"github.com/brienze1/initializr/pkg/errs"
)

type ErrorResponse struct {
	Code    string       `json:"code"`
	Class   string       `json:"class"`
	Message string       `json:"message"`
	Field   string       `json:"field,omitempty"`
	Details []FieldError `json:"details,omitempty"`
}

func NewErrorResponse(err errs.BaseError) ErrorResponse {
	details := make([]FieldError, 0, len(err.Details()))
	for _, detail := range err.Details() {
		details = append(details, NewFieldError(detail))
	}
	field := ""
	if len(details) > 0 {
		field = details[0].Field
	}
	return ErrorResponse{
		Code:    err.Code(),
		Class:   errorclass.GetErrorClass(err.StatusCode()).String(),
		Message: err.Description(),
		Field:   field,
		Details: details,
	}
}

package errs

import (
	"errors"
	"slices"
)

type detailedError struct {
	BaseError
	errorDetails []ErrorDetails
}

// WithDetails returns a copy of err with details appended, keeping its code, status and cause.
func WithDetails(err BaseError, details ...ErrorDetails) BaseError {
	return detailedError{BaseError: err, errorDetails: append(slices.Clone(err.Details()), details...)}
}

func (d detailedError) Details() []ErrorDetails { return d.errorDetails }
func (d detailedError) Unwrap() error           { return d.BaseError }

// AsBaseError returns the BaseError inside err, or wraps err as an InternalServerError with code and description.
func AsBaseError(err error, code, description string) BaseError {
	var baseErr BaseError
	if errors.As(err, &baseErr) {
		return baseErr
	}
	return InternalServerError(err, code, description)
}

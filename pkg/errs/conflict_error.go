package errs

import "net/http"

type conflictError struct {
	description  string
	code         string
	errorDetails []ErrorDetails
}

func ConflictError(description, code string, details ...ErrorDetails) BaseError {
	return conflictError{description: description, code: code, errorDetails: details}
}

func (c conflictError) Error() string           { return "conflict: " + c.description }
func (c conflictError) Description() string     { return c.description }
func (c conflictError) StatusCode() int         { return http.StatusConflict }
func (c conflictError) Code() string            { return c.code }
func (c conflictError) Details() []ErrorDetails { return c.errorDetails }

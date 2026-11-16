package errs

import "net/http"

type badRequestError struct {
	description  string
	code         string
	errorDetails []ErrorDetails
}

func BadRequestError(description, code string, details ...ErrorDetails) BaseError {
	return badRequestError{description: description, code: code, errorDetails: details}
}

func (b badRequestError) Error() string           { return "bad request: " + b.description }
func (b badRequestError) Description() string     { return b.description }
func (b badRequestError) StatusCode() int         { return http.StatusBadRequest }
func (b badRequestError) Code() string            { return b.code }
func (b badRequestError) Details() []ErrorDetails { return b.errorDetails }

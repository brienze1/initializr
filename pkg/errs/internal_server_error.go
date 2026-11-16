package errs

import "net/http"

type internalServerError struct {
	err         error
	description string
	code        string
}

func InternalServerError(err error, code, description string) BaseError {
	return internalServerError{err: err, description: description, code: code}
}

func (i internalServerError) Error() string           { return i.description + ": " + i.err.Error() }
func (i internalServerError) Description() string     { return i.description }
func (i internalServerError) StatusCode() int         { return http.StatusInternalServerError }
func (i internalServerError) Code() string            { return i.code }
func (i internalServerError) Details() []ErrorDetails { return nil }
func (i internalServerError) Unwrap() error           { return i.err }

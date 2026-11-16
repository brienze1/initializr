package errs

import "net/http"

type storageError struct {
	err          error
	description  string
	code         string
	errorDetails []ErrorDetails
}

func StorageError(err error, description, code string, details ...ErrorDetails) BaseError {
	return storageError{err: err, description: description, code: code, errorDetails: details}
}

func (s storageError) Error() string           { return s.description + ": " + s.err.Error() }
func (s storageError) Description() string     { return s.description }
func (s storageError) StatusCode() int         { return http.StatusInsufficientStorage }
func (s storageError) Code() string            { return s.code }
func (s storageError) Details() []ErrorDetails { return s.errorDetails }
func (s storageError) Unwrap() error           { return s.err }

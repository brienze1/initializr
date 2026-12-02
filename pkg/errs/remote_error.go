package errs

import "net/http"

type remoteError struct {
	err          error
	description  string
	code         string
	errorDetails []ErrorDetails
}

// RemoteError reports a failed call to a remote service (GitHub, git remote) with status 502.
func RemoteError(err error, description, code string, details ...ErrorDetails) BaseError {
	return remoteError{err: err, description: description, code: code, errorDetails: details}
}

func (r remoteError) Error() string           { return r.description + ": " + r.err.Error() }
func (r remoteError) Description() string     { return r.description }
func (r remoteError) StatusCode() int         { return http.StatusBadGateway }
func (r remoteError) Code() string            { return r.code }
func (r remoteError) Details() []ErrorDetails { return r.errorDetails }
func (r remoteError) Unwrap() error           { return r.err }

package errs

import "net/http"

type panicError struct {
	message string
}

func PanicError(message string) BaseError {
	return panicError{message: message}
}

func (p panicError) Error() string           { return p.message }
func (p panicError) Description() string     { return "unexpected failure: " + p.message }
func (p panicError) StatusCode() int         { return http.StatusInternalServerError }
func (p panicError) Code() string            { return "PNC-00500" }
func (p panicError) Details() []ErrorDetails { return nil }

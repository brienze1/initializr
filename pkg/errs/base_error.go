package errs

type BaseError interface {
	Code() string
	Error() string
	Description() string
	StatusCode() int
	Details() []ErrorDetails
}

type ErrorDetails struct {
	Attribute string
	Messages  []string
}

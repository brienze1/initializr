package errorclass

import (
	"net/http"

	"github.com/brienze1/initializr/internal/integration/entrypoint/enums"
)

const (
	InvalidInput   enums.ErrorClass = "invalid_input"
	TargetConflict enums.ErrorClass = "target_conflict"
	Filesystem     enums.ErrorClass = "filesystem"
	Remote         enums.ErrorClass = "remote"
	Internal       enums.ErrorClass = "internal"
)

func GetErrorClass(statusCode int) enums.ErrorClass {
	switch statusCode {
	case http.StatusBadRequest:
		return InvalidInput
	case http.StatusConflict:
		return TargetConflict
	case http.StatusInsufficientStorage:
		return Filesystem
	case http.StatusBadGateway:
		return Remote
	default:
		return Internal
	}
}

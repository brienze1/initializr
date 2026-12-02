package cli

import (
	"github.com/brienze1/initializr/internal/integration/entrypoint/enums"
	"github.com/brienze1/initializr/internal/integration/entrypoint/enums/errorclass"
)

const exitSuccess = 0

func exitCodeFor(class enums.ErrorClass) int {
	switch class {
	case errorclass.InvalidInput:
		return 2
	case errorclass.TargetConflict:
		return 3
	case errorclass.Filesystem:
		return 4
	case errorclass.Remote:
		return 5
	default:
		return 1
	}
}

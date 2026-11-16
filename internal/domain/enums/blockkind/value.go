package blockkind

import (
	"strings"

	"github.com/brienze1/initializr/internal/domain/enums"
)

const (
	Entrypoint  enums.BlockKind = "entrypoint"
	Integration enums.BlockKind = "integration"
	Unknown     enums.BlockKind = "unknown"
)

func GetBlockKind(s string) enums.BlockKind {
	switch strings.ToLower(s) {
	case "entrypoint":
		return Entrypoint
	case "integration":
		return Integration
	default:
		return Unknown
	}
}

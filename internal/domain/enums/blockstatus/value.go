package blockstatus

import (
	"strings"

	"github.com/brienze1/initializr/internal/domain/enums"
)

const (
	Available enums.BlockStatus = "available"
	Planned   enums.BlockStatus = "planned"
	Unknown   enums.BlockStatus = "unknown"
)

func GetBlockStatus(s string) enums.BlockStatus {
	switch strings.ToLower(s) {
	case "available":
		return Available
	case "planned":
		return Planned
	default:
		return Unknown
	}
}

package visibility

import (
	"strings"

	"github.com/brienze1/initializr/internal/domain/enums"
)

const (
	Private enums.Visibility = "private"
	Public  enums.Visibility = "public"
	Unknown enums.Visibility = "unknown"
)

func GetVisibility(s string) enums.Visibility {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "private":
		return Private
	case "public":
		return Public
	default:
		return Unknown
	}
}

package route

import (
	"context"
	"encoding/json"

	"github.com/brienze1/initializr/internal/integration/entrypoint/enums"
)

type CommandHandler func(ctx context.Context, arguments json.RawMessage) (any, error)

type Input struct {
	Name       string
	Flag       string
	Positional bool
	Option     string
	Kind       enums.InputKind
	Help       string
	AgentNote  string
}

type Command struct {
	Name             string
	Description      string
	AgentNote        string
	ReadOnly         bool
	Inputs           []Input
	PayloadErrorCode string
	Handle           CommandHandler
}

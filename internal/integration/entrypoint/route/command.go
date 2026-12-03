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
	Option     string
	Kind       enums.InputKind
	Help       string
	AgentNote  string
	Positional bool
}

type Command struct {
	Handle      CommandHandler
	Name        string
	Description string
	AgentNote   string
	Inputs      []Input
	ReadOnly    bool
}

package route

import (
	"context"
	"encoding/json"

	"github.com/brienze1/initializr/internal/integration/adapter"
)

func Catalog(controller adapter.CatalogController) Command {
	return Command{
		Name:        "catalog",
		Description: "List the languages, blocks and block options that can be generated",
		AgentNote:   "Same result as `initializr catalog -o json`",
		ReadOnly:    true,
		Handle: func(ctx context.Context, _ json.RawMessage) (any, error) {
			return controller.Handle(ctx)
		},
	}
}

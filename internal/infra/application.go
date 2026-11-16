package application

import (
	"context"
	"io"

	"github.com/brienze1/initializr/internal/infra/server/cli"
)

func Run(args []string, stdout, stderr io.Writer) int {
	return cli.NewRootCommand(stdout, stderr).Execute(context.Background(), args)
}

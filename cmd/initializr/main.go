package main

import (
	"os"

	application "github.com/brienze1/initializr/internal/infra"
)

func main() {
	os.Exit(application.Run(os.Args[1:], os.Stdout, os.Stderr))
}

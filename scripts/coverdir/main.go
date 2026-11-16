package main

import (
	"flag"
	"log"
	"os"
)

func main() {
	reset := flag.String("reset", "", "directory to empty and recreate")
	flag.Parse()
	if *reset == "" {
		log.Fatal("usage: coverdir -reset <dir>")
	}
	if err := os.RemoveAll(*reset); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(*reset, 0o755); err != nil {
		log.Fatal(err)
	}
}

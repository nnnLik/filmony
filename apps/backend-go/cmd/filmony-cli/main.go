package main

import (
	"os"

	"github.com/filmony/filmony/backend-go/cmd/filmony-cli/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

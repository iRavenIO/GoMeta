package main

import (
	"os"

	"github.com/iRavenIO/GoMeta/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

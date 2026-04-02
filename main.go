package main

import (
	"os"

	"github.com/Sriram-PR/ccm/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

package main

import (
	"fmt"
	"os"

	"github.com/khalt00/golang-shortener/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

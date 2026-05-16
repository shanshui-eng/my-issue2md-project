package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintf(os.Stderr, "issue2md: use 'go build ./cmd/issue2md/' or 'make build' to build\n")
	os.Exit(1)
}

package main

import (
	"fmt"
	"os"

	"github.com/Jacobo0312/shellport/internal/mcp"
)

func main() {
	if err := mcp.Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

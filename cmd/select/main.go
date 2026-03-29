package main

import (
	"fmt"
	"os"

	"github.com/Jacobo0312/shellport/internal/tui"
)

func main() {
	if err := tui.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

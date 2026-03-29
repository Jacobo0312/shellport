package main

import (
	"fmt"
	"os"

	"github.com/Jacobo0312/shellport/internal/session"
)

func main() {
	if err := session.Run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

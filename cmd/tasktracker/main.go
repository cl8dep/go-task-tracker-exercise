package main

import (
	"flag"
	"fmt"
	"os"

	"tasktracker/internal/app"
)

func main() {
	flag.Parse()

	// Run the App
	if err := app.Run(flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

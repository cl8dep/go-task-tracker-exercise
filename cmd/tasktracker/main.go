package main

import (
	"flag"
	"fmt"
	"os"

	"tasktracker/internal/app"
	"tasktracker/internal/config"
)

func main() {
	verbose := flag.Bool("verbose", false, "enable verbose output")
	flag.Parse()

	// Convert to internal config
	cfg := config.New()
	cfg.Verbose = *verbose

	// Run the App
	if err := app.Run(cfg, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

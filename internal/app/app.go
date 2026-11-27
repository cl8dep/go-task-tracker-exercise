// Package app contains the core logic of the task tracker.
package app

import (
	"fmt"

	"tasktracker/internal/config"
)

// Run starts the application with the given configuration.
func Run(cfg *config.Config, args []string) error {
	if cfg.Verbose {
		fmt.Println("verbose mode enabled")
	}

	fmt.Println("task tracker running with args:", args)
	return nil
}

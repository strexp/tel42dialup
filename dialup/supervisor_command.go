package main

import (
	"fmt"
	"os"

	"tel42dialup/internal/supervisor"
)

func runSupervisor() {
	if err := supervisor.Run(commandConfigPath()); err != nil {
		fmt.Fprintf(os.Stderr, "Supervisor error: %v\n", err)
		os.Exit(1)
	}
}

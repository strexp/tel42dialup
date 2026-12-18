package main

import (
	"fmt"
	"os"

	"tel42dialup/internal/config"
)

func runConfigCheck() {
	cfg, err := config.LoadConfig(commandConfigPath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		os.Exit(1)
	}

	if len(cfg.Instances) == 0 {
		fmt.Println("Warning: no instances configured")
		return
	}
	fmt.Printf("Configuration valid: %d instance(s) found\n", len(cfg.Instances))
	for i, inst := range cfg.Instances {
		fmt.Printf("  [%d] %s: SIP=%s, port=%d, device=%s\n",
			i, inst.Name, inst.SIPLogin, inst.SIPPort, config.ModemDevice(i))
	}
}

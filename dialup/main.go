package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "agetty":
		runAgetty()
	case "config-check":
		runConfigCheck()
	case "supervisor":
		runSupervisor()
	case "help", "-h", "--help":
		printUsage()
	default:
		printUsage()
		os.Exit(2)
	}
}

func runConfigCheck() {
	configPath := defaultConfigPath
	if len(os.Args) >= 3 {
		configPath = os.Args[2]
	}

	config, err := LoadConfig(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		os.Exit(1)
	}

	if len(config.Instances) == 0 {
		fmt.Println("Warning: no instances configured")
	} else {
		fmt.Printf("Configuration valid: %d instance(s) found\n", len(config.Instances))
		for i, inst := range config.Instances {
			fmt.Printf("  [%d] %s: SIP=%s, port=%d, device=%s\n",
				i, inst.Name, inst.SIPLogin, inst.SIPPort, modemDevice(i))
		}
	}
}

func printUsage() {
	fmt.Println("usage: dialup [agetty|config-check|supervisor]")
	fmt.Println("  agetty               wait for /dev/ttyDM<n> and launch agetty (requires INSTANCE_NAME or INSTANCE_INDEX)")
	fmt.Println("  config-check [path]  validate the configuration file")
	fmt.Println("  supervisor [path]    manage dmodemd and agetty processes")
}

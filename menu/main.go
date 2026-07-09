package main

import (
	"fmt"
	"os"
)

func main() {
	switch {
	case len(os.Args) >= 2 && os.Args[1] == "agetty":
		runAgetty()
	case len(os.Args) >= 2 && os.Args[1] == "config-check":
		runConfigCheck()
	case len(os.Args) >= 2 && os.Args[1] == "supervisor":
		runSupervisor()
	case len(os.Args) >= 2 && (os.Args[1] == "help" || os.Args[1] == "-h" || os.Args[1] == "--help"):
		printUsage()
	default:
		runMenu()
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
			fmt.Printf("  [%d] %s: SIP=%s, IPv6=%v\n", i, inst.Name, inst.SIPLogin, inst.PJSIPIPv6)
		}
	}
}

func printUsage() {
	fmt.Println("usage: dialup [menu|agetty|config-check|supervisor]")
	fmt.Println("  menu                 interactive dialup menu (default)")
	fmt.Println("  agetty               launch agetty (requires INSTANCE_NAME or INSTANCE_INDEX env)")
	fmt.Println("  config-check [path]  validate the configuration file")
	fmt.Println("  supervisor [path]    run as supervisor to manage slmodemd and agetty processes")
}

package main

import (
	"fmt"
	"os"
)

const defaultConfigPath = "/etc/tel42dialup/config.json"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "line":
		runLine()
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

func commandConfigPath() string {
	if len(os.Args) >= 3 {
		return os.Args[2]
	}
	return defaultConfigPath
}

func printUsage() {
	fmt.Println("usage: dialup [line|config-check|supervisor]")
	fmt.Println("  line                 manage /dev/ttyDM<n> and run the login program per call (requires INSTANCE_NAME or INSTANCE_INDEX)")
	fmt.Println("  config-check [path]  validate the configuration file")
	fmt.Println("  supervisor [path]    manage dmodemd and line processes")
}

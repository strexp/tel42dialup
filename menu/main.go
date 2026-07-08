package main

import (
	"fmt"
	"os"
)

func main() {
	switch {
	case len(os.Args) >= 2 && os.Args[1] == "agetty":
		runAgetty()
	case len(os.Args) >= 2 && (os.Args[1] == "help" || os.Args[1] == "-h" || os.Args[1] == "--help"):
		printUsage()
	default:
		runMenu()
	}
}

func printUsage() {
	fmt.Println("usage: dialup [menu|agetty]")
	fmt.Println("  menu    interactive dialup menu (default)")
	fmt.Println("  agetty  launch agetty using MODEM_INIT_STRING env")
}

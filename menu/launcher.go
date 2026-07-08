package main

import (
	"fmt"
	"os"
	"syscall"
)

func runAgetty() {
	initStr := os.Getenv("MODEM_INIT_STRING")
	if initStr == "" {
		initStr = "ATE0\\12AT+MS=23,1\\12ATA\\12"
	}
	program := os.Getenv("AGETTY_PROGRAM")
	if program == "" {
		program = "/usr/local/bin/dialup"
	}
	argv := []string{
		"agetty",
		"-n", "-p",
		"-l", program,
		"-w", "-m",
		"--noissue",
		"--local-line",
		"--init-string", initStr,
		"modem",
	}
	if err := syscall.Exec("/usr/local/bin/agetty", argv, os.Environ()); err != nil {
		fmt.Fprintln(os.Stderr, "exec agetty:", err)
		os.Exit(1)
	}
}

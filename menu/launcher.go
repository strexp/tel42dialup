package main

import (
	"fmt"
	"os"
	"strconv"
	"syscall"
)

const defaultConfigPath = "/etc/tel42dialup/config.json"

func runAgetty() {
	// Determine which instance to run
	instanceName := os.Getenv("INSTANCE_NAME")
	instanceIndexStr := os.Getenv("INSTANCE_INDEX")

	config, err := LoadConfig(defaultConfigPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	var instance *InstanceConfig
	var index int

	if instanceName != "" {
		instance = config.GetInstance(instanceName)
		if instance == nil {
			fmt.Fprintf(os.Stderr, "Instance not found: %s\n", instanceName)
			os.Exit(1)
		}
		// Find index
		for i, inst := range config.Instances {
			if inst.Name == instanceName {
				index = i
				break
			}
		}
	} else if instanceIndexStr != "" {
		idx, err := strconv.Atoi(instanceIndexStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid instance index: %s\n", instanceIndexStr)
			os.Exit(1)
		}
		instance = config.GetInstanceByIndex(idx)
		if instance == nil {
			fmt.Fprintf(os.Stderr, "Instance index out of range: %d\n", idx)
			os.Exit(1)
		}
		index = idx
	} else {
		fmt.Fprintln(os.Stderr, "INSTANCE_NAME or INSTANCE_INDEX environment variable required")
		os.Exit(1)
	}

	runAgettyWithInstance(instance, index)
}

func runAgettyWithInstance(instance *InstanceConfig, index int) {
	// Use indexed modem device
	modemDevice := fmt.Sprintf("/dev/modem%d", index)

	argv := []string{
		"agetty",
		"-n", "-p",
		"-l", instance.AGETTYProgram,
		"-w", "-m",
		"--noissue",
		"--local-line",
		"--init-string", instance.ModemInitString,
		modemDevice,
	}

	// Pass through current environment (which already contains SIP_LOGIN and PJSIP_IPV6 from supervisor)
	if err := syscall.Exec(agettyPath, argv, os.Environ()); err != nil {
		fmt.Fprintln(os.Stderr, "exec agetty:", err)
		os.Exit(1)
	}
}

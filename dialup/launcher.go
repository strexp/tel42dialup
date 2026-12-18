package main

import (
	"fmt"
	"os"
	"strconv"
	"syscall"
	"time"
)

const (
	defaultConfigPath  = "/etc/tel42dialup/config.json"
	agettyPath         = "/usr/local/bin/agetty"
	modemDeviceTimeout = 30 * time.Second
)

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
	// D-Modem creates /dev/ttyDM<index>. dmodemd may still be starting,
	// so wait for it instead of relying on a fixed sleep.
	device := modemDevice(index)
	if err := waitForDevice(device, modemDeviceTimeout); err != nil {
		fmt.Fprintf(os.Stderr, "Cannot open modem device: %v\n", err)
		os.Exit(1)
	}

	argv := agettyArgv(instance, index)

	// Pass through the environment that the supervisor prepared for it.
	if err := syscall.Exec(agettyPath, argv, os.Environ()); err != nil {
		fmt.Fprintln(os.Stderr, "exec agetty:", err)
		os.Exit(1)
	}
}

func agettyArgv(instance *InstanceConfig, index int) []string {
	return []string{
		"agetty",
		"-n", "-p",
		"-l", instance.AGETTYProgram,
		"-w", "-m",
		"--noissue",
		"--local-line",
		"--init-string", instance.ModemInitString,
		modemTTYName(index),
	}
}

func waitForDevice(path string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		if _, err := os.Stat(path); err == nil {
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out waiting for %s", path)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

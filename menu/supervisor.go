package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	cmd "github.com/ShinyTrinkets/overseer"
)

const (
	slmodemdPath = "/usr/local/bin/slmodemd"
	dModemPath   = "/usr/local/bin/d-modem"
	agettyPath   = "/usr/local/bin/agetty"
)

// runSupervisor is the main entry point for supervisor mode using overseer
func runSupervisor() {
	configPath := defaultConfigPath
	if len(os.Args) >= 3 {
		configPath = os.Args[2]
	}

	config, err := LoadConfig(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	if len(config.Instances) == 0 {
		fmt.Fprintln(os.Stderr, "No instances configured")
		os.Exit(1)
	}

	fmt.Printf("Starting supervisor with %d instance(s)...\n", len(config.Instances))
	for i, inst := range config.Instances {
		fmt.Printf("  [%d] %s: SIP=%s, IPv6=%v\n", i, inst.Name, inst.SIPLogin, inst.PJSIPIPv6)
	}

	// Create overseer instance
	ovr := cmd.NewOverseer()

	// Add process for each instance
	for i, inst := range config.Instances {
		index := i // capture for closure
		instance := inst

		// Create environment for this instance
		env := os.Environ()
		env = append(env, "INSTANCE_NAME="+instance.Name)
		env = append(env, fmt.Sprintf("INSTANCE_INDEX=%d", index))
		if instance.SIPLogin != "" {
			env = append(env, "SIP_LOGIN="+instance.SIPLogin)
		}
		if instance.PJSIPIPv6 {
			env = append(env, "PJSIP_IPV6=1")
		}

		modemDevice := fmt.Sprintf("/dev/modem%d", index)

		// Add slmodemd process with options
		slmodemdID := fmt.Sprintf("slmodemd-%s", instance.Name)
		slmodemdOpts := cmd.Options{
			Group:      instance.Name,
			Env:        env,
			Buffered:   false,
			Streaming:  true,
			DelayStart: 100, // 100ms delay
			RetryTimes: 0,   // Restart forever
		}
		ovr.Add(slmodemdID, slmodemdPath, []string{"-e", dModemPath, modemDevice}, slmodemdOpts)

		// Add agetty process with options
		agettyID := fmt.Sprintf("agetty-%s", instance.Name)
		agettyArgv := []string{
			"-n", "-p",
			"-l", instance.AGETTYProgram,
			"-w", "-m",
			"--noissue",
			"--local-line",
			"--init-string", instance.ModemInitString,
			modemDevice,
		}
		agettyOpts := cmd.Options{
			Group:      instance.Name,
			Env:        env,
			Buffered:   false,
			Streaming:  true,
			DelayStart: 3000, // 3s delay to wait for slmodemd
			RetryTimes: 0,    // Restart forever
		}
		ovr.Add(agettyID, agettyPath, agettyArgv, agettyOpts)
	}

	// Watch state changes
	statusFeed := make(chan *cmd.ProcessJSON)
	ovr.WatchState(statusFeed)
	go func() {
		for state := range statusFeed {
			if state != nil {
				fmt.Printf("[STATE] %s: %s\n", state.ID, state.State)
			}
		}
	}()

	// Watch logs
	logFeed := make(chan *cmd.LogMsg)
	ovr.WatchLogs(logFeed)
	go func() {
		for logMsg := range logFeed {
			if logMsg != nil {
				// Type: 1 = STDOUT, 2 = STDERR
				if logMsg.Type == cmd.STDOUT {
					fmt.Print(logMsg.Text)
				} else {
					fmt.Fprint(os.Stderr, logMsg.Text)
				}
			}
		}
	}()

	// Setup signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start supervising in background
	go func() {
		ovr.SuperviseAll()
	}()

	// Wait for shutdown signal
	<-sigChan
	fmt.Println("\nShutting down...")
	ovr.StopAll(false)
	fmt.Println("Supervisor stopped")
}

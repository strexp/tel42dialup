package main

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	cmd "github.com/ShinyTrinkets/overseer"
)

const (
	dmodemdPath       = "/usr/local/bin/dmodemd"
	dialupPath        = "/usr/local/bin/dialup"
	dmodemDataDir     = "/var/lib/dmodem"
	dmodemNvramPrefix = dmodemDataDir + "/"
)

// instanceEnv returns base with the given variables replaced instead of
// appended. getenv() returns the first match, so appending a second
// SIP_LOGIN would not override one inherited from the container.
func instanceEnv(base []string, overrides map[string]string) []string {
	env := make([]string, 0, len(base)+len(overrides))
	for _, item := range base {
		key := item
		if i := strings.IndexByte(item, '='); i >= 0 {
			key = item[:i]
		}
		if _, replaced := overrides[key]; replaced {
			continue
		}
		env = append(env, item)
	}
	for key, value := range overrides {
		env = append(env, key+"="+value)
	}
	return env
}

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

	if err := os.MkdirAll(dmodemDataDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create %s: %v\n", dmodemDataDir, err)
		os.Exit(1)
	}

	fmt.Printf("Starting supervisor with %d instance(s)...\n", len(config.Instances))
	for i, inst := range config.Instances {
		fmt.Printf("  [%d] %s: SIP=%s, port=%d, device=%s\n",
			i, inst.Name, inst.SIPLogin, inst.SIPPort, modemDevice(i))
	}

	// Create overseer instance
	ovr := cmd.NewOverseer()

	// Add processes for each instance
	for i, inst := range config.Instances {
		index := i // capture for closure
		instance := inst
		name := modemName(index)

		overrides := map[string]string{
			"INSTANCE_NAME":  instance.Name,
			"INSTANCE_INDEX": fmt.Sprintf("%d", index),
			"SIP_LOGIN":      instance.SIPLogin,
			"SIP_PORT":       fmt.Sprintf("%d", instance.SIPPort),
		}
		if instance.SIPListenAddr != "" {
			overrides["SIP_LISTEN_ADDR"] = instance.SIPListenAddr
		}
		if instance.SIPAcceptFrom != "" {
			overrides["SIP_ACCEPT_FROM"] = instance.SIPAcceptFrom
		}
		env := instanceEnv(os.Environ(), overrides)

		// D-Modem's dmodemd has SIP built in. -L registers the
		// account and accepts incoming calls; the init string sets
		// auto-answer with ATS0. It creates /dev/ttyDM<index> and
		// runs as nobody after creating it.
		dmodemdID := fmt.Sprintf("dmodemd-%s", instance.Name)
		dmodemdArgv := []string{
			"-L",
			"--nvram", dmodemNvramPrefix + name + ".nvram",
			name,
		}
		dmodemdOpts := cmd.Options{
			Group:      instance.Name,
			Dir:        dmodemDataDir,
			Env:        env,
			Buffered:   false,
			Streaming:  true,
			DelayStart: 100, // 100ms delay
			RetryTimes: 0,   // Restart forever
		}
		ovr.Add(dmodemdID, dmodemdPath, dmodemdArgv, dmodemdOpts)

		// The launcher waits for dmodemd to create the pty before it
		// execs agetty, so both may start at the same time.
		agettyID := fmt.Sprintf("agetty-%s", instance.Name)
		agettyOpts := cmd.Options{
			Group:      instance.Name,
			Env:        env,
			Buffered:   false,
			Streaming:  true,
			DelayStart: 1000, // let dmodemd remove/recreate a pty after a hang-up
			RetryTimes: 0,    // Restart forever
		}
		ovr.Add(agettyID, dialupPath, []string{"agetty"}, agettyOpts)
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

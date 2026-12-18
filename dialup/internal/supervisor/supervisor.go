// Package supervisor starts and monitors one dmodemd and one line process
// for every configured instance.
package supervisor

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	cmd "github.com/ShinyTrinkets/overseer"
	"tel42dialup/internal/config"
)

// Run starts the supervisor and blocks until SIGINT or SIGTERM arrives.
func Run(configPath string) error {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	if len(cfg.Instances) == 0 {
		return fmt.Errorf("no instances configured")
	}
	if err := os.MkdirAll(dmodemDataDir, 0755); err != nil {
		return fmt.Errorf("failed to create %s: %w", dmodemDataDir, err)
	}

	fmt.Printf("Starting supervisor with %d instance(s)...\n", len(cfg.Instances))
	for i, inst := range cfg.Instances {
		fmt.Printf("  [%d] %s: SIP=%s, port=%d, device=%s\n",
			i, inst.Name, inst.SIPLogin, inst.SIPPort, config.ModemDevice(i))
	}

	ovr := cmd.NewOverseer()
	for i, inst := range cfg.Instances {
		addInstance(ovr, i, inst)
	}
	watchOutput(ovr)

	go ovr.SuperviseAll()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\nShutting down...")
	ovr.StopAll(false)
	fmt.Println("Supervisor stopped")
	return nil
}

package supervisor

import (
	"fmt"
	"os"

	cmd "github.com/ShinyTrinkets/overseer"
	"tel42dialup/internal/config"
)

const (
	dmodemdPath       = "/usr/local/bin/dmodemd"
	dialupPath        = "/usr/local/bin/dialup"
	dmodemDataDir     = "/var/lib/dmodem"
	dmodemNvramPrefix = dmodemDataDir + "/"
)

func addInstance(ovr *cmd.Overseer, index int, instance config.Instance) {
	name := config.ModemName(index)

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

	// D-Modem's dmodemd has SIP built in. -L registers the account and
	// accepts incoming calls; the init string sets auto-answer with ATS0.
	// It creates /dev/ttyDM<index> and runs as nobody after creating it.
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

	// The line process waits for dmodemd to create the pty, sends the
	// init string, and runs the login program for each call.
	lineID := fmt.Sprintf("line-%s", instance.Name)
	lineOpts := cmd.Options{
		Group:      instance.Name,
		Env:        env,
		Buffered:   false,
		Streaming:  true,
		DelayStart: 1000, // let dmodemd create or recreate the pty
		RetryTimes: 0,    // Restart forever
	}
	ovr.Add(lineID, dialupPath, []string{"line"}, lineOpts)
}

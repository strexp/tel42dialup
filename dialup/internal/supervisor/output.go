package supervisor

import (
	"fmt"
	"os"

	cmd "github.com/ShinyTrinkets/overseer"
)

func watchOutput(ovr *cmd.Overseer) {
	statusFeed := make(chan *cmd.ProcessJSON)
	ovr.WatchState(statusFeed)
	go func() {
		for state := range statusFeed {
			if state != nil {
				fmt.Printf("[STATE] %s: %s\n", state.ID, state.State)
			}
		}
	}()

	logFeed := make(chan *cmd.LogMsg)
	ovr.WatchLogs(logFeed)
	go func() {
		for logMsg := range logFeed {
			if logMsg == nil {
				continue
			}
			// Type: 1 = STDOUT, 2 = STDERR
			if logMsg.Type == cmd.STDOUT {
				fmt.Print(logMsg.Text)
			} else {
				fmt.Fprint(os.Stderr, logMsg.Text)
			}
		}
	}()
}

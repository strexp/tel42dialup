package line

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"

	"tel42dialup/internal/tty"
)

const maxIdleLine = 4096

// controller runs the idle/call state machine for one line process.
type controller struct {
	opts   Options
	device *os.File
	raw    tty.State

	modemCh  <-chan []byte
	modemErr <-chan error

	active      *loginSession
	sessionOut  <-chan []byte
	sessionDone <-chan error
	scanner     *noCarrierScanner
	idleBuf     []byte
}

func (c *controller) run(ctx context.Context) error {
	defer c.stopActive(true)

	for {
		select {
		case <-ctx.Done():
			return nil

		case data := <-c.modemCh:
			if c.active == nil {
				c.handleIdleData(data)
			} else {
				c.forwardToLogin(data)
			}

		case data, ok := <-c.sessionOut:
			if !ok {
				c.sessionOut = nil
				continue
			}
			if c.active == nil {
				continue
			}
			if err := writeAll(c.device, data); err != nil {
				return fmt.Errorf("write to modem: %w", err)
			}

		case err := <-c.sessionDone:
			c.sessionDone = nil
			if c.active == nil {
				continue
			}
			if err != nil {
				c.opts.logf("login exited: %v", err)
			} else {
				c.opts.logf("login exited")
			}
			c.stopActive(true)

		case err := <-c.modemErr:
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("read %s: %w", c.opts.Device, err)
		}
	}
}

// handleIdleData consumes modem result codes until CONNECT is seen, then
// starts the login program for the new call.
func (c *controller) handleIdleData(data []byte) {
	c.idleBuf = append(c.idleBuf, data...)
	for {
		nl := bytes.IndexByte(c.idleBuf, '\n')
		if nl < 0 {
			break
		}
		line := strings.TrimRight(string(c.idleBuf[:nl]), "\r")
		rest := c.idleBuf[nl+1:]

		if isConnectResult(line) {
			c.opts.logf("call connected: %s", strings.TrimSpace(line))
			c.idleBuf = nil
			c.startCall(rest)
			return
		}

		c.opts.logIdleLine(line)
		c.idleBuf = append(c.idleBuf[:0], rest...)
	}

	if c.active != nil {
		c.idleBuf = nil
	} else if len(c.idleBuf) > maxIdleLine {
		c.idleBuf = append([]byte(nil), c.idleBuf[len(c.idleBuf)-maxIdleLine:]...)
	}
}

func (c *controller) startCall(rest []byte) {
	sess, err := startLogin(c.opts)
	if err != nil {
		c.opts.logf("start login program: %v", err)
		if err := tty.DropDTR(c.device, c.raw); err != nil {
			c.opts.logf("hang up call: %v", err)
		}
		c.idleBuf = nil
		return
	}

	c.active = sess
	c.sessionOut = sess.out
	c.sessionDone = sess.done
	c.scanner = &noCarrierScanner{}

	if len(rest) > 0 {
		c.forwardToLogin(rest)
	}
}

// forwardToLogin bridges call data to the login pty until the call hangs up.
func (c *controller) forwardToLogin(data []byte) {
	if c.active == nil {
		return
	}
	forward, hungUp := c.scanner.feed(data)
	if len(forward) > 0 {
		if err := writeAll(c.active.master, forward); err != nil {
			c.opts.logf("write to login: %v", err)
			c.stopActive(true)
			return
		}
	}
	if hungUp {
		c.opts.logf("call ended (NO CARRIER)")
		c.stopActive(false)
	}
}

func (c *controller) stopActive(hangup bool) {
	if c.active == nil {
		return
	}
	c.active.stop()
	if hangup {
		if err := tty.DropDTR(c.device, c.raw); err != nil {
			c.opts.logf("hang up call: %v", err)
		}
	}
	c.active = nil
	c.sessionOut = nil
	c.sessionDone = nil
	c.scanner = nil
}

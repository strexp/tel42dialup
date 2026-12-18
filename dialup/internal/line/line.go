// Package line manages one D-Modem pty: sends the init string, detects
// incoming calls and runs the configured login program for each call.
package line

import (
	"context"
	"fmt"
	"time"

	"tel42dialup/internal/tty"
)

const defaultDeviceTimeout = 30 * time.Second

// Options configures one modem line.
type Options struct {
	Device       string
	InitString   string
	LoginProgram string
	Logf         func(format string, args ...any)
}

func (o Options) logf(format string, args ...any) {
	if o.Logf != nil {
		o.Logf(format, args...)
	}
}

// Serve owns the modem pty and restarts the login program for each call.
func Serve(ctx context.Context, opts Options) error {
	device, err := waitAndOpenDevice(ctx, opts.Device, defaultDeviceTimeout)
	if err != nil {
		return err
	}
	defer device.Close()

	raw, err := tty.MakeRaw(device.Fd())
	if err != nil {
		return fmt.Errorf("set raw mode on %s: %w", opts.Device, err)
	}

	modemCh := make(chan []byte, 16)
	errCh := make(chan error, 1)
	readDone := make(chan struct{})
	defer close(readDone)
	go readModem(device, modemCh, errCh, readDone)

	initString := prepareInitString(opts.InitString)
	opts.logf("initializing modem with %q", initString)
	if err := writeAll(device, []byte(initString)); err != nil {
		return fmt.Errorf("write init string: %w", err)
	}

	c := &controller{
		opts:     opts,
		device:   device,
		raw:      raw,
		modemCh:  modemCh,
		modemErr: errCh,
	}
	return c.run(ctx)
}

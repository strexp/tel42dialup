//go:build linux

package line

import (
	"context"
	"errors"
	"os/exec"
	"sync"
	"testing"
	"time"

	"tel42dialup/internal/tty"
)

func TestServeBridgesCalls(t *testing.T) {
	cat, err := exec.LookPath("cat")
	if err != nil {
		t.Skip("cat not available")
	}

	master, slave, slavePath, err := tty.Open()
	if err != nil {
		t.Skipf("open pty: %v", err)
	}
	reader := newPTYReader(master)
	t.Cleanup(func() {
		reader.close()
		master.Close()
		slave.Close()
	})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	logf := func(format string, args ...any) {
		t.Logf(format, args...)
	}
	go func() {
		done <- Serve(ctx, Options{
			Device:       slavePath,
			InitString:   `ATE0\12`,
			LoginProgram: cat,
			Logf:         logf,
		})
	}()

	var waitOnce sync.Once
	waitLine := func() {
		waitOnce.Do(func() {
			cancel()
			select {
			case err := <-done:
				if err != nil && !errors.Is(err, context.Canceled) {
					t.Errorf("Serve: %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Errorf("Serve did not stop")
			}
		})
	}
	t.Cleanup(waitLine)

	reader.readUntil(t, "ATE0\nATS0=1\n", 2*time.Second)

	if _, err := master.Write([]byte("RING\r\n")); err != nil {
		t.Fatal(err)
	}
	// A RING must not start the login program or hang up the line.
	reader.expectNoOutput(t, 250*time.Millisecond)

	if _, err := master.Write([]byte("CONNECT\r\n")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	if _, err := master.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	reader.readUntil(t, "hello", 2*time.Second)

	if _, err := master.Write([]byte("\r\nNO ")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if _, err := master.Write([]byte("CARRIER\r\n")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	reader.expectNoOutput(t, 250*time.Millisecond)

	// The line must be usable for another call after the hang-up.
	if _, err := master.Write([]byte("RING\r\nCONNECT\r\n")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	if _, err := master.Write([]byte("second-call")); err != nil {
		t.Fatal(err)
	}
	reader.readUntil(t, "second-call", 2*time.Second)

	waitLine()
}

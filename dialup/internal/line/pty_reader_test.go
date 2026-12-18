//go:build linux

package line

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

type ptyReader struct {
	data chan []byte
	stop chan struct{}
	once sync.Once
}

func newPTYReader(f *os.File) *ptyReader {
	r := &ptyReader{
		data: make(chan []byte, 16),
		stop: make(chan struct{}),
	}
	go func() {
		defer close(r.data)
		buf := make([]byte, 4096)
		for {
			n, err := f.Read(buf)
			if n > 0 {
				data := append([]byte(nil), buf[:n]...)
				select {
				case r.data <- data:
				case <-r.stop:
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	return r
}

func (r *ptyReader) close() {
	r.once.Do(func() { close(r.stop) })
}

func (r *ptyReader) readUntil(t *testing.T, want string, timeout time.Duration) {
	t.Helper()
	var got []byte
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case data, ok := <-r.data:
			if !ok {
				t.Fatalf("pty closed while waiting for %q; got %q", want, got)
			}
			got = append(got, data...)
			if strings.Contains(string(got), want) {
				return
			}
		case <-timer.C:
			t.Fatalf("timed out waiting for %q; got %q", want, got)
		}
	}
}

func (r *ptyReader) expectNoOutput(t *testing.T, timeout time.Duration) {
	t.Helper()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case data, ok := <-r.data:
		if !ok {
			return
		}
		t.Fatalf("unexpected pty output: %q", data)
	case <-timer.C:
	}
}

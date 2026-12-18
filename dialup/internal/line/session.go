package line

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"

	"tel42dialup/internal/tty"
)

type loginSession struct {
	cmd    *exec.Cmd
	master *os.File
	out    chan []byte
	done   chan error
	stopCh chan struct{}
	once   sync.Once
}

// startLogin starts the login program on a private pty for one call.
func startLogin(opts Options) (*loginSession, error) {
	master, slave, path, err := tty.Open()
	if err != nil {
		return nil, fmt.Errorf("open login pty: %w", err)
	}
	opts.logf("login terminal: %s", path)
	if _, err := tty.MakeRaw(slave.Fd()); err != nil {
		slave.Close()
		master.Close()
		return nil, fmt.Errorf("set login pty raw mode: %w", err)
	}
	tty.SetWinsize(slave.Fd(), 24, 80)

	cmd := exec.Command(opts.LoginProgram)
	cmd.Env = os.Environ()
	cmd.Stdin = slave
	cmd.Stdout = slave
	cmd.Stderr = slave
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid:  true,
		Setctty: true,
		Ctty:    0,
	}
	if err := cmd.Start(); err != nil {
		slave.Close()
		master.Close()
		return nil, err
	}
	_ = slave.Close()

	out := make(chan []byte, 32)
	stop := make(chan struct{})
	go readPTY(master, out, stop)
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	return &loginSession{
		cmd:    cmd,
		master: master,
		out:    out,
		done:   done,
		stopCh: stop,
	}, nil
}

// stop ends the login process for the current call. Closing the pty master
// also sends SIGHUP to the login program's session.
func (s *loginSession) stop() {
	s.once.Do(func() {
		close(s.stopCh)
		if s.master != nil {
			_ = s.master.Close()
		}
		if s.cmd != nil && s.cmd.Process != nil {
			_ = syscall.Kill(-s.cmd.Process.Pid, syscall.SIGHUP)
		}
	})
}

func readPTY(f *os.File, out chan<- []byte, stop <-chan struct{}) {
	defer close(out)
	buf := make([]byte, 4096)
	for {
		n, err := f.Read(buf)
		if n > 0 {
			data := append([]byte(nil), buf[:n]...)
			select {
			case out <- data:
			case <-stop:
				return
			}
		}
		if err != nil {
			return
		}
	}
}

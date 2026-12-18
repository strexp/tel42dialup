//go:build linux

// Package tty wraps the Linux terminal ioctls used by the dial-up line.
package tty

import (
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

// State is the saved termios of a terminal.
type State = syscall.Termios

// Linux asm-generic termios values. Go's syscall package does not export
// the baud/line-discipline constants on every architecture.
const (
	tcgets     = 0x5401
	tcsets     = 0x5402
	tiocswinsz = 0x5414

	ignbrk = 0x0001
	brkint = 0x0002
	parmrk = 0x0008
	istrip = 0x0020
	inlcr  = 0x0040
	igncr  = 0x0080
	icrnl  = 0x0100
	ixon   = 0x0400

	opost = 0x0001

	echo   = 0x0008
	echonl = 0x0040
	icanon = 0x0002
	isig   = 0x0001
	iexten = 0x8000

	csize  = 0x0030
	cs8    = 0x0030
	parenb = 0x0100
	cbaud  = 0x100f
	b0     = 0x0000

	vmin  = 6
	vtime = 5

	dropDTRPause = 200 * time.Millisecond
)

func ioctl(fd, req uintptr, arg unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg))
	if errno != 0 {
		return errno
	}
	return nil
}

// MakeRaw puts fd into raw mode and returns the previous state.
func MakeRaw(fd uintptr) (State, error) {
	var raw State
	if err := ioctl(fd, tcgets, unsafe.Pointer(&raw)); err != nil {
		return State{}, err
	}
	raw.Iflag &^= ignbrk | brkint | parmrk | istrip | inlcr | igncr | icrnl | ixon
	raw.Oflag &^= opost
	raw.Lflag &^= echo | echonl | icanon | isig | iexten
	raw.Cflag &^= csize | parenb
	raw.Cflag |= cs8
	raw.Cc[vmin] = 1
	raw.Cc[vtime] = 0
	if err := ioctl(fd, tcsets, unsafe.Pointer(&raw)); err != nil {
		return State{}, err
	}
	return raw, nil
}

// Restore restores a state returned by MakeRaw.
func Restore(fd uintptr, state State) error {
	return ioctl(fd, tcsets, unsafe.Pointer(&state))
}

type winsize struct {
	rows, cols, xpixel, ypixel uint16
}

// SetWinsize sets the terminal size.
func SetWinsize(fd uintptr, rows, cols uint16) {
	ws := winsize{rows: rows, cols: cols}
	_ = ioctl(fd, tiocswinsz, unsafe.Pointer(&ws))
}

// Open allocates a pty for one login session. The caller owns both files.
func Open() (master, slave *os.File, path string, err error) {
	m, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, "", err
	}
	var unlock int32
	if err := ioctl(m.Fd(), syscall.TIOCSPTLCK, unsafe.Pointer(&unlock)); err != nil {
		m.Close()
		return nil, nil, "", fmt.Errorf("unlock ptmx: %w", err)
	}
	var ptn uint32
	if err := ioctl(m.Fd(), syscall.TIOCGPTN, unsafe.Pointer(&ptn)); err != nil {
		m.Close()
		return nil, nil, "", fmt.Errorf("get pty number: %w", err)
	}
	path = fmt.Sprintf("/dev/pts/%d", ptn)
	s, err := os.OpenFile(path, os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		m.Close()
		return nil, nil, "", err
	}
	return m, s, path, nil
}

// DropDTR hands the line up the way a terminal adapter would: set the DTE
// speed to B0, touch the line so dmodemd observes it, then restore the raw
// termios. This works even when the modem's escape sequence is disabled.
func DropDTR(f *os.File, state State) error {
	off := state
	off.Cflag &^= cbaud
	off.Cflag |= b0
	if err := Restore(f.Fd(), off); err != nil {
		return err
	}
	_, _ = f.Write([]byte{'\r'})
	time.Sleep(dropDTRPause)
	return Restore(f.Fd(), state)
}

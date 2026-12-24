package mimic

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

const (
	// The alternate screen leaves what was in the window before as it was
	enterScreen = "\x1b[?1049h\x1b[?25l"
	leaveScreen = "\x1b[0m\x1b[?25h\x1b[?1049l"
)

// Terminal is the window the mimic is drawn in, for as long as it is open.
type Terminal struct {
	input, output *os.File
}

// OpenTerminal takes the window over: what was on it is put aside, and keys that are pressed leave no letters in the
// picture. Close gives it back.
func OpenTerminal(input, output *os.File) (*Terminal, error) {
	terminal := &Terminal{input: input, output: output}
	if _, _, err := terminal.Size(); err != nil {
		return nil, fmt.Errorf("the mimic is drawn in a terminal, and this is none: %w", err)
	}
	if err := terminal.echo(false); err != nil {
		return nil, err
	}
	if _, err := output.WriteString(enterScreen); err != nil {
		return nil, err
	}
	return terminal, nil
}

// Close puts the window back as it was.
func (terminal *Terminal) Close() error {
	if _, err := terminal.output.WriteString(leaveScreen); err != nil {
		return err
	}
	return terminal.echo(true)
}

// Write draws on the window.
func (terminal *Terminal) Write(drawn []byte) (int, error) { return terminal.output.Write(drawn) }

// Size asks the window how large it is now.
func (terminal *Terminal) Size() (columns, rows int, err error) {
	var size struct{ rows, columns, widthPixels, heightPixels uint16 }
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, terminal.output.Fd(), syscall.TIOCGWINSZ,
		uintptr(unsafe.Pointer(&size))); errno != 0 {
		return 0, 0, errno
	}
	return int(size.columns), int(size.rows), nil
}

func (terminal *Terminal) echo(isOn bool) error {
	setting := "-echo"
	if isOn {
		setting = "echo"
	}
	command := exec.Command("stty", setting)
	command.Stdin = terminal.input
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("stty %s: %w: %s", setting, err, output)
	}
	return nil
}

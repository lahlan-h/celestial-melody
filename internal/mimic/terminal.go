package mimic

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

const (
	// The alternate screen leaves what was in the window before as it was
	enterScreen = "\x1b[?1049h\x1b[?25l"
	leaveScreen = "\x1b[0m\x1b[?25h\x1b[?1049l"
)

// Terminal is the window the mimic is drawn in and the keyboard in front of it, for as long as it is open.
type Terminal struct {
	input, output *os.File
	// settingsBefore is how the terminal treated keys before, in the words stty gives and takes
	settingsBefore string
}

// OpenTerminal takes the terminal over: what was on the window is put aside, and a key that is pressed is read at
// once and leaves no letter in the picture. Close gives it back.
func OpenTerminal(input, output *os.File) (*Terminal, error) {
	terminal := &Terminal{input: input, output: output}
	if _, _, err := terminal.Size(); err != nil {
		return nil, fmt.Errorf("the mimic is drawn in a terminal, and this is none: %w", err)
	}
	settingsBefore, err := terminal.stty("-g")
	if err != nil {
		return nil, err
	}
	terminal.settingsBefore = strings.TrimSpace(settingsBefore)
	// Ctrl-C stays a signal: only the waiting for a whole line and the echo are switched off
	if _, err := terminal.stty("-echo", "-icanon", "min", "1", "time", "0"); err != nil {
		return nil, err
	}
	if _, err := output.WriteString(enterScreen); err != nil {
		return nil, err
	}
	return terminal, nil
}

// Close puts the terminal back as it was.
func (terminal *Terminal) Close() error {
	if _, err := terminal.output.WriteString(leaveScreen); err != nil {
		return err
	}
	_, err := terminal.stty(terminal.settingsBefore)
	return err
}

// Write draws on the window.
func (terminal *Terminal) Write(drawn []byte) (int, error) { return terminal.output.Write(drawn) }

// Read waits for keys that are pressed.
func (terminal *Terminal) Read(keys []byte) (int, error) { return terminal.input.Read(keys) }

// Size asks the window how large it is now.
func (terminal *Terminal) Size() (columns, rows int, err error) {
	var size struct{ rows, columns, widthPixels, heightPixels uint16 }
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, terminal.output.Fd(), syscall.TIOCGWINSZ,
		uintptr(unsafe.Pointer(&size))); errno != 0 {
		return 0, 0, errno
	}
	return int(size.columns), int(size.rows), nil
}

// stty asks the terminal for its settings or changes them.
func (terminal *Terminal) stty(arguments ...string) (string, error) {
	command := exec.Command("stty", arguments...)
	command.Stdin = terminal.input
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("stty %s: %w: %s", strings.Join(arguments, " "), err, output)
	}
	return string(output), nil
}

package updater

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	// A program's answer is a version or one line of reason; more than this is a fault.
	maxOutputBytes = 16 << 10
	// The most of a program's words that is shown as a reason.
	maxSummaryLength = 300
)

// Command is one run of an external program. No shell is involved: the program is named by its
// absolute path and gets exactly these arguments and this environment.
type Command struct {
	Program     string
	Arguments   []string
	Environment []string
	Limit       time.Duration
}

// Output is what a program printed, each stream cut off at a fixed size.
type Output struct {
	Stdout string
	Stderr string
}

// RunProgram runs a command to its end. The error says how it failed: could not start, ran over its
// limit, or exited with a status other than 0.
type RunProgram func(ctx context.Context, command Command) (Output, error)

// Execute is the RunProgram of a real device.
func Execute(ctx context.Context, command Command) (Output, error) {
	if !filepath.IsAbs(command.Program) {
		return Output{}, fmt.Errorf("program %q is not an absolute path", command.Program)
	}
	ctx, cancel := context.WithTimeout(ctx, command.Limit)
	defer cancel()

	var stdout, stderr cappedBuffer
	process := exec.CommandContext(ctx, command.Program, command.Arguments...)
	// Never nil, which would mean "inherit": a program gets the environment it is given and no more
	process.Env = append([]string{}, command.Environment...)
	process.Stdout, process.Stderr = &stdout, &stderr
	// Its own process group, so that a program that started children is stopped together with them
	process.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	process.Cancel = func() error { return syscall.Kill(-process.Process.Pid, syscall.SIGKILL) }
	// A child that outlives the kill could hold the output pipes open for ever
	process.WaitDelay = time.Second

	err := process.Run()
	output := Output{Stdout: stdout.String(), Stderr: stderr.String()}
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return output, fmt.Errorf("it did not finish within %v", command.Limit)
	case err != nil:
		return output, err
	}
	return output, nil
}

// cappedBuffer keeps the first bytes written to it and drops the rest, so that a program cannot fill
// the memory by printing.
type cappedBuffer struct {
	kept bytes.Buffer
}

func (buffer *cappedBuffer) Write(content []byte) (int, error) {
	if room := maxOutputBytes - buffer.kept.Len(); room > 0 {
		buffer.kept.Write(content[:min(room, len(content))])
	}
	// Reporting everything as written keeps the program from blocking or dying on a full pipe
	return len(content), nil
}

func (buffer *cappedBuffer) String() string { return buffer.kept.String() }

// summary makes a program's words fit on one line of the dashboard.
func summary(text string) string {
	line := strings.Join(strings.Fields(strings.ToValidUTF8(text, "?")), " ")
	if len(line) > maxSummaryLength {
		line = line[:maxSummaryLength] + "..."
	}
	if line == "" {
		return "it printed nothing"
	}
	return line
}

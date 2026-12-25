// Package sdnotify tells systemd that the program is ready and still alive, as sd_notify(3) does.
// Outside systemd (NOTIFY_SOCKET unset) every call does nothing, so programs call it unconditionally.
package sdnotify

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// A render loop calls Watchdog, so a systemd that has stopped reading must not hold it for long.
const sendTimeout = time.Second

// Ready tells systemd that start-up has finished.
func Ready() error {
	return send("READY=1")
}

// Watchdog tells systemd the program is alive. Send it more often than WatchdogInterval.
func Watchdog() error {
	return send("WATCHDOG=1")
}

// Status sets the one-line state shown by `systemctl status`.
func Status(text string) error {
	// A line break would start a second assignment in the notification
	if strings.ContainsAny(text, "\r\n") {
		return fmt.Errorf("status %q holds a line break", text)
	}
	return send("STATUS=" + text)
}

// WatchdogInterval returns the time within which systemd expects each Watchdog call, or zero when it
// expects none from this process.
func WatchdogInterval() (time.Duration, error) {
	microsecondsText := os.Getenv("WATCHDOG_USEC")
	if microsecondsText == "" {
		return 0, nil
	}

	// systemd names the process it watches; a child that inherited the variables is not that process
	if processText := os.Getenv("WATCHDOG_PID"); processText != "" {
		process, err := strconv.Atoi(processText)
		if err != nil {
			return 0, fmt.Errorf("WATCHDOG_PID %q is not a process id", processText)
		}
		if process != os.Getpid() {
			return 0, nil
		}
	}

	microseconds, err := strconv.ParseInt(microsecondsText, 10, 64)
	if err != nil || microseconds <= 0 {
		return 0, fmt.Errorf("WATCHDOG_USEC %q is not a positive number of microseconds", microsecondsText)
	}
	return time.Duration(microseconds) * time.Microsecond, nil
}

func send(state string) error {
	address := os.Getenv("NOTIFY_SOCKET")
	if address == "" {
		return nil
	}
	// The standard library maps a leading @ to the abstract namespace, the same convention systemd uses
	if address[0] != '/' && address[0] != '@' {
		return fmt.Errorf("NOTIFY_SOCKET %q is neither a path nor an abstract socket", address)
	}
	if len(address) == 1 {
		return errors.New("NOTIFY_SOCKET names no socket")
	}

	connection, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: address, Net: "unixgram"})
	if err != nil {
		return fmt.Errorf("reach systemd's notification socket: %w", err)
	}
	defer connection.Close()

	if err := connection.SetWriteDeadline(time.Now().Add(sendTimeout)); err != nil {
		return fmt.Errorf("set the notification deadline: %w", err)
	}
	return sendDatagram(connection, state)
}

// sendDatagram sends with send(2) and not with the write(2) that connection.Write makes. Under AppArmor, which
// confines every Docker container on Ubuntu, a write to a connected abstract socket crashes the thread inside
// the kernel from 6.17 until the fix of CVE-2026-99848, and never returns: the tests hung on GitHub's runners.
func sendDatagram(connection *net.UnixConn, state string) error {
	descriptor, err := connection.SyscallConn()
	if err != nil {
		return fmt.Errorf("reach the notification socket's descriptor: %w", err)
	}
	var sendError error
	err = descriptor.Write(func(socket uintptr) bool {
		sendError = syscall.Sendto(int(socket), []byte(state), 0, nil)
		// A full queue is waited out, until the deadline
		return sendError != syscall.EAGAIN
	})
	if err == nil {
		err = sendError
	}
	if err != nil {
		return fmt.Errorf("notify systemd of %s: %w", state, err)
	}
	return nil
}

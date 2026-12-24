package sdnotify

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// listen stands in for systemd: a datagram socket at the address, named in NOTIFY_SOCKET.
func listen(t *testing.T, address string) *net.UnixConn {
	t.Helper()

	listener, err := net.ListenUnixgram("unixgram", &net.UnixAddr{Name: address, Net: "unixgram"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	t.Setenv("NOTIFY_SOCKET", address)
	return listener
}

func receive(t *testing.T, listener *net.UnixConn) string {
	t.Helper()

	if err := listener.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	buffer := make([]byte, 4096)
	length, err := listener.Read(buffer)
	if err != nil {
		t.Fatalf("no notification arrived: %v", err)
	}
	return string(buffer[:length])
}

func TestEachCallSendsItsNotificationAsOneDatagram(t *testing.T) {
	cases := []struct {
		name string
		call func() error
		want string
	}{
		{"ready", Ready, "READY=1"},
		{"watchdog", Watchdog, "WATCHDOG=1"},
		{"status", func() error { return Status("showing the clock") }, "STATUS=showing the clock"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			listener := listen(t, filepath.Join(t.TempDir(), "notify.sock"))

			if err := test.call(); err != nil {
				t.Fatal(err)
			}
			if got := receive(t, listener); got != test.want {
				t.Fatalf("systemd received %q, want %q", got, test.want)
			}
		})
	}
}

func TestAnAbstractSocketIsReachedWithoutTouchingTheFilesystem(t *testing.T) {
	address := fmt.Sprintf("@celestial-sdnotify-test-%d", os.Getpid())
	listener := listen(t, address)

	if err := Ready(); err != nil {
		t.Fatal(err)
	}
	if got := receive(t, listener); got != "READY=1" {
		t.Fatalf("systemd received %q, want READY=1", got)
	}
	if _, err := os.Lstat(address); !os.IsNotExist(err) {
		t.Fatalf("a file named %s exists (Lstat: %v), so the socket was not abstract", address, err)
	}
}

func TestASystemdThatHasStoppedReadingHoldsACallOnlyUntilTheDeadline(t *testing.T) {
	listen(t, filepath.Join(t.TempDir(), "notify.sock"))

	// The kernel keeps so many datagrams that nobody has read, ten unless the machine says otherwise, and has
	// the sender of the next one wait
	for range 5000 {
		started := time.Now()
		err := Watchdog()
		if err == nil {
			continue
		}
		if !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatalf("the call that could not be queued failed with %v, want the deadline passing", err)
		}
		if waited := time.Since(started); waited < sendTimeout || waited > 2*sendTimeout {
			t.Fatalf("the call waited %v, want about %v", waited, sendTimeout)
		}
		return
	}
	t.Fatal("5000 notifications that nobody read were all accepted")
}

func TestWithoutSystemdEveryCallDoesNothing(t *testing.T) {
	t.Setenv("NOTIFY_SOCKET", "")

	for name, call := range map[string]func() error{
		"Ready":    Ready,
		"Watchdog": Watchdog,
		"Status":   func() error { return Status("idle") },
	} {
		if err := call(); err != nil {
			t.Errorf("%s without NOTIFY_SOCKET: %v", name, err)
		}
	}
}

func TestASocketThatCannotBeReachedIsAnError(t *testing.T) {
	cases := map[string]string{
		"nothing listens at the path":    filepath.Join(t.TempDir(), "absent.sock"),
		"the address is a relative path": "notify.sock",
		"the abstract name is empty":     "@",
	}

	for name, address := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv("NOTIFY_SOCKET", address)

			if err := Ready(); err == nil {
				t.Fatalf("Ready succeeded with NOTIFY_SOCKET=%q", address)
			}
		})
	}
}

func TestAStatusWithALineBreakIsRefusedBeforeItIsSent(t *testing.T) {
	listener := listen(t, filepath.Join(t.TempDir(), "notify.sock"))

	if err := Status("first\nREADY=1"); err == nil {
		t.Fatal("Status accepted text that would smuggle a second assignment")
	}

	// Only the marker may arrive: the refused status must not have been sent ahead of it
	if err := Watchdog(); err != nil {
		t.Fatal(err)
	}
	if got := receive(t, listener); got != "WATCHDOG=1" {
		t.Fatalf("systemd received %q, want only WATCHDOG=1", got)
	}
}

func TestWatchdogIntervalComesFromTheEnvironment(t *testing.T) {
	ownProcess := strconv.Itoa(os.Getpid())

	cases := []struct {
		name         string
		microseconds string
		process      string
		want         time.Duration
		wantError    bool
	}{
		{name: "no watchdog configured", want: 0},
		{name: "thirty seconds", microseconds: "30000000", want: 30 * time.Second},
		{name: "addressed to this process", microseconds: "5000000", process: ownProcess, want: 5 * time.Second},
		{name: "addressed to another process", microseconds: "5000000", process: "1", want: 0},
		{name: "not a number", microseconds: "soon", wantError: true},
		{name: "zero", microseconds: "0", wantError: true},
		{name: "negative", microseconds: "-5", wantError: true},
		{name: "a process id that is not a number", microseconds: "5000000", process: "me", wantError: true},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("WATCHDOG_USEC", test.microseconds)
			t.Setenv("WATCHDOG_PID", test.process)

			got, err := WatchdogInterval()
			if (err != nil) != test.wantError {
				t.Fatalf("error = %v, want an error: %v", err, test.wantError)
			}
			if got != test.want {
				t.Fatalf("interval = %v, want %v", got, test.want)
			}
		})
	}
}

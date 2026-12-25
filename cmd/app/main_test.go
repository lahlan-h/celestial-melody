package main

import (
	"bytes"
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/buildinfo"
)

func runApp(ctx context.Context, arguments ...string) (code int, stdout, stderr string) {
	var out, failures bytes.Buffer
	code = run(ctx, arguments, &out, &failures)
	return code, out.String(), failures.String()
}

func TestVersionPrintsTheBuildVersionAndNothingElse(t *testing.T) {
	code, stdout, stderr := runApp(context.Background(), "--version")
	if code != exitDone || stdout != buildinfo.Version+"\n" || stderr != "" {
		t.Errorf("--version: exit %d, stdout %q, stderr %q; want 0 and the version alone", code, stdout, stderr)
	}
}

func TestACommandLineTheAppDoesNotUnderstandIsAUsageError(t *testing.T) {
	for name, arguments := range map[string][]string{
		"an unknown flag":  {"--brightness=5"},
		"a stray argument": {"--dev", "serve"},
	} {
		code, stdout, stderr := runApp(context.Background(), arguments...)
		if code != exitUsage || stdout != "" || stderr == "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want 2 with the reason on stderr", name, code, stdout,
				stderr)
		}
	}
}

func TestAnAddressThatCannotBeBoundStopsTheAppWithTheReason(t *testing.T) {
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()

	code, _, stderr := runApp(context.Background(), "--dev", "--data="+t.TempDir(),
		"--listen="+taken.Addr().String())
	if code != exitFailed || !strings.Contains(stderr, "address already in use") {
		t.Errorf("exit %d, stderr %q; want 1 saying the address is in use", code, stderr)
	}
}

func TestTheAppStopsCleanlyWhenToldTo(t *testing.T) {
	directory := t.TempDir()
	// A preview that has been used before looks nothing up on the internet
	if err := os.WriteFile(filepath.Join(directory, "settings.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	finished := make(chan int, 1)
	go func() {
		code, _, _ := runApp(ctx, "--dev", "--data="+directory, "--listen=127.0.0.1:0")
		finished <- code
	}()

	time.Sleep(300 * time.Millisecond)
	stop()
	select {
	case code := <-finished:
		if code != exitDone {
			t.Errorf("exit %d after being told to stop, want 0", code)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the app did not stop")
	}
}

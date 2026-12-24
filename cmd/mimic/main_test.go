package main

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
)

func runMimic(t *testing.T, arguments ...string) (code int, stderr string) {
	t.Helper()
	// A file is no terminal, which is as far as a test can take the mimic
	notATerminal, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer notATerminal.Close()

	var failures bytes.Buffer
	code = run(context.Background(), arguments, notATerminal, notATerminal, &failures)
	return code, failures.String()
}

func TestWithoutATerminalTheMimicStopsWithTheReason(t *testing.T) {
	code, stderr := runMimic(t, "--data="+t.TempDir(), "--listen=127.0.0.1:0")
	if code != exitFailed || !strings.Contains(stderr, "drawn in a terminal") {
		t.Errorf("exit %d, stderr %q; want 1 saying that it needs a terminal", code, stderr)
	}
}

func TestACommandLineTheMimicDoesNotUnderstandIsAUsageError(t *testing.T) {
	for name, arguments := range map[string][]string{
		"an unknown flag":  {"--brightness=5"},
		"a stray argument": {"serve"},
	} {
		code, stderr := runMimic(t, arguments...)
		if code != exitUsage || stderr == "" {
			t.Errorf("%s: exit %d, stderr %q; want 2 with the reason on stderr", name, code, stderr)
		}
	}
}

package updater

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func script(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "program")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestExecuteGivesAProgramOnlyTheEnvironmentItIsTold(t *testing.T) {
	t.Setenv("SECRET_OF_THE_UPDATER", "must not leak")

	output, err := Execute(context.Background(), Command{
		Program: "/usr/bin/env", Environment: []string{"ONLY=this"}, Limit: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if output.Stdout != "ONLY=this\n" {
		t.Errorf("the program saw the environment %q", output.Stdout)
	}
}

func TestExecuteKeepsBothStreamsApartAndReportsTheExitStatus(t *testing.T) {
	output, err := Execute(context.Background(), Command{
		Program: script(t, `echo "to stdout $1"; echo "to stderr" >&2; exit 7`), Arguments: []string{"argument"},
		Limit: 5 * time.Second,
	})
	if err == nil || err.Error() != "exit status 7" {
		t.Errorf("err = %v, want exit status 7", err)
	}
	if output.Stdout != "to stdout argument\n" || output.Stderr != "to stderr\n" {
		t.Errorf("output = %+v", output)
	}
}

func TestExecutePassesArgumentsWithoutAShell(t *testing.T) {
	output, err := Execute(context.Background(), Command{
		Program: script(t, `printf '%s|' "$@"`), Arguments: []string{"a b", "$(id)", "; rm -rf /"},
		Limit: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if output.Stdout != "a b|$(id)|; rm -rf /|" {
		t.Errorf("arguments arrived as %q", output.Stdout)
	}
}

func TestExecuteKeepsOnlyTheStartOfEndlessOutput(t *testing.T) {
	output, err := Execute(context.Background(), Command{
		Program: script(t, `head -c 1000000 /dev/zero | tr '\0' x; head -c 1000000 /dev/zero | tr '\0' y >&2`),
		Limit:   10 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(output.Stdout) != maxOutputBytes || len(output.Stderr) != maxOutputBytes {
		t.Errorf("kept %d and %d bytes, want %d of each", len(output.Stdout), len(output.Stderr), maxOutputBytes)
	}
}

func TestExecuteStopsAProgramAndItsChildrenAtTheLimit(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "child-survived")
	started := time.Now()

	_, err := Execute(context.Background(), Command{
		// The child would write the marker long after the limit if it were left running
		Program: script(t, `(sleep 2; touch "$1") & sleep 60`), Arguments: []string{marker},
		Limit: 300 * time.Millisecond,
	})
	if err == nil || !strings.Contains(err.Error(), "did not finish within 300ms") {
		t.Fatalf("err = %v, want the limit", err)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Errorf("stopping took %v", elapsed)
	}
	time.Sleep(2500 * time.Millisecond)
	if _, err := os.Stat(marker); err == nil {
		t.Error("a child of the stopped program kept running")
	}
}

func TestExecuteRefusesAProgramThatIsNotAnAbsolutePath(t *testing.T) {
	if _, err := Execute(context.Background(), Command{Program: "sh", Limit: time.Second}); err == nil {
		t.Error("a program was looked up on the PATH")
	}
}

func TestTheSelectorIsRunWithItsDirectoriesAndItsAnswerParsed(t *testing.T) {
	var ran []Command
	selector := commandSelector{
		program: "/usr/local/lib/celestial/selector",
		flags:   []string{"--data=/data", "--run=/run/celestial"},
		run: func(_ context.Context, command Command) (Output, error) {
			ran = append(ran, command)
			return Output{Stdout: `{"schema":1,"current":"aa","previous":"bb","pending":"","tries":0,"bad":[],` +
				`"last_outcome":{"at":"2026-12-21T10:00:00Z","from":"bb","to":"aa","result":"installed","reason":""},` +
				`"running":{"id":"aa","dir":"/data/releases/aa","slot":"current","data_usable":true,"note":""},` +
				`"data_usable":true}` + "\n"}, nil
		},
	}

	status, err := selector.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if status.Current != "aa" || status.Previous != "bb" || !status.DataUsable || status.Running == nil ||
		status.Running.Directory != "/data/releases/aa" || status.Running.Slot != "current" ||
		status.LastOutcome == nil || status.LastOutcome.Result != "installed" {
		t.Errorf("status = %+v", status)
	}
	selector.Switch(context.Background(), "cc")
	selector.Rollback(context.Background(), "the panel never lit up")

	want := [][]string{
		{"--data=/data", "--run=/run/celestial", "status"},
		{"--data=/data", "--run=/run/celestial", "switch", "cc"},
		{"--data=/data", "--run=/run/celestial", "rollback", "--reason=the panel never lit up"},
	}
	for index, command := range ran {
		if strings.Join(command.Arguments, "\x00") != strings.Join(want[index], "\x00") ||
			command.Program != "/usr/local/lib/celestial/selector" {
			t.Errorf("ran %s %q, want arguments %q", command.Program, command.Arguments, want[index])
		}
	}
}

func TestASelectorRefusalIsReportedInItsOwnWords(t *testing.T) {
	path := script(t, `echo "selector: switch refused: a release is already pending" >&2; exit 1`)
	selector := commandSelector{program: path, run: Execute}

	err := selector.Switch(context.Background(), "cc")
	if err == nil || err.Error() != "selector: switch refused: a release is already pending" {
		t.Errorf("err = %v", err)
	}
}

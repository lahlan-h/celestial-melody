package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
)

// status is the JSON of `selector status` as the contract states it, written out here on its own so
// that a change of the program's types cannot change the contract unnoticed.
type status struct {
	Schema      int      `json:"schema"`
	Current     string   `json:"current"`
	Previous    string   `json:"previous"`
	Pending     string   `json:"pending"`
	Tries       int      `json:"tries"`
	Bad         []string `json:"bad"`
	LastOutcome *struct {
		At     string `json:"at"`
		From   string `json:"from"`
		To     string `json:"to"`
		Result string `json:"result"`
		Reason string `json:"reason"`
	} `json:"last_outcome"`
	Running *struct {
		ID         string `json:"id"`
		Dir        string `json:"dir"`
		Slot       string `json:"slot"`
		DataUsable bool   `json:"data_usable"`
		Note       string `json:"note"`
	} `json:"running"`
	DataUsable bool `json:"data_usable"`
}

var (
	firstID  = strings.Repeat("1", 64)
	secondID = strings.Repeat("2", 64)
)

const restartLog = "reset-failed celestial-*\nrestart --no-block celestial-select.service\n"

// device is the built selector with the directories of one device and a systemctl that only records.
type device struct {
	t            *testing.T
	binary       string
	data         string
	run          string
	factory      string
	systemctl    string
	systemctlLog string
}

func buildSelector(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "selector")
	output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput()
	if err != nil {
		t.Fatalf("build the selector: %v\n%s", err, output)
	}
	return binary
}

func newDevice(t *testing.T, binary string) *device {
	t.Helper()
	root := t.TempDir()
	d := &device{
		t:            t,
		binary:       binary,
		data:         filepath.Join(root, "data"),
		run:          filepath.Join(root, "run"),
		factory:      filepath.Join(root, "factory"),
		systemctl:    filepath.Join(root, "systemctl"),
		systemctlLog: filepath.Join(root, "systemctl.log"),
	}
	if err := os.MkdirAll(d.data, 0o755); err != nil {
		t.Fatal(err)
	}
	writeRelease(t, d.factory)
	stub := "#!/bin/sh\necho \"$*\" >> '" + d.systemctlLog + "'\n"
	if err := os.WriteFile(d.systemctl, []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	return d
}

func writeRelease(t *testing.T, directory string) {
	t.Helper()
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, program := range bundle.Programs {
		content := []byte("#!/bin/sh\necho " + program + " of " + filepath.Base(directory) + "\n")
		if err := os.WriteFile(filepath.Join(directory, program), content, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(directory, bundle.VersionName), []byte("1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := bundle.WriteManifest(directory); err != nil {
		t.Fatal(err)
	}
}

func (d *device) releaseDirectory(id string) string {
	return filepath.Join(d.data, "releases", id)
}

// selector runs the binary on this device, with extra flags and the verb as given.
func (d *device) selector(arguments ...string) (stdout, stderr string, exitCode int) {
	d.t.Helper()
	flags := []string{
		"--data=" + d.data, "--run=" + d.run, "--factory=" + d.factory, "--systemctl=" + d.systemctl,
		"--require-mount=false",
	}
	return d.raw(append(flags, arguments...)...)
}

func (d *device) raw(arguments ...string) (stdout, stderr string, exitCode int) {
	d.t.Helper()
	command := exec.Command(d.binary, arguments...)
	var out, errors bytes.Buffer
	command.Stdout, command.Stderr = &out, &errors
	err := command.Run()
	exit, isExit := err.(*exec.ExitError)
	if err != nil && !isExit {
		d.t.Fatalf("run the selector: %v", err)
	}
	if isExit {
		exitCode = exit.ExitCode()
	}
	return out.String(), errors.String(), exitCode
}

// succeed runs a verb that must exit 0 and returns what it wrote to stderr.
func (d *device) succeed(arguments ...string) string {
	d.t.Helper()
	_, stderr, exitCode := d.selector(arguments...)
	if exitCode != 0 {
		d.t.Fatalf("selector %s: exit %d: %s", strings.Join(arguments, " "), exitCode, stderr)
	}
	return stderr
}

// refused runs a verb that must exit 1 with one line on stderr holding the reason.
func (d *device) refused(reason string, arguments ...string) {
	d.t.Helper()
	stdout, stderr, exitCode := d.selector(arguments...)
	if exitCode != 1 {
		d.t.Fatalf("selector %s: exit %d, want 1: %s", strings.Join(arguments, " "), exitCode, stderr)
	}
	if stdout != "" || strings.Count(stderr, "\n") != 1 || !strings.Contains(stderr, reason) {
		d.t.Fatalf("selector %s: stdout %q, stderr %q; want one line on stderr containing %q",
			strings.Join(arguments, " "), stdout, stderr, reason)
	}
}

func (d *device) status() status {
	d.t.Helper()
	stdout, stderr, exitCode := d.selector("status")
	if exitCode != 0 {
		d.t.Fatalf("selector status: exit %d: %s", exitCode, stderr)
	}
	decoder := json.NewDecoder(strings.NewReader(stdout))
	decoder.DisallowUnknownFields()
	var decoded status
	if err := decoder.Decode(&decoded); err != nil {
		d.t.Fatalf("selector status printed %q: %v", stdout, err)
	}
	if strings.Count(stdout, "\n") != 1 || decoded.Schema != 1 || decoded.Bad == nil {
		d.t.Fatalf("selector status printed %q; want one line, schema 1 and a bad list", stdout)
	}
	return decoded
}

// startGeneration runs `select` as the select unit would and checks that the symlink, select.json
// and `status` agree on the slot and release expected.
func (d *device) startGeneration(slot, id string) {
	d.t.Helper()
	stderr := d.succeed("select")
	if !strings.Contains(stderr, "chose slot "+slot+" ("+id+")") || strings.Count(stderr, "\n") != 1 {
		d.t.Fatalf("select logged %q; want one line saying it chose slot %s (%s)", stderr, slot, id)
	}

	directory := d.factory
	if id != "factory" {
		directory = d.releaseDirectory(id)
	}
	target, err := os.Readlink(filepath.Join(d.run, "current"))
	if err != nil || target != directory {
		d.t.Fatalf("the symlink points at %q, %v; want %s", target, err, directory)
	}
	// The units start programs through the symlink
	if output, err := exec.Command(filepath.Join(d.run, "current", "app")).Output(); err != nil ||
		string(output) != "app of "+filepath.Base(directory)+"\n" {
		d.t.Fatalf("starting the app through the symlink gave %q, %v", output, err)
	}

	running := d.status().Running
	if running == nil || running.Slot != slot || running.ID != id || running.Dir != directory {
		d.t.Fatalf("status says %+v is running; want slot %s, release %s in %s", running, slot, id, directory)
	}
}

// restarts returns what systemctl was asked since the last call, and forgets it.
func (d *device) restarts() string {
	d.t.Helper()
	content, err := os.ReadFile(d.systemctlLog)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		d.t.Fatal(err)
	}
	os.Remove(d.systemctlLog)
	return string(content)
}

func (d *device) expectRestart(after string) {
	d.t.Helper()
	if asked := d.restarts(); asked != restartLog {
		d.t.Fatalf("after %s systemctl was asked %q, want %q", after, asked, restartLog)
	}
}

func (d *device) expectNoRestart(after string) {
	d.t.Helper()
	if asked := d.restarts(); asked != "" {
		d.t.Fatalf("after %s systemctl was asked %q, want nothing", after, asked)
	}
}

func TestTheWholeLifeOfADeviceThroughTheCommandLine(t *testing.T) {
	d := newDevice(t, buildSelector(t))

	// A fresh device has no state and runs the factory release
	d.startGeneration("factory", "factory")
	if fresh := d.status(); fresh.Current != "" || fresh.Pending != "" || !fresh.DataUsable || fresh.LastOutcome != nil {
		t.Fatalf("status of a fresh device: %+v", fresh)
	}
	d.expectNoRestart("select")

	// The first release: switch, the generation restarts, select picks it as pending, commit keeps it
	writeRelease(t, d.releaseDirectory(firstID))
	d.succeed("switch", firstID)
	d.expectRestart("switch")
	if switched := d.status(); switched.Pending != firstID || switched.Tries != 2 {
		t.Fatalf("status after the switch: %+v", switched)
	}
	d.startGeneration("pending", firstID)
	if started := d.status(); started.Tries != 1 {
		t.Fatalf("the generation spent %d tries, want 1 of 2", 2-started.Tries)
	}
	d.succeed("commit")
	d.expectNoRestart("commit")
	committed := d.status()
	if committed.Current != firstID || committed.Previous != "" || committed.Pending != "" || committed.Tries != 0 ||
		committed.LastOutcome == nil || committed.LastOutcome.Result != "installed" || committed.LastOutcome.To != firstID {
		t.Fatalf("status after the commit: %+v (outcome %+v)", committed, committed.LastOutcome)
	}
	if _, err := time.Parse(time.RFC3339, committed.LastOutcome.At); err != nil {
		t.Fatalf("the outcome's time %q is not RFC 3339", committed.LastOutcome.At)
	}
	d.startGeneration("current", firstID)

	// A second release that nothing confirms: the deadline rolls it back
	writeRelease(t, d.releaseDirectory(secondID))
	d.succeed("switch", secondID)
	d.expectRestart("switch")
	d.refused("already pending", "switch", firstID)
	d.startGeneration("pending", secondID)
	d.succeed("deadline")
	d.expectRestart("deadline")
	rolledBack := d.status()
	if rolledBack.Current != firstID || rolledBack.Pending != "" || rolledBack.LastOutcome.Result != "rolled_back" ||
		rolledBack.LastOutcome.Reason != "did not confirm within 3 minutes" ||
		rolledBack.LastOutcome.From != firstID || rolledBack.LastOutcome.To != secondID {
		t.Fatalf("status after the deadline: %+v (outcome %+v)", rolledBack, rolledBack.LastOutcome)
	}
	d.startGeneration("current", firstID)
	d.succeed("deadline")
	d.expectNoRestart("a deadline with nothing pending")
	d.refused("no release is pending", "commit")
	d.refused("no release is pending", "rollback", "--reason=nothing to roll back")
	d.expectNoRestart("refused verbs")

	// The first release has no previous one, so the way back from it is the factory release
	d.succeed("revert")
	d.expectRestart("revert to the factory release")
	d.startGeneration("factory", "factory")
	d.refused("there is no release to go back to", "revert")
	d.succeed("switch", firstID)
	d.expectRestart("switch")
	d.startGeneration("pending", firstID)
	d.succeed("commit")
	d.startGeneration("current", firstID)

	// The second release again, confirmed this time, so that there is a previous release to revert to
	d.succeed("switch", secondID)
	d.expectRestart("switch")
	d.startGeneration("pending", secondID)
	d.succeed("commit")
	d.startGeneration("current", secondID)
	if kept := d.status(); kept.Current != secondID || kept.Previous != firstID {
		t.Fatalf("status after the second commit: %+v", kept)
	}

	// Revert
	d.succeed("revert")
	d.expectRestart("revert")
	reverted := d.status()
	if reverted.Current != firstID || reverted.Previous != secondID || reverted.LastOutcome.Result != "installed" ||
		reverted.LastOutcome.Reason != "reverted by the user" {
		t.Fatalf("status after the revert: %+v (outcome %+v)", reverted, reverted.LastOutcome)
	}
	d.startGeneration("current", firstID)

	// A unit of the current release keeps failing: the previous release takes over, then the factory
	d.succeed("fallback", "celestial-app.service")
	d.expectRestart("fallback on current")
	if marked := d.status(); !reflect.DeepEqual(marked.Bad, []string{firstID}) {
		t.Fatalf("bad after the fallback: %q", marked.Bad)
	}
	d.startGeneration("previous", secondID)
	d.succeed("fallback", "celestial-panel.service")
	d.expectRestart("fallback on previous")
	d.startGeneration("factory", "factory")
	if note := d.status().Running.Note; !strings.Contains(note, "is marked bad") {
		t.Fatalf("the note of the factory generation is %q, want it to say the releases are marked bad", note)
	}

	// A unit of the factory release keeps failing: nothing is below it, so wait and start again
	started := time.Now()
	stderr := d.succeed("--fallback-wait=400ms", "fallback", "celestial-app.service")
	if waited := time.Since(started); waited < 400*time.Millisecond {
		t.Fatalf("fallback on the factory release returned after %v, want a wait of 400 ms", waited)
	}
	want := "reset-failed celestial-app.service\nstart --no-block celestial-app.service\n"
	if asked := d.restarts(); asked != want {
		t.Fatalf("after fallback on factory systemctl was asked %q, want only the unit started: %q", asked, want)
	}
	if !strings.Contains(stderr, "nothing below the factory release") {
		t.Fatalf("fallback on the factory release logged %q", stderr)
	}
	d.startGeneration("factory", "factory")

	// A release marked bad gets another try when it is switched to again; a rollback marks it bad once more
	d.succeed("switch", secondID)
	d.expectRestart("switch")
	d.startGeneration("pending", secondID)
	d.succeed("rollback", "--reason=the dashboard did not answer")
	d.expectRestart("rollback")
	final := d.status()
	if final.Pending != "" || final.LastOutcome.Result != "rolled_back" ||
		final.LastOutcome.Reason != "the dashboard did not answer" ||
		!reflect.DeepEqual(final.Bad, []string{firstID, secondID}) {
		t.Fatalf("status after the rollback: %+v (outcome %+v)", final, final.LastOutcome)
	}
	d.startGeneration("factory", "factory")
}

func TestExitCodesTellSuccessRefusalAndWrongUsageApart(t *testing.T) {
	d := newDevice(t, buildSelector(t))

	stdout, _, exitCode := d.raw("--version")
	if exitCode != 0 || stdout != "dev\n" {
		t.Errorf("--version: exit %d, printed %q; want 0 and the version", exitCode, stdout)
	}

	for name, arguments := range map[string][]string{
		"no verb":                         {},
		"an unknown verb":                 {"install"},
		"an unknown flag":                 {"--nonsense", "select"},
		"a flag after the verb":           {"select", "--run=/tmp/elsewhere"},
		"select with an argument":         {"select", "now"},
		"status with an argument":         {"status", "all"},
		"commit with an argument":         {"commit", firstID},
		"revert with an argument":         {"revert", firstID},
		"deadline with an argument":       {"deadline", "now"},
		"switch without an id":            {"switch"},
		"switch with two ids":             {"switch", firstID, secondID},
		"fallback without a unit":         {"fallback"},
		"fallback with an empty unit":     {"fallback", ""},
		"rollback without a reason":       {"rollback"},
		"rollback with an empty reason":   {"rollback", "--reason="},
		"rollback with a bare reason":     {"rollback", "it broke"},
		"rollback with an unknown flag":   {"rollback", "--why=it broke"},
		"require-mount that is no bool":   {"--require-mount=maybe", "select"},
		"a fallback wait that is no time": {"--fallback-wait=soon", "fallback", "celestial-app.service"},
	} {
		stdout, stderr, exitCode := d.selector(arguments...)
		if exitCode != 2 || stdout != "" || !strings.Contains(stderr, "usage: selector") {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want exit 2 and the usage on stderr", name, exitCode, stdout, stderr)
		}
	}
	if asked := d.restarts(); asked != "" || len(mustReadDirectory(t, d.data)) != 0 {
		t.Errorf("wrong usage must change nothing; systemctl was asked %q", asked)
	}

	d.refused("not 64 lowercase hex characters", "switch", "../../etc")
	d.refused("does not verify", "switch", firstID)
	d.refused("no release is pending", "commit")
	d.refused("no release is pending", "rollback", "--reason=why")
	d.refused("there is no release to go back to", "revert")
	if asked := d.restarts(); asked != "" {
		t.Errorf("refused verbs must restart nothing; systemctl was asked %q", asked)
	}
}

// TestWrongUsageIsReportedInProcess calls run directly. The tests above start the built program, which
// the Go test cache cannot see: without this call the test binary would hold none of the program's
// code, and a cached "ok" would outlive any change to it.
func TestWrongUsageIsReportedInProcess(t *testing.T) {
	var stdout, stderr bytes.Buffer

	exitCode := run([]string{"--run=" + filepath.Join(t.TempDir(), "run"), "install"}, &stdout, &stderr)

	if exitCode != 2 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "unknown verb install") {
		t.Fatalf("exit %d, stdout %q, stderr %q; want exit 2 and the unknown verb named", exitCode, &stdout, &stderr)
	}
}

func TestSelectFailsOnlyWhenItCannotWriteUnderRun(t *testing.T) {
	d := newDevice(t, buildSelector(t))
	if err := os.WriteFile(d.run, []byte("a file where the directory should be"), 0o644); err != nil {
		t.Fatal(err)
	}

	d.refused("select refused", "select")
}

func TestWithoutAMountedDataFilesystemTheFactoryReleaseRunsAndNothingIsWritten(t *testing.T) {
	d := newDevice(t, buildSelector(t))
	writeRelease(t, d.releaseDirectory(firstID))
	flags := []string{"--data=" + d.data, "--run=" + d.run, "--factory=" + d.factory, "--systemctl=" + d.systemctl}

	// --require-mount is true unless said otherwise, and a temporary directory is no mount point
	_, stderr, exitCode := d.raw(append(flags, "select")...)
	if exitCode != 0 || !strings.Contains(stderr, "chose slot factory") || !strings.Contains(stderr, "is not a mount point") {
		t.Fatalf("select: exit %d, %q; want the factory release because data is not a mount point", exitCode, stderr)
	}
	stdout, _, exitCode := d.raw(append(flags, "status")...)
	if exitCode != 0 || !strings.Contains(stdout, `"data_usable":false`) || !strings.Contains(stdout, `"slot":"factory"`) {
		t.Fatalf("status: exit %d, %q; want unusable data and the factory release running", exitCode, stdout)
	}
	_, stderr, exitCode = d.raw(append(flags, "switch", firstID)...)
	if exitCode != 1 || !strings.Contains(stderr, "the data filesystem is unusable") {
		t.Fatalf("switch: exit %d, %q; want a refusal because data is unusable", exitCode, stderr)
	}
	if _, err := os.Lstat(filepath.Join(d.data, "state")); err == nil {
		t.Fatal("a state directory was created on data that is not mounted")
	}
}

func mustReadDirectory(t *testing.T, directory string) []os.DirEntry {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

// Package release_test runs the step of the release workflow that decides what the devices are offered.
package release_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const stepName = "      - name: move stable to the release"

// stableStep returns the shell script of the step, as GitHub would run it.
func stableStep(t *testing.T) string {
	t.Helper()
	if _, err := os.Stat("../../.github"); os.IsNotExist(err) {
		t.Skip("the image build runs the tests without the workflows")
	}
	workflow, err := os.ReadFile("../../.github/workflows/release.yml")
	if err != nil {
		t.Fatal(err)
	}
	_, step, isThere := strings.Cut(string(workflow), stepName+"\n")
	if !isThere {
		t.Fatalf("the workflow has no step %q", strings.TrimSpace(stepName))
	}
	_, script, _ := strings.Cut(step, "        run: |\n")
	var lines []string
	for line := range strings.Lines(script) {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "          ") {
			break
		}
		lines = append(lines, strings.TrimPrefix(line, "          "))
	}
	return strings.Join(lines, "")
}

func TestOnlyTheNewestPlainVersionBecomesStable(t *testing.T) {
	const digest = "sha256:abc"
	cases := []struct {
		name, tag string
		tags      []string
		moves     bool
	}{
		{"the newest version", "v0.10.0", []string{"v0.9.0", "v0.10.0", "v0.2.3"}, true},
		{"an old version whose job runs again", "v0.9.0", []string{"v0.9.0", "v0.10.0"}, false},
		{"a release candidate", "v0.5.0-rc1", []string{"v0.4.0", "v0.5.0-rc1"}, false},
		{"the first tag of all, a release candidate", "v0.5.0-rc1", []string{"v0.5.0-rc1"}, false},
		{"the version that follows its release candidate", "v0.5.0", []string{"v0.4.0", "v0.5.0-rc1", "v0.5.0"}, true},
	}
	script := stableStep(t)
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			stand := func(name, content string) {
				if err := os.WriteFile(filepath.Join(directory, name), []byte("#!/bin/sh\n"+content+"\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			stand("git", "printf '0000\trefs/tags/%s\\n' "+strings.Join(test.tags, " "))
			stand("docker", `echo "$*" >> moved`)
			stand("updater", `echo "ok: $2 is release abc, version 1"`)

			command := exec.Command("bash", "--noprofile", "--norc", "-e", "-o", "pipefail", "-c", script)
			command.Dir = directory
			command.Env = []string{"PATH=" + directory + ":/usr/bin:/bin", "GITHUB_REF_NAME=" + test.tag,
				"IMAGE=registry.test/device", "DIGEST=" + digest}
			said, err := command.CombinedOutput()
			if err != nil {
				t.Fatalf("the step failed: %v\n%s", err, said)
			}

			moved, _ := os.ReadFile(filepath.Join(directory, "moved"))
			if isMoved := len(moved) > 0; isMoved != test.moves {
				t.Fatalf("stable moved: %v, want %v; the step said %s", isMoved, test.moves, said)
			}
			if test.moves && !strings.Contains(string(moved), "--tag registry.test/device:stable registry.test/device@"+digest) {
				t.Errorf("docker was asked for %q", moved)
			}
		})
	}
}

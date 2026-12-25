package release_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/releasenotes"
)

// releaseNotes runs dev/release-notes in a repository with the given changelog, whose VERSION file says 1.2.0.
func releaseNotes(t *testing.T, changelog string, arguments ...string) (stdout, stderr string, err error) {
	t.Helper()
	script, err := os.ReadFile("../../dev/release-notes")
	if os.IsNotExist(err) {
		t.Skip("the image build runs the tests without dev/")
	}
	if err != nil {
		t.Fatal(err)
	}
	repository := t.TempDir()
	if err := os.Mkdir(filepath.Join(repository, "dev"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"dev/release-notes": string(script), "VERSION": "1.2.0\n", "CHANGELOG.md": changelog,
	} {
		if err := os.WriteFile(filepath.Join(repository, name), []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	command := exec.Command(filepath.Join(repository, "dev/release-notes"), arguments...)
	var said strings.Builder
	command.Stderr = &said
	printed, err := command.Output()
	return string(printed), said.String(), err
}

const changelog = `# Changelog

- A bullet of no version.

## 1.2.0

- The first
  thing,	wrapped
  twice.
- Größe & "quotes" cost $5, or 100%.

- After a blank line.

## 1.1.0

- An older thing.
`

func TestTheNotesOfAVersionAreItsBullets(t *testing.T) {
	ofThisVersion := []string{
		"The first thing, wrapped twice.", `Größe & "quotes" cost $5, or 100%.`, "After a blank line.",
	}
	long := strings.Repeat("ö", 240)
	many := slices.Repeat([]string{"A thing."}, 12)
	for _, test := range []struct {
		name, changelog string
		arguments       []string
		want            []string
	}{
		{"the version of the VERSION file", changelog, nil, ofThisVersion},
		{"the version asked for, the last one", changelog, []string{"1.1.0"}, []string{"An older thing."}},
		{"a bullet as long as can be", "## 1.2.0\n- " + long + "\n", nil, []string{long}},
		{"as many bullets as can be", "## 1.2.0\n- " + strings.Join(many, "\n- ") + "\n", nil, many},
	} {
		t.Run(test.name, func(t *testing.T) {
			printed, said, err := releaseNotes(t, test.changelog, test.arguments...)
			if err != nil {
				t.Fatalf("%v: %s", err, said)
			}
			encoded, isOneLine := strings.CutSuffix(printed, "\n")
			if !isOneLine || strings.ContainsAny(encoded, "\n ") {
				t.Errorf("printed %q, want one line", printed)
			}
			notes, err := releasenotes.Decode(encoded)
			if err != nil || !slices.Equal(notes, test.want) {
				t.Errorf("notes = %q, %v, want %q", notes, err, test.want)
			}
		})
	}
}

func TestAVersionWithoutNotesADisplayCanShowIsRefused(t *testing.T) {
	for _, test := range []struct{ name, changelog, reason string }{
		{"no section", "## 1.2.0-rc1\n\n- A thing.\n", `no section "## 1.2.0"`},
		{"no bullets", "## 1.2.0\n\n## 1.1.0\n\n- An older thing.\n", "no bullets"},
		{"no bullets in the last section", "## 1.2.0\n", "no bullets"},
		{"words that are no bullet", "## 1.2.0\n\nA thing.\n", "not part of a bullet: A thing."},
		{"too many bullets", "## 1.2.0\n" + strings.Repeat("- A thing.\n", 13), "13 bullets"},
		{"a bullet that is too long", "## 1.2.0\n- " + strings.Repeat("ö", 241) + "\n", "241 characters"},
	} {
		t.Run(test.name, func(t *testing.T) {
			printed, said, err := releaseNotes(t, test.changelog)
			if err == nil || printed != "" || !strings.Contains(said, test.reason) {
				t.Errorf("printed %q and said %q (%v), want a failure about %q", printed, said, err, test.reason)
			}
		})
	}
}

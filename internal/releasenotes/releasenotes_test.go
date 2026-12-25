package releasenotes

import (
	"encoding/base64"
	"os"
	"slices"
	"strings"
	"testing"
)

func encode(lines ...string) string {
	return base64.StdEncoding.EncodeToString([]byte(strings.Join(lines, "\n")))
}

func TestNotesUpToTheLimitsAreRead(t *testing.T) {
	for name, notes := range map[string][]string{
		"one note":                        {"The display can now sing."},
		"accents and other scripts":       {"Größe, 星 and “quotes” – and 🎂."},
		"what a page could take for HTML": {"<b>Bold</b> & plain."},
		"as many and as long as can be":   slices.Repeat([]string{strings.Repeat("🎂", longestNote)}, mostNotes),
	} {
		got, err := Decode(encode(notes...))
		if err != nil || !slices.Equal(got, notes) {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
}

func TestAnythingElseIsNoNotesAndAReason(t *testing.T) {
	for name, test := range map[string]struct{ encoded, reason string }{
		"nothing":             {"", "no release notes"},
		"not base64":          {"What's new?", "not base64"},
		"too much to decode":  {strings.Repeat("A", longestEncoded+4), "the limit is"},
		"not UTF-8":           {encode("\xff\xfe"), "not UTF-8"},
		"too many":            {encode(slices.Repeat([]string{"A note."}, mostNotes+1)...), "13 release notes"},
		"too long":            {encode(strings.Repeat("a", longestNote+1)), "241 characters"},
		"an empty one":        {encode("A note.", "", "Another."), "note 2 is empty"},
		"a control character": {encode("A \x1b[31mred note."), "cannot be shown"},
		"a hidden character":  {encode("A note \u202ethat turns round."), "cannot be shown"},
	} {
		notes, err := Decode(test.encoded)
		if err == nil || !strings.Contains(err.Error(), test.reason) {
			t.Errorf("%s: err = %v, want it to contain %q", name, err, test.reason)
		}
		// nil would be null in the status, where the dashboard expects a list
		if notes == nil || len(notes) != 0 {
			t.Errorf("%s: notes = %#v, want an empty list", name, notes)
		}
	}
}

// The script that makes the notes cannot tell every character that a display refuses, so the image build, which sets
// RELEASE_NOTES, asks here.
func TestADisplayCanShowTheNotesOfTheReleaseBeingBuilt(t *testing.T) {
	encoded, isReleaseBuild := os.LookupEnv("RELEASE_NOTES")
	if !isReleaseBuild {
		t.Skip("only the image build sets RELEASE_NOTES")
	}
	if _, err := Decode(encoded); err != nil {
		t.Error(err)
	}
}

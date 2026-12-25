package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOnlySixtyFourLowercaseHexCharactersAreAReleaseID(t *testing.T) {
	cases := map[string]bool{
		idA: true,
		"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef": true,
		"":                           false,
		"factory":                    false,
		idA[:63]:                     false,
		idA + "a":                    false,
		strings.ToUpper(idA):         false,
		idA[:63] + "g":               false,
		idA[:63] + "/":               false,
		idA[:62] + "..":              false,
		idA[:63] + "\x00":            false,
		idA[:63] + "\n":              false,
		" " + idA[:63]:               false,
		"../" + idA[:61]:             false,
		strings.Repeat("é", 32):      false,
		strings.Repeat("\u0661", 64): false,
	}
	for id, want := range cases {
		if ValidID(id) != want {
			t.Errorf("ValidID(%q) = %v, want %v", id, !want, want)
		}
	}
}

func TestAStateSurvivesBeingWrittenAndRead(t *testing.T) {
	state := filled(State{
		Current: idB, Previous: idA, Pending: idC, Tries: 2, Bad: []string{idA},
		LastOutcome: &Outcome{At: testTime, From: idA, To: idB, Result: ResultInstalled, Reason: "a \"quoted\" reason"},
	})
	content, err := encodeState(state)
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := parseState(content)

	if err != nil || !sameState(parsed, state) {
		t.Fatalf("parsed %+v, %v; want %+v", parsed, err, state)
	}
}

func TestTheStateFileHasExactlyTheFieldsOfTheContract(t *testing.T) {
	content, err := encodeState(filled(State{
		Current: idB, Previous: idA, Pending: idC, Tries: 2, Bad: []string{idA},
		LastOutcome: &Outcome{At: testTime, From: idA, To: idB, Result: ResultInstalled, Reason: "why"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"schema":1,"current":"` + idB + `","previous":"` + idA + `","pending":"` + idC + `","tries":2,` +
		`"bad":["` + idA + `"],"last_outcome":{"at":"` + testTime + `","from":"` + idA + `","to":"` + idB + `",` +
		`"result":"installed","reason":"why"}}` + "\n"
	if string(content) != want {
		t.Fatalf("state file:\n%s\nwant:\n%s", content, want)
	}

	empty, err := encodeState(emptyState())
	if err != nil {
		t.Fatal(err)
	}
	wantEmpty := `{"schema":1,"current":"","previous":"","pending":"","tries":0,"bad":[],"last_outcome":null}` + "\n"
	if string(empty) != wantEmpty {
		t.Fatalf("empty state file:\n%s\nwant:\n%s", empty, wantEmpty)
	}
}

func TestUnknownFieldsAndAMissingBadListAreAccepted(t *testing.T) {
	parsed, err := parseState([]byte(`{"schema":1,"current":"` + idB + `","later":{"anything":[1,2]},"bad":null}`))

	if err != nil || !sameState(parsed, filled(State{Current: idB})) {
		t.Fatalf("parsed %+v, %v; want only current set", parsed, err)
	}
}

func TestAnythingButAWholeValidStateIsRefusedAndReadsAsTheEmptyState(t *testing.T) {
	valid, err := encodeState(tableState(statePendingTwoTries))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"an empty file":                    "",
		"only white space":                 " \n",
		"a truncated file":                 string(valid[:len(valid)/2]),
		"a file cut one byte short":        string(valid[:len(valid)-2]),
		"garbage":                          "\x00\xff\x13garbage{{{",
		"zero bytes":                       strings.Repeat("\x00", 512),
		"text after the object":            string(valid) + "x",
		"two objects":                      string(valid) + string(valid),
		"null":                             "null",
		"an array":                         `[1,2,3]`,
		"a string":                         `"current"`,
		"a number":                         `1`,
		"an object without schema":         `{"current":"` + idB + `"}`,
		"a schema from the future":         `{"schema":2,"current":"` + idB + `"}`,
		"a current that is a number":       `{"schema":1,"current":5}`,
		"a current that is an object":      `{"schema":1,"current":{}}`,
		"tries that are a string":          `{"schema":1,"tries":"2"}`,
		"tries with a fraction":            `{"schema":1,"tries":1.5}`,
		"negative tries":                   `{"schema":1,"pending":"` + idC + `","tries":-1}`,
		"more tries than a switch gives":   `{"schema":1,"pending":"` + idC + `","tries":3}`,
		"huge tries":                       `{"schema":1,"tries":99999999999999999999}`,
		"a bad list that is a string":      `{"schema":1,"bad":"` + idA + `"}`,
		"a bad list holding a number":      `{"schema":1,"bad":[1]}`,
		"a bad list holding a path":        `{"schema":1,"bad":["../../etc"]}`,
		"a bad list holding an empty id":   `{"schema":1,"bad":[""]}`,
		"an outcome that is a string":      `{"schema":1,"last_outcome":"installed"}`,
		"a current that is a path":         `{"schema":1,"current":"../../../etc"}`,
		"an absolute current":              `{"schema":1,"current":"/etc"}`,
		"a previous with upper case hex":   `{"schema":1,"previous":"` + strings.ToUpper(idA) + `"}`,
		"a pending one character short":    `{"schema":1,"pending":"` + idC[:63] + `","tries":2}`,
		"a pending with a slash inside":    `{"schema":1,"pending":"` + idC[:60] + `/../","tries":2}`,
		"a current with a zero byte":       `{"schema":1,"current":"` + idB[:63] + `\u0000"}`,
		"a current called factory":         `{"schema":1,"current":"factory"}`,
		"an id valid but for a line break": `{"schema":1,"current":"` + idB + `\n"}`,
	}

	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			parsed, err := parseState([]byte(content))

			if err == nil {
				t.Fatalf("accepted as %+v", parsed)
			}
			if !sameState(parsed, emptyState()) {
				t.Fatalf("a refused file must read as the empty state, got %+v", parsed)
			}
		})
	}
}

func TestReadingAMissingStateFileGivesTheEmptyStateWithoutAnError(t *testing.T) {
	for name, path := range map[string]string{
		"no file":      filepath.Join(t.TempDir(), "release.json"),
		"no directory": filepath.Join(t.TempDir(), "state", "release.json"),
	} {
		state, err := readState(path)
		if err != nil || !sameState(state, emptyState()) {
			t.Errorf("%s: got %+v, %v; want the empty state and no error", name, state, err)
		}
	}
}

func TestReadingAnUnreadableStateFileGivesTheEmptyStateAndTheFault(t *testing.T) {
	directory := t.TempDir()
	asDirectory := filepath.Join(directory, "a-directory")
	if err := os.Mkdir(asDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	underAFile := filepath.Join(directory, "a-file", "release.json")
	if err := os.WriteFile(filepath.Join(directory, "a-file"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	valid, _ := encodeState(tableState(stateOnlyCurrent))
	oversized := filepath.Join(directory, "oversized")
	if err := os.WriteFile(oversized, append(valid, []byte(strings.Repeat(" ", maxStateBytes))...), 0o644); err != nil {
		t.Fatal(err)
	}

	for name, path := range map[string]string{
		"a directory in its place":             asDirectory,
		"a file where its directory should be": underAFile,
		"a file larger than any state":         oversized,
	} {
		state, err := readState(path)
		if err == nil || !sameState(state, emptyState()) {
			t.Errorf("%s: got %+v, %v; want the empty state and an error", name, state, err)
		}
	}
}

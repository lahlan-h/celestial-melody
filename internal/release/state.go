// Package release is the logic of the frozen selector: the release state file, the facts a decision
// depends on, one pure decision function per verb, and the code that applies a decision to the disk.
package release

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

const (
	stateSchema = 1
	// A pending release gets this many generations to confirm itself.
	pendingTries = 2
	// The real file is a few hundred bytes; the cap keeps a damaged filesystem from filling the memory.
	maxStateBytes = 64 << 10

	// ResultInstalled and ResultRolledBack are the two results an Outcome can record.
	ResultInstalled  = "installed"
	ResultRolledBack = "rolled_back"
)

// Outcome records how the last change of release ended.
type Outcome struct {
	At     string `json:"at"`
	From   string `json:"from"`
	To     string `json:"to"`
	Result string `json:"result"`
	Reason string `json:"reason"`
}

// State is the content of release.json. Every id is empty or a valid release id.
type State struct {
	Schema      int      `json:"schema"`
	Current     string   `json:"current"`
	Previous    string   `json:"previous"`
	Pending     string   `json:"pending"`
	Tries       int      `json:"tries"`
	Bad         []string `json:"bad"`
	LastOutcome *Outcome `json:"last_outcome"`
}

// ValidID reports whether id is 64 lowercase hex characters, the only text a release path is built from.
func ValidID(id string) bool {
	if len(id) != 64 {
		return false
	}
	for _, character := range []byte(id) {
		isDigit := character >= '0' && character <= '9'
		isLowerHex := character >= 'a' && character <= 'f'
		if !isDigit && !isLowerHex {
			return false
		}
	}
	return true
}

func emptyState() State {
	return State{Schema: stateSchema, Bad: []string{}}
}

func (state State) isBad(id string) bool {
	for _, bad := range state.Bad {
		if bad == id {
			return true
		}
	}
	return false
}

// badWithout returns a new list, so that a decision never changes the state it was given.
func (state State) badWithout(id string) []string {
	remaining := []string{}
	for _, bad := range state.Bad {
		if bad != id {
			remaining = append(remaining, bad)
		}
	}
	return remaining
}

// parseState accepts only what this program itself writes. Anything else is an error, because a file
// that is partly wrong cannot be trusted for the rest.
func parseState(content []byte) (State, error) {
	var state State
	if err := json.Unmarshal(content, &state); err != nil {
		return emptyState(), fmt.Errorf("it is not the expected JSON: %w", err)
	}
	if state.Schema != stateSchema {
		return emptyState(), fmt.Errorf("its schema is %d, not %d", state.Schema, stateSchema)
	}
	for _, id := range []string{state.Current, state.Previous, state.Pending} {
		if id != "" && !ValidID(id) {
			return emptyState(), errors.New("it names a release id that is not 64 hex characters")
		}
	}
	for _, id := range state.Bad {
		if !ValidID(id) {
			return emptyState(), errors.New("its bad list names an id that is not 64 hex characters")
		}
	}
	if state.Tries < 0 || state.Tries > pendingTries {
		return emptyState(), fmt.Errorf("its tries count is %d", state.Tries)
	}

	if state.Bad == nil {
		state.Bad = []string{}
	}
	return state, nil
}

// readState returns the state on disk. A missing file is the empty state. An unusable file is the
// empty state too, returned together with what is wrong with it.
func readState(path string) (State, error) {
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return emptyState(), nil
	}
	if err != nil {
		return emptyState(), err
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, maxStateBytes+1))
	if err != nil {
		return emptyState(), err
	}
	if len(content) > maxStateBytes {
		return emptyState(), fmt.Errorf("it is larger than %d bytes", maxStateBytes)
	}
	return parseState(content)
}

func encodeState(state State) ([]byte, error) {
	content, err := json.Marshal(state)
	if err != nil {
		return nil, fmt.Errorf("encode the release state: %w", err)
	}
	return append(content, '\n'), nil
}

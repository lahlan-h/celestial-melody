// Package releasenotes reads what a release brings, in the form that dev/release-notes gives it: one note to a line,
// and all of it in base64. The app carries its own notes so, and the image of a release has them in a label.
package releasenotes

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The limits are those of dev/release-notes.
const (
	mostNotes   = 12
	longestNote = 240

	// A note's line ends with a line break, and base64 makes four characters of three bytes
	longestEncoded = (mostNotes*(longestNote*utf8.UTFMax+1) + 2) / 3 * 4
)

// Decode returns the notes. Next to an error, which says why there are none to show, it returns an empty list and never
// nil. That is a reason for a line in the journal and for nothing else: releases up to 0.5.1 have no notes.
func Decode(encoded string) ([]string, error) {
	none := []string{}
	if encoded == "" {
		return none, errors.New("there are no release notes")
	}
	if len(encoded) > longestEncoded {
		return none, fmt.Errorf("the release notes are %d bytes; the limit is %d", len(encoded), longestEncoded)
	}
	text, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return none, fmt.Errorf("the release notes are not base64: %w", err)
	}
	if !utf8.Valid(text) {
		return none, errors.New("the release notes are not UTF-8")
	}

	notes := strings.Split(string(text), "\n")
	if len(notes) > mostNotes {
		return none, fmt.Errorf("there are %d release notes; the limit is %d", len(notes), mostNotes)
	}
	for index, note := range notes {
		if strings.TrimSpace(note) == "" {
			return none, fmt.Errorf("release note %d is empty", index+1)
		}
		if length := utf8.RuneCountInString(note); length > longestNote {
			return none, fmt.Errorf("release note %d has %d characters; the limit is %d", index+1, length, longestNote)
		}
		if strings.ContainsFunc(note, func(character rune) bool { return !unicode.IsGraphic(character) }) {
			return none, fmt.Errorf("release note %d has a character that cannot be shown", index+1)
		}
	}
	return notes, nil
}

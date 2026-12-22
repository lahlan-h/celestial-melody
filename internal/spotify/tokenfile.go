package spotify

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lahlan-h/celestial-melody/internal/atomicfile"
)

const (
	// FileName is the file inside the data directory that keeps the login.
	FileName = "spotify.json"

	refreshTokenField = "refresh_token"
	damagedSuffix     = ".corrupt"
	maximumFileBytes  = 64 << 10
)

// tokenFile keeps the refresh token on the card.
type tokenFile struct {
	path string
	// newerFields are what a newer version of the app stored beside the token. They are written back.
	newerFields map[string]json.RawMessage
}

// read returns the saved refresh token, or "" when there is none. A file that makes no sense is set aside
// and reported.
func (f *tokenFile) read() (string, error) {
	file, err := os.Open(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, maximumFileBytes+1))
	if err != nil {
		return "", err
	}

	var fields map[string]json.RawMessage
	var refreshToken string
	if len(content) > maximumFileBytes {
		err = fmt.Errorf("it is larger than %d bytes", maximumFileBytes)
	} else if err = json.Unmarshal(content, &fields); err == nil {
		err = json.Unmarshal(fields[refreshTokenField], &refreshToken)
	}
	if err == nil && refreshToken == "" {
		err = errors.New("it holds no refresh token")
	}
	if err != nil {
		return "", errors.Join(err, os.Rename(f.path, f.path+damagedSuffix))
	}

	delete(fields, refreshTokenField)
	f.newerFields = fields
	return refreshToken, nil
}

func (f *tokenFile) write(refreshToken string) error {
	fields := map[string]any{}
	for name, value := range f.newerFields {
		fields[name] = value
	}
	fields[refreshTokenField] = refreshToken

	content, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(f.path, append(content, '\n'), 0o600)
}

// remove forgets the token, along with a damaged file that may still hold one.
func (f *tokenFile) remove() error {
	removedAny := false
	for _, path := range []string{f.path, f.path + damagedSuffix} {
		err := os.Remove(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		removedAny = removedAny || err == nil
	}
	f.newerFields = nil
	if !removedAny {
		return nil
	}
	return atomicfile.SyncDirectory(filepath.Dir(f.path))
}

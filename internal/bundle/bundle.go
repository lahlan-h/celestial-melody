// Package bundle describes a release directory: the three programs, and the MANIFEST that lists every
// file with its size and SHA-256 so a short or damaged directory is never started.
package bundle

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/lahlan-h/celestial-melody/internal/atomicfile"
)

const (
	// ManifestName lists every other file of the release as "<sha256> <size> <name>" lines.
	ManifestName = "MANIFEST"
	// VersionName holds the release's version, as shown on the dashboard.
	VersionName = "VERSION"
	// DigestName holds the registry digest the release was installed from. The installer writes it, so
	// the MANIFEST does not list it.
	DigestName = "DIGEST"
)

// Programs are the executables every release must hold.
var Programs = []string{"app", "panel", "updater"}

// Entry is one file of a release.
type Entry struct {
	Name   string
	Size   int64
	SHA256 string
}

// WriteManifest lists every file in the release directory into its MANIFEST. A release is flat: a
// subdirectory is an error.
func WriteManifest(directory string) error {
	files, err := os.ReadDir(directory)
	if err != nil {
		return fmt.Errorf("list %s: %w", directory, err)
	}

	var lines strings.Builder
	for _, file := range files {
		name := file.Name()
		if name == ManifestName || name == DigestName {
			continue
		}
		if !file.Type().IsRegular() {
			return fmt.Errorf("%s in %s is not a regular file", name, directory)
		}
		if strings.ContainsAny(name, " \n") {
			return fmt.Errorf("file name %q in %s holds a space or line break", name, directory)
		}

		hash, size, err := hashFile(filepath.Join(directory, name))
		if err != nil {
			return err
		}
		fmt.Fprintf(&lines, "%s %d %s\n", hash, size, name)
	}

	return atomicfile.Write(filepath.Join(directory, ManifestName), []byte(lines.String()), 0o644)
}

// ReadManifest returns the files the release's MANIFEST lists, sorted by name.
func ReadManifest(directory string) ([]Entry, error) {
	manifest, err := os.Open(filepath.Join(directory, ManifestName))
	if err != nil {
		return nil, fmt.Errorf("open manifest: %w", err)
	}
	defer manifest.Close()

	var entries []Entry
	lines := bufio.NewScanner(manifest)
	for lines.Scan() {
		fields := strings.Split(lines.Text(), " ")
		if len(fields) != 3 {
			return nil, fmt.Errorf("manifest line %q is not \"<sha256> <size> <name>\"", lines.Text())
		}

		hash, name := fields[0], fields[2]
		size, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || size < 0 {
			return nil, fmt.Errorf("manifest line %q has an invalid size", lines.Text())
		}
		if decoded, err := hex.DecodeString(hash); err != nil || len(decoded) != sha256.Size {
			return nil, fmt.Errorf("manifest line %q has an invalid SHA-256", lines.Text())
		}
		// A name is only ever a file directly inside the release
		if name == "" || name != filepath.Base(name) || name == "." || name == ".." {
			return nil, fmt.Errorf("manifest names %q, which is not a file inside the release", name)
		}

		entries = append(entries, Entry{Name: name, Size: size, SHA256: hash})
	}
	if err := lines.Err(); err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}

	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries, nil
}

// VerifySizes checks that the release holds every listed file at its listed size and every program as
// an executable. It reads no file contents, so it is cheap enough to run at every boot.
func VerifySizes(directory string) error {
	_, err := verify(directory, false)
	return err
}

// VerifyHashes checks what VerifySizes checks, and that every file's content matches its SHA-256.
func VerifyHashes(directory string) error {
	_, err := verify(directory, true)
	return err
}

// ReadVersion returns the version a release directory says it is.
func ReadVersion(directory string) (string, error) {
	return readTrimmed(filepath.Join(directory, VersionName))
}

// ReadDigest returns the registry digest a release directory was installed from.
func ReadDigest(directory string) (string, error) {
	return readTrimmed(filepath.Join(directory, DigestName))
}

func verify(directory string, withHashes bool) ([]Entry, error) {
	entries, err := ReadManifest(directory)
	if err != nil {
		return nil, err
	}

	listed := map[string]bool{}
	for _, entry := range entries {
		listed[entry.Name] = true
		path := filepath.Join(directory, entry.Name)

		info, err := os.Lstat(path)
		if err != nil {
			return nil, fmt.Errorf("release file %s: %w", entry.Name, err)
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("release file %s is not a regular file", entry.Name)
		}
		if info.Size() != entry.Size {
			return nil, fmt.Errorf("release file %s is %d bytes, the manifest says %d", entry.Name, info.Size(), entry.Size)
		}

		if withHashes {
			hash, _, err := hashFile(path)
			if err != nil {
				return nil, err
			}
			if hash != entry.SHA256 {
				return nil, fmt.Errorf("release file %s does not match its SHA-256", entry.Name)
			}
		}
	}

	for _, program := range append([]string{VersionName}, Programs...) {
		if !listed[program] {
			return nil, fmt.Errorf("the manifest does not list %s", program)
		}
	}
	for _, program := range Programs {
		info, err := os.Stat(filepath.Join(directory, program))
		if err != nil {
			return nil, fmt.Errorf("release program %s: %w", program, err)
		}
		if info.Mode().Perm()&0o111 == 0 {
			return nil, fmt.Errorf("release program %s is not executable", program)
		}
	}

	return entries, nil
}

func hashFile(path string) (hash string, size int64, err error) {
	file, err := os.Open(path)
	if err != nil {
		return "", 0, fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()

	hasher := sha256.New()
	size, err = io.Copy(hasher, file)
	if err != nil {
		return "", 0, fmt.Errorf("read %s: %w", path, err)
	}
	return hex.EncodeToString(hasher.Sum(nil)), size, nil
}

func readTrimmed(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	value := strings.TrimSpace(string(content))
	if value == "" {
		return "", errors.New(path + " is empty")
	}
	return value, nil
}

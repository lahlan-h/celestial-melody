package updater

import (
	"archive/tar"
	"bytes"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/registry/registrytest"
)

func releaseEntries() []registrytest.Entry {
	return registrytest.ReleaseEntries(map[string][]byte{
		"app": []byte("app"), "panel": []byte("panel"), "updater": []byte("updater"),
		"VERSION": []byte("1.1.0\n"), "MANIFEST": []byte("manifest\n"),
	})
}

// unpackInto unpacks into a fresh directory with the real file creation and returns the directory.
func unpackInto(t *testing.T, layer []byte, limit int64) (string, error) {
	t.Helper()
	directory := t.TempDir()
	create := func(name string, permissions os.FileMode) (io.WriteCloser, error) {
		return diskFiles{}.CreateNew(filepath.Join(directory, name), permissions)
	}
	return directory, unpack(bytes.NewReader(layer), limit, create)
}

func TestUnpackWritesTheReleaseFilesWithFixedModes(t *testing.T) {
	entries := releaseEntries()
	// Whatever modes the archive carries, the device decides
	for index := range entries {
		entries[index].Header.Mode = 0o4777
	}

	directory, err := unpackInto(t, registrytest.Gzip(registrytest.Tar(entries...)), maxUnpackedBytes)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]os.FileMode{"app": 0o755, "panel": 0o755, "updater": 0o755,
		"VERSION": 0o644, "MANIFEST": 0o644} {
		info, err := os.Lstat(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode() != want {
			t.Errorf("%s has mode %v, want %v", name, info.Mode(), want)
		}
	}
	if content, _ := os.ReadFile(filepath.Join(directory, "VERSION")); string(content) != "1.1.0\n" {
		t.Errorf("VERSION holds %q", content)
	}
}

func TestUnpackAcceptsZeroPaddingAfterTheArchive(t *testing.T) {
	padded := append(registrytest.Tar(releaseEntries()...), make([]byte, 10240)...)
	if _, err := unpackInto(t, registrytest.Gzip(padded), maxUnpackedBytes); err != nil {
		t.Fatal(err)
	}
}

func TestUnpackRefusesEverythingThatIsNotExactlyARelease(t *testing.T) {
	with := func(extra ...registrytest.Entry) []byte {
		return registrytest.Gzip(registrytest.Tar(append(releaseEntries(), extra...)...))
	}
	special := func(typeflag byte, name, target string) registrytest.Entry {
		return registrytest.Entry{Header: tar.Header{Typeflag: typeflag, Name: name, Linkname: target, Mode: 0o644}}
	}
	without := func(name string) []registrytest.Entry {
		var kept []registrytest.Entry
		for _, entry := range releaseEntries() {
			if entry.Header.Name != name {
				kept = append(kept, entry)
			}
		}
		return kept
	}
	tarBytes := registrytest.Tar(releaseEntries()...)

	cases := []struct {
		name   string
		layer  []byte
		reason string
	}{
		{"a file outside release/", with(registrytest.File("etc/passwd", []byte("x"), 0o644)), "not part of a release"},
		{"an absolute path", with(registrytest.File("/release/app2", []byte("x"), 0o644)), "not part of a release"},
		{"an absolute path to an allowed name", registrytest.Gzip(registrytest.Tar(
			append(without("release/app"), registrytest.File("/release/app", []byte("x"), 0o755))...)),
			"not part of a release"},
		{"a dot-dot component", with(registrytest.File("release/../release/extra", []byte("x"), 0o644)),
			"not part of a release"},
		{"a dot-dot path to an allowed name", registrytest.Gzip(registrytest.Tar(
			append(without("release/app"), registrytest.File("release/../release/app", []byte("x"), 0o755))...)),
			"not part of a release"},
		{"a leading ./", registrytest.Gzip(registrytest.Tar(
			append(without("release/app"), registrytest.File("./release/app", []byte("x"), 0o755))...)),
			"not part of a release"},
		{"a file in a subdirectory", with(registrytest.File("release/sub/app", []byte("x"), 0o644)),
			"not part of a release"},
		{"a name that is not on the list", with(registrytest.File("release/DIGEST", []byte("x"), 0o644)),
			"not part of a release"},
		{"another directory", with(registrytest.Directory("release/sub/")), "a directory"},
		{"the release directory twice", with(registrytest.Directory("release/")), "a directory"},
		{"a symbolic link", with(special(tar.TypeSymlink, "release/link", "/etc/shadow")), "a symbolic link"},
		{"a symbolic link named like a program", registrytest.Gzip(registrytest.Tar(
			append(without("release/app"), special(tar.TypeSymlink, "release/app", "/bin/sh"))...)), "a symbolic link"},
		{"a hard link", with(special(tar.TypeLink, "release/link", "release/app")), "a hard link"},
		{"a device", with(special(tar.TypeChar, "release/null", "")), "a device or pipe"},
		{"a pipe", with(special(tar.TypeFifo, "release/pipe", "")), "a device or pipe"},
		{"the same file twice", with(registrytest.File("release/app", []byte("other"), 0o755)), "holds app twice"},
		{"a missing file", registrytest.Gzip(registrytest.Tar(without("release/VERSION")...)), "has no VERSION"},
		{"an empty archive", registrytest.Gzip(registrytest.Tar()), "has no MANIFEST, VERSION, app, panel, updater"},
		{"data after the end of the tar archive", registrytest.Gzip(append(append([]byte{}, tarBytes...), "junk"...)),
			"after the end of its tar archive"},
		{"a second gzip member", append(registrytest.Gzip(tarBytes), registrytest.Gzip(tarBytes)...),
			"after the end of its gzip archive"},
		{"bytes after the gzip archive", append(registrytest.Gzip(tarBytes), 0), "after the end of its gzip archive"},
		{"a plain tar archive", tarBytes, "not a gzip archive"},
		{"a gzip of something else", registrytest.Gzip([]byte(strings.Repeat("not a tar archive ", 100))),
			"not a valid tar archive"},
		{"a gzip cut short", registrytest.Gzip(tarBytes)[:40], "tar archive"},
		{"nothing at all", nil, "not a gzip archive"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			_, err := unpackInto(t, test.layer, maxUnpackedBytes)
			if err == nil {
				t.Fatal("the layer was accepted")
			}
			if !strings.Contains(err.Error(), test.reason) {
				t.Errorf("reason = %q, want it to contain %q", err, test.reason)
			}
		})
	}
}

func TestUnpackStopsAtTheSizeLimits(t *testing.T) {
	const limit = 64 << 10
	big := func(size int) []registrytest.Entry {
		entries := releaseEntries()
		for index := range entries {
			if entries[index].Header.Name == "release/panel" {
				entries[index] = registrytest.File("release/panel", make([]byte, size), 0o755)
			}
		}
		return entries
	}

	cases := []struct {
		name   string
		layer  []byte
		reason string
	}{
		{"one file larger than the limit", registrytest.Gzip(registrytest.Tar(big(limit + 1)...)), "unpacks to more than"},
		{"files that together pass the limit", registrytest.Gzip(registrytest.Tar(big(limit - 10)...)),
			"unpacks to more than"},
		// A few kilobytes of download that inflate without end: stopped by the count of inflated
		// bytes, because no tar header announces padding
		{"endless padding after the archive", registrytest.Gzip(append(registrytest.Tar(releaseEntries()...),
			make([]byte, limit+tarOverheadBytes+1)...)), "more data than a release can hold"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			directory, err := unpackInto(t, test.layer, limit)
			if err == nil || !strings.Contains(err.Error(), test.reason) {
				t.Fatalf("err = %v, want it to contain %q", err, test.reason)
			}
			var written int64
			entries, _ := os.ReadDir(directory)
			for _, entry := range entries {
				info, _ := entry.Info()
				written += info.Size()
			}
			if written > limit {
				t.Errorf("%d bytes were written, more than the limit of %d", written, limit)
			}
		})
	}

	if _, err := unpackInto(t, registrytest.Gzip(registrytest.Tar(big(limit-100)...)), limit); err != nil {
		t.Errorf("a release just within the limit was refused: %v", err)
	}
}

func TestUnpackIsNotFooledByASizeThatOverflowsTheTotal(t *testing.T) {
	var archive bytes.Buffer
	writer := tar.NewWriter(&archive)
	writer.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: "release/app", Size: 3, Mode: 0o755})
	writer.Write([]byte("app"))
	// Its content never comes: the size alone has to be refused
	writer.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: "release/panel", Size: math.MaxInt64})

	_, err := unpackInto(t, registrytest.Gzip(archive.Bytes()), maxUnpackedBytes)

	if err == nil || !strings.Contains(err.Error(), "unpacks to more than") {
		t.Fatalf("error = %v, want the size limit", err)
	}
}

func TestUnpackNeverWritesOverAFileThatIsAlreadyThere(t *testing.T) {
	directory := t.TempDir()
	target := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.WriteFile(target, []byte("untouched"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Somebody put a link where a release file is about to be created
	if err := os.Symlink(target, filepath.Join(directory, "app")); err != nil {
		t.Fatal(err)
	}
	create := func(name string, permissions os.FileMode) (io.WriteCloser, error) {
		return diskFiles{}.CreateNew(filepath.Join(directory, name), permissions)
	}

	err := unpack(bytes.NewReader(registrytest.Gzip(registrytest.Tar(releaseEntries()...))), maxUnpackedBytes, create)
	if err == nil || !strings.Contains(err.Error(), "create app") {
		t.Fatalf("err = %v, want the creation of app refused", err)
	}
	if content, _ := os.ReadFile(target); string(content) != "untouched" {
		t.Errorf("the link's target now holds %q", content)
	}
}

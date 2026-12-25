package bundle

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeRelease(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()

	for _, program := range Programs {
		if err := os.WriteFile(filepath.Join(directory, program), []byte("program "+program), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(directory, VersionName), []byte("1.2.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(directory); err != nil {
		t.Fatal(err)
	}
	return directory
}

func TestACompleteReleaseVerifies(t *testing.T) {
	directory := writeRelease(t)

	if err := VerifySizes(directory); err != nil {
		t.Fatalf("VerifySizes: %v", err)
	}
	if err := VerifyHashes(directory); err != nil {
		t.Fatalf("VerifyHashes: %v", err)
	}

	version, err := ReadVersion(directory)
	if err != nil || version != "1.2.3" {
		t.Fatalf("ReadVersion = %q, %v", version, err)
	}
}

func TestTheDigestFileIsNotPartOfTheManifest(t *testing.T) {
	directory := writeRelease(t)

	if err := os.WriteFile(filepath.Join(directory, DigestName), []byte("sha256:abc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := VerifyHashes(directory); err != nil {
		t.Fatalf("a release with its DIGEST written no longer verifies: %v", err)
	}
}

func TestDamagedReleasesAreRefused(t *testing.T) {
	cases := map[string]func(t *testing.T, directory string){
		"a missing program": func(t *testing.T, directory string) {
			os.Remove(filepath.Join(directory, "panel"))
		},
		"a short program": func(t *testing.T, directory string) {
			os.WriteFile(filepath.Join(directory, "app"), []byte("prog"), 0o755)
		},
		"a program that is not executable": func(t *testing.T, directory string) {
			os.Chmod(filepath.Join(directory, "updater"), 0o644)
		},
		"a missing manifest": func(t *testing.T, directory string) {
			os.Remove(filepath.Join(directory, ManifestName))
		},
		"a manifest that lists no version": func(t *testing.T, directory string) {
			os.Remove(filepath.Join(directory, VersionName))
			if err := WriteManifest(directory); err != nil {
				t.Fatal(err)
			}
		},
		"a manifest that names a file outside the release": func(t *testing.T, directory string) {
			manifest := filepath.Join(directory, ManifestName)
			content, _ := os.ReadFile(manifest)
			content = append(content, []byte(strings.Repeat("0", 64)+" 1 ../escape\n")...)
			os.WriteFile(manifest, content, 0o644)
		},
	}

	for name, damage := range cases {
		t.Run(name, func(t *testing.T) {
			directory := writeRelease(t)
			damage(t, directory)

			if err := VerifySizes(directory); err == nil {
				t.Fatal("VerifySizes accepted the release")
			}
		})
	}
}

func TestChangedContentOfTheSameSizeIsCaughtOnlyByHashes(t *testing.T) {
	directory := writeRelease(t)
	if err := os.WriteFile(filepath.Join(directory, "app"), []byte("PROGRAM app"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := VerifySizes(directory); err != nil {
		t.Fatalf("VerifySizes: %v", err)
	}
	if err := VerifyHashes(directory); err == nil {
		t.Fatal("VerifyHashes accepted changed content")
	}
}

func TestASubdirectoryCannotBeListed(t *testing.T) {
	directory := writeRelease(t)
	if err := os.Mkdir(filepath.Join(directory, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := WriteManifest(directory); err == nil {
		t.Fatal("WriteManifest listed a release that holds a subdirectory")
	}
}

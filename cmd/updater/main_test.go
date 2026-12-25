package main

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/buildinfo"
	"github.com/lahlan-h/celestial-melody/internal/bundle"
	"github.com/lahlan-h/celestial-melody/internal/registry"
	"github.com/lahlan-h/celestial-melody/internal/registry/registrytest"
)

const version = "1.1.0"

// published is a fake registry holding a good release under the tag stable, and the environment
// that points the updater at it.
func published(
	t *testing.T, shape registrytest.Shape,
) (*registrytest.Registry, registrytest.Published, func(string) string) {
	t.Helper()
	fake := registrytest.New(t, "owner/device")
	files := registrytest.ReleaseFiles(t, version, registrytest.Programs(version))
	release := fake.Publish("stable", shape, version, registrytest.ReleaseLayer(files))
	environment := map[string]string{
		registry.EnvironmentImage: "registry.test/owner/device",
		registry.EnvironmentURL:   fake.URL,
	}
	return fake, release, func(key string) string { return environment[key] }
}

func runUpdater(getenv func(string) string, arguments ...string) (code int, stdout, stderr string) {
	var out, errors bytes.Buffer
	code = run(context.Background(), arguments, getenv, &out, &errors)
	return code, out.String(), errors.String()
}

func noEnvironment(string) string { return "" }

func TestVersionIsPrinted(t *testing.T) {
	code, stdout, _ := runUpdater(noEnvironment, "--version")
	if code != exitDone || stdout != buildinfo.Version+"\n" {
		t.Errorf("exit %d, printed %q", code, stdout)
	}
}

func TestSelfCheckPassesWhenTheChannelsReleaseCanBeFetchedWhole(t *testing.T) {
	fake, release, getenv := published(t, registrytest.OCIIndex)

	code, stdout, stderr := runUpdater(getenv, "self-check")

	if code != exitDone || !strings.Contains(stdout, release.ID) || !strings.Contains(stdout, version) {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	fetched := strings.Join(fake.Requests(), "\n")
	for _, needed := range []string{"GET /token", "/manifests/stable", "/blobs/" + release.Config.Digest,
		"/blobs/" + release.Layer.Digest} {
		if !strings.Contains(fetched, needed) {
			t.Errorf("the self-check did not fetch %s; it asked for:\n%s", needed, fetched)
		}
	}
}

func TestSelfCheckFailsWithTheReasonOnStderr(t *testing.T) {
	cases := []struct {
		name   string
		break_ func(fake *registrytest.Registry, release registrytest.Published)
		reason string
	}{
		{"the registry does not have the channel", func(fake *registrytest.Registry, _ registrytest.Published) {
			fake.Fault = registrytest.Status("/manifests/stable", http.StatusNotFound)
		}, "the update server does not have the manifest of stable (404)"},
		{"anonymous access is refused", func(fake *registrytest.Registry, _ registrytest.Published) {
			fake.Fault = registrytest.Status("/token", http.StatusForbidden)
		}, "the update server refused anonymous access to the access token (403)"},
		{"the layer is damaged on the way", func(fake *registrytest.Registry, release registrytest.Published) {
			damaged := append([]byte(nil), fake.Blob(release.Layer.Digest)...)
			damaged[len(damaged)/2] ^= 1
			fake.SetBlob(release.Layer.Digest, damaged)
		}, "the layer does not match its digest"},
		{"the layer is cut short", func(fake *registrytest.Registry, release registrytest.Published) {
			fake.BreakBlob(release.Layer.Digest, registrytest.EndsEarly)
		}, "the download of the layer was cut short"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			fake, release, getenv := published(t, registrytest.OCIIndex)
			test.break_(fake, release)

			code, stdout, stderr := runUpdater(getenv, "self-check")

			if code != exitFailed || stdout != "" || !strings.Contains(stderr, test.reason) {
				t.Errorf("exit %d, stdout %q, stderr %q; want exit 1 and %q", code, stdout, stderr, test.reason)
			}
		})
	}
}

func TestSelfCheckRefusesSettingsItCannotUse(t *testing.T) {
	getenv := func(key string) string {
		return map[string]string{registry.EnvironmentImage: "no-host-here"}[key]
	}
	code, _, stderr := runUpdater(getenv, "self-check")
	if code != exitFailed || !strings.Contains(stderr, "registry's host") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
}

func TestVerifyAcceptsAnImageADeviceWouldInstall(t *testing.T) {
	for name, shape := range map[string]registrytest.Shape{
		"an index as buildx pushes it": registrytest.OCIIndex,
		"a single manifest":            registrytest.OCIManifest,
		"a Docker v2 manifest":         registrytest.DockerManifest,
	} {
		t.Run(name, func(t *testing.T) {
			_, release, getenv := published(t, shape)

			for _, reference := range []string{"registry.test/owner/device:stable",
				"registry.test/owner/device@sha256:" + release.ID} {
				code, stdout, stderr := runUpdater(getenv, "verify", reference)
				if code != exitDone || !strings.Contains(stdout, "is release "+release.ID+", version "+version) {
					t.Errorf("verify %s: exit %d, stdout %q, stderr %q", reference, code, stdout, stderr)
				}
			}
		})
	}
}

func TestVerifyRefusesAnImageADeviceWouldRefuse(t *testing.T) {
	good := func(t *testing.T) map[string][]byte {
		return registrytest.ReleaseFiles(t, version, registrytest.Programs(version))
	}
	cases := []struct {
		name    string
		publish func(t *testing.T, fake *registrytest.Registry)
		reason  string
	}{
		{"it holds a file a release does not have", func(t *testing.T, fake *registrytest.Registry) {
			extra := registrytest.File("release/README", []byte("x"), 0o644)
			entries := append(registrytest.ReleaseEntries(good(t)), extra)
			fake.Publish("stable", registrytest.OCIIndex, version, registrytest.Gzip(registrytest.Tar(entries...)))
		}, `holds a file named "release/README", which is not part of a release`},
		{"a program is missing", func(t *testing.T, fake *registrytest.Registry) {
			files := good(t)
			delete(files, "updater")
			fake.Publish("stable", registrytest.OCIIndex, version, registrytest.ReleaseLayer(files))
		}, "the layer has no updater"},
		{"its MANIFEST does not match its files", func(t *testing.T, fake *registrytest.Registry) {
			files := good(t)
			files["app"] = []byte("#!/bin/sh\necho changed after the manifest was written\n")
			fake.Publish("stable", registrytest.OCIIndex, version, registrytest.ReleaseLayer(files))
		}, "not a complete release"},
		{"its label and its VERSION disagree", func(t *testing.T, fake *registrytest.Registry) {
			fake.Publish("stable", registrytest.OCIIndex, "2.0.0", registrytest.ReleaseLayer(good(t)))
		}, "labelled version 2.0.0 but holds version"},
		{"it was built for amd64 only", func(t *testing.T, fake *registrytest.Registry) {
			config := fake.PutBlob(registry.MediaTypeOCIConfig, registrytest.Config(version, "amd64"))
			layer := fake.PutBlob(registry.MediaTypeOCILayer, registrytest.ReleaseLayer(good(t)))
			fake.PutManifest("stable", registry.MediaTypeOCIManifest,
				registrytest.Manifest(registry.MediaTypeOCIManifest, config, layer))
		}, "the image is for linux/amd64, not linux/arm64"},
		{"it has two layers", func(t *testing.T, fake *registrytest.Registry) {
			config := fake.PutBlob(registry.MediaTypeOCIConfig, registrytest.Config(version, "arm64"))
			layer := fake.PutBlob(registry.MediaTypeOCILayer, registrytest.ReleaseLayer(good(t)))
			fake.PutManifest("stable", registry.MediaTypeOCIManifest,
				registrytest.Manifest(registry.MediaTypeOCIManifest, config, layer, layer))
		}, "the image has 2 layers"},
		{"the tag does not exist", func(*testing.T, *registrytest.Registry) {},
			"the update server does not have the manifest of stable (404 MANIFEST_UNKNOWN)"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			fake := registrytest.New(t, "owner/device")
			test.publish(t, fake)
			getenv := func(key string) string { return map[string]string{registry.EnvironmentURL: fake.URL}[key] }

			code, stdout, stderr := runUpdater(getenv, "verify", "registry.test/owner/device:stable")

			if code != exitFailed || stdout != "" || !strings.Contains(stderr, test.reason) {
				t.Errorf("exit %d, stdout %q, stderr %q; want exit 1 and %q", code, stdout, stderr, test.reason)
			}
		})
	}
}

func TestVerifyNeedsATagOrADigest(t *testing.T) {
	if code, _, stderr := runUpdater(noEnvironment, "verify", "registry.test/owner/device"); code != exitUsage ||
		!strings.Contains(stderr, "needs a tag or a digest") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
}

func TestManifestMakesADirectoryAReleaseThatVerifies(t *testing.T) {
	directory := t.TempDir()
	for _, program := range bundle.Programs {
		if err := os.WriteFile(filepath.Join(directory, program), []byte(program), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(directory, bundle.VersionName), []byte(version+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if code, _, stderr := runUpdater(noEnvironment, "manifest", directory); code != exitDone {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if err := bundle.VerifyHashes(directory); err != nil {
		t.Errorf("the directory does not verify after manifest: %v", err)
	}

	if code, _, _ := runUpdater(noEnvironment, "manifest", filepath.Join(directory, "missing")); code != exitFailed {
		t.Errorf("manifest of a missing directory exited %d", code)
	}
}

func TestBadCommandLinesAreUsageErrors(t *testing.T) {
	for _, arguments := range [][]string{
		{}, {"install"}, {"self-check", "extra"}, {"verify"}, {"manifest"}, {"serve", "extra"},
		{"serve", "--no-such-flag"},
	} {
		if code, _, stderr := runUpdater(noEnvironment, arguments...); code != exitUsage || stderr == "" {
			t.Errorf("updater %v: exit %d, stderr %q; want a usage error", arguments, code, stderr)
		}
	}
}

func TestServeStopsWithAnErrorWhenItsSelectorIsMissing(t *testing.T) {
	data := t.TempDir()
	code, _, stderr := runUpdater(noEnvironment, "serve", "--listen=127.0.0.1:0", "--data="+data,
		"--run="+data, "--selector="+filepath.Join(data, "no-selector"))
	if code != exitFailed || !strings.Contains(stderr, "ask the selector what is running") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
}

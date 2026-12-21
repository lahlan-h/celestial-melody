// Package image_test checks the release image the Dockerfile builds before it is pushed anywhere: it
// serves the image, exactly as Docker exported it, from a registry in this process and puts it
// through the updater's own check of what a device would install.
//
// CI runs the same check against ghcr.io after the push (`updater verify`). This one catches an
// image of the wrong shape (two layers, a stray file, the wrong label or architecture) before a
// version tag exists. What it cannot show is that ghcr.io serves the image to an anonymous client.
package image_test

import (
	"context"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/registry"
	"github.com/lahlan-h/celestial-melody/internal/registry/registrytest"
	"github.com/lahlan-h/celestial-melody/internal/updater"
)

var layout = flag.String("oci-layout", "",
	"the directory of the release image exported as an OCI layout (`make verify-image` passes it)")

// described is the part of an OCI index, manifest or descriptor this test reads.
type described struct {
	MediaType string      `json:"mediaType"`
	Digest    string      `json:"digest"`
	Manifests []described `json:"manifests"`
}

func TestTheBuiltImageIsOneADeviceWouldInstall(t *testing.T) {
	if *layout == "" {
		t.Skip("no image to check: run `make verify-image`, which builds the image and exports it for this")
	}
	wantVersion, err := os.ReadFile("../../VERSION")
	if err != nil {
		t.Fatal(err)
	}

	var index described
	readJSON(t, filepath.Join(*layout, "index.json"), &index)
	if len(index.Manifests) != 1 {
		t.Fatalf("the exported layout names %d images, want 1", len(index.Manifests))
	}
	top := index.Manifests[0]

	// Everything the layout holds goes into the registry under its digest; what is a manifest is
	// also served as one. The tag names what the layout's index names.
	fake := registrytest.New(t, "celestial/melody")
	blobs, err := os.ReadDir(filepath.Join(*layout, "blobs", "sha256"))
	if err != nil {
		t.Fatal(err)
	}
	for _, blob := range blobs {
		content, err := os.ReadFile(filepath.Join(*layout, "blobs", "sha256", blob.Name()))
		if err != nil {
			t.Fatal(err)
		}
		digest := "sha256:" + blob.Name()
		fake.SetBlob(digest, content)

		var document described
		if json.Unmarshal(content, &document) == nil && isManifest(document.MediaType) {
			fake.SetManifest(digest, document.MediaType, content)
			if digest == top.Digest {
				fake.SetManifest("built", document.MediaType, content)
			}
		}
	}

	client, err := registry.New(fake.Settings("built"), registry.DefaultTimeouts)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	release, err := updater.Verify(ctx, client, "built", t.TempDir())
	if err != nil {
		t.Fatalf("a device would refuse this image: %v", err)
	}

	if want := strings.TrimSpace(string(wantVersion)); release.Version != want {
		t.Errorf("the image is version %q, the VERSION file says %q", release.Version, want)
	}
	if "sha256:"+release.ID != top.Digest {
		t.Errorf("the release id is %s, want the digest the image is exported under, %s", release.ID,
			top.Digest)
	}
	// With attestations the tag would name an index, and a device's release id would not be the
	// digest of the image manifest that CI checks and moves `stable` to
	if top.MediaType == registry.MediaTypeOCIIndex || top.MediaType == registry.MediaTypeDockerList {
		t.Errorf("the image is exported as an index (%s); build it with --provenance=false", top.MediaType)
	}
	t.Logf("release %s, version %s, layer of %d bytes", release.ID, release.Version, release.Layer.Size)
}

func isManifest(mediaType string) bool {
	switch mediaType {
	case registry.MediaTypeOCIIndex, registry.MediaTypeDockerList, registry.MediaTypeOCIManifest,
		registry.MediaTypeDockerManifest:
		return true
	}
	return false
}

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, into); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

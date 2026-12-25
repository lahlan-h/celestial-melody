package updater

import (
	"context"
	"io"
	"os"
	"path/filepath"

	"github.com/lahlan-h/celestial-melody/internal/registry"
)

// SelfCheck proves that this program can fetch a release: the token, the manifest, the image
// configuration and the whole layer, checked against its digest. Nothing is kept.
func SelfCheck(ctx context.Context, client *registry.Client, reference string) (registry.Release, error) {
	release, err := client.Resolve(ctx, reference)
	if err != nil {
		return registry.Release{}, err
	}
	body, err := client.OpenLayer(ctx, release.Layer)
	if err != nil {
		return registry.Release{}, err
	}
	defer body.Close()
	if _, err := io.Copy(io.Discard, body); err != nil {
		return registry.Release{}, err
	}
	return release, nil
}

// Verify checks that an image at the registry is one a device would install. It goes through the
// same download and the same checks as an install, into an empty scratch directory, and stops
// short of running the programs.
func Verify(ctx context.Context, client *registry.Client, reference, scratch string) (registry.Release, error) {
	release, err := client.Resolve(ctx, reference)
	if err != nil {
		return registry.Release{}, err
	}
	create := func(name string, permissions os.FileMode) (io.WriteCloser, error) {
		return diskFiles{}.CreateNew(filepath.Join(scratch, name), permissions)
	}
	if err := download(ctx, client, release.Layer, create); err != nil {
		return registry.Release{}, err
	}
	if err := verifyRelease(scratch, release.Version); err != nil {
		return registry.Release{}, err
	}
	return release, nil
}

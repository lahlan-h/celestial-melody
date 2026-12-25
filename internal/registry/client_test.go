package registry_test

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/registry"
	"github.com/lahlan-h/celestial-melody/internal/registry/registrytest"
)

const repository = "owner/device"

// Short enough that a test of a stall ends quickly, long enough for a loaded laptop.
var quickTimeouts = registry.Timeouts{
	Connect: 2 * time.Second, Request: 2 * time.Second, BodyIdle: 200 * time.Millisecond,
}

func newClient(t *testing.T, fake *registrytest.Registry) *registry.Client {
	t.Helper()
	client, err := registry.New(fake.Settings("stable"), quickTimeouts)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func layerOf(text string) []byte {
	return registrytest.Gzip(registrytest.Tar(registrytest.File("release/VERSION", []byte(text), 0o644)))
}

func TestResolveAcceptsEveryShapeARegistryMaySend(t *testing.T) {
	shapes := map[string]registrytest.Shape{
		"an OCI manifest":                registrytest.OCIManifest,
		"a Docker v2 manifest":           registrytest.DockerManifest,
		"an OCI index with attestations": registrytest.OCIIndex,
	}
	for name, shape := range shapes {
		t.Run(name, func(t *testing.T) {
			fake := registrytest.New(t, repository)
			published := fake.Publish("stable", shape, "1.2.3", layerOf("1.2.3"))

			release, err := newClient(t, fake).Resolve(context.Background(), "stable")
			if err != nil {
				t.Fatal(err)
			}
			if release.ID != published.ID || len(release.ID) != 64 {
				t.Errorf("id = %q, want %q", release.ID, published.ID)
			}
			if release.Version != "1.2.3" {
				t.Errorf("version = %q, want 1.2.3", release.Version)
			}
			if release.Layer.Digest != published.Layer.Digest || release.Layer.Size != published.Layer.Size {
				t.Errorf("layer = %+v, want %+v", release.Layer, published.Layer)
			}
		})
	}
}

func TestResolveReadsTheNotesAndDoesWithoutThem(t *testing.T) {
	encoded := base64.StdEncoding.EncodeToString([]byte("It sings.\nIt dances."))
	cases := []struct {
		name, label string
		notes       []string
	}{
		{"a release with notes", encoded, []string{"It sings.", "It dances."}},
		{"a release from before there were notes", "", nil},
		{"a label that is not base64", "It sings.", nil},
		{"a label far too long", strings.Repeat("A", 1<<19), nil},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			fake := registrytest.New(t, repository)
			fake.Notes = test.label
			published := fake.Publish("stable", registrytest.OCIIndex, "1.2.3", layerOf("1.2.3"))

			release, err := newClient(t, fake).Resolve(context.Background(), "stable")
			if err != nil {
				t.Fatal(err)
			}
			if release.ID != published.ID || release.Version != "1.2.3" {
				t.Errorf("release = %+v, want the published one", release)
			}
			if release.Notes == nil || !slices.Equal(release.Notes, test.notes) {
				t.Errorf("notes = %#v, want %q", release.Notes, test.notes)
			}
			if hasProblem := release.NotesProblem != nil; hasProblem != (test.notes == nil) {
				t.Errorf("problem = %v", release.NotesProblem)
			}
		})
	}
}

func TestResolveAnswersTheTokenChallengeOnce(t *testing.T) {
	fake := registrytest.New(t, repository)
	fake.Publish("stable", registrytest.OCIIndex, "1.2.3", layerOf("1.2.3"))

	if _, err := newClient(t, fake).Resolve(context.Background(), "stable"); err != nil {
		t.Fatal(err)
	}
	tokens := 0
	for _, request := range fake.Requests() {
		if request == "GET /token" {
			tokens++
		}
	}
	if tokens != 1 {
		t.Errorf("the token was fetched %d times, want once; requests: %v", tokens, fake.Requests())
	}
}

func TestResolveByDigestReturnsThatRelease(t *testing.T) {
	fake := registrytest.New(t, repository)
	first := fake.Publish("stable", registrytest.OCIIndex, "1.0.0", layerOf("1.0.0"))
	fake.Publish("stable", registrytest.OCIIndex, "2.0.0", layerOf("2.0.0"))

	release, err := newClient(t, fake).Resolve(context.Background(), "sha256:"+first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if release.ID != first.ID || release.Version != "1.0.0" {
		t.Errorf("resolved %+v, want the first release %s", release, first.ID)
	}
}

func TestResolveRefusesWhatItShouldNotInstall(t *testing.T) {
	cases := []struct {
		name   string
		break_ func(fake *registrytest.Registry, published registrytest.Published)
		kind   registry.Kind
		reason string
	}{
		{"a 401 without a challenge", func(fake *registrytest.Registry, _ registrytest.Published) {
			fake.Fault = registrytest.Status("/manifests/", http.StatusUnauthorized)
		}, registry.Unauthorised, "refused anonymous access"},
		{"a 403", func(fake *registrytest.Registry, _ registrytest.Published) {
			fake.Fault = registrytest.Status("/manifests/", http.StatusForbidden)
		}, registry.Unauthorised, "(403)"},
		{"a token service that refuses", func(fake *registrytest.Registry, _ registrytest.Published) {
			fake.Fault = registrytest.Status("/token", http.StatusForbidden)
		}, registry.Unauthorised, "the access token"},
		{"a 404", func(fake *registrytest.Registry, _ registrytest.Published) {
			fake.Fault = registrytest.Status("/manifests/stable", http.StatusNotFound)
		}, registry.NotFound, "does not have the manifest of stable"},
		{"a 429", func(fake *registrytest.Registry, _ registrytest.Published) {
			fake.Fault = registrytest.Status("/manifests/", http.StatusTooManyRequests)
		}, registry.RateLimited, "limiting requests"},
		{"a 500", func(fake *registrytest.Registry, _ registrytest.Published) {
			fake.Fault = registrytest.Status("/blobs/", http.StatusInternalServerError)
		}, registry.ServerError, "(500)"},
		{"a manifest that never arrives", func(fake *registrytest.Registry, _ registrytest.Published) {
			fake.Fault = func(_ http.ResponseWriter, request *http.Request) bool {
				if strings.Contains(request.URL.Path, "/manifests/") {
					<-request.Context().Done()
					return true
				}
				return false
			}
		}, registry.Timeout, "did not answer in time"},
		{"a child manifest whose bytes do not match its digest", func(fake *registrytest.Registry, p registrytest.Published) {
			fake.SetManifest(p.Image.Digest, registry.MediaTypeOCIManifest,
				registrytest.Manifest(registry.MediaTypeOCIManifest, p.Config, p.Layer, p.Layer))
		}, registry.Damaged, "does not match its digest"},
		{"an index without linux/arm64", func(fake *registrytest.Registry, p registrytest.Published) {
			other := p.Image
			other.Platform = &registrytest.Platform{Architecture: "amd64", OS: "linux"}
			fake.PutManifest("stable", registry.MediaTypeOCIIndex,
				registrytest.Index(other, registrytest.Attestation(other)))
		}, registry.WrongShape, "no linux/arm64 image"},
		{"an image with two layers", func(fake *registrytest.Registry, p registrytest.Published) {
			fake.PutManifest("stable", registry.MediaTypeOCIManifest,
				registrytest.Manifest(registry.MediaTypeOCIManifest, p.Config, p.Layer, p.Layer))
		}, registry.WrongShape, "2 layers"},
		{"a layer declared larger than the limit", func(fake *registrytest.Registry, p registrytest.Published) {
			huge := p.Layer
			huge.Size = registry.MaxLayerBytes + 1
			fake.PutManifest("stable", registry.MediaTypeOCIManifest,
				registrytest.Manifest(registry.MediaTypeOCIManifest, p.Config, huge))
		}, registry.WrongShape, "the limit is"},
		{"a layer that is not gzip by its type", func(fake *registrytest.Registry, p registrytest.Published) {
			plain := p.Layer
			plain.MediaType = "application/vnd.oci.image.layer.v1.tar"
			fake.PutManifest("stable", registry.MediaTypeOCIManifest,
				registrytest.Manifest(registry.MediaTypeOCIManifest, p.Config, plain))
		}, registry.WrongShape, "not a gzip tar"},
		{"an image for another architecture", func(fake *registrytest.Registry, p registrytest.Published) {
			config := fake.PutBlob(registry.MediaTypeOCIConfig, registrytest.Config("1.2.3", "amd64"))
			fake.PutManifest("stable", registry.MediaTypeOCIManifest,
				registrytest.Manifest(registry.MediaTypeOCIManifest, config, p.Layer))
		}, registry.WrongShape, "linux/amd64"},
		{"an image without the version label", func(fake *registrytest.Registry, p registrytest.Published) {
			config := fake.PutBlob(registry.MediaTypeOCIConfig, []byte(`{"architecture":"arm64","os":"linux"}`))
			fake.PutManifest("stable", registry.MediaTypeOCIManifest,
				registrytest.Manifest(registry.MediaTypeOCIManifest, config, p.Layer))
		}, registry.WrongShape, "label"},
		{"a configuration whose bytes do not match its digest", func(fake *registrytest.Registry, p registrytest.Published) {
			damaged := append([]byte(nil), fake.Blob(p.Config.Digest)...)
			damaged[len(damaged)/2] ^= 1
			fake.SetBlob(p.Config.Digest, damaged)
		}, registry.Damaged, "configuration does not match its digest"},
		{"a manifest sent under another type than it states", func(fake *registrytest.Registry, p registrytest.Published) {
			fake.SetManifest("stable", registry.MediaTypeDockerManifest,
				registrytest.Manifest(registry.MediaTypeOCIManifest, p.Config, p.Layer))
		}, registry.WrongShape, "was sent as"},
		{"a manifest larger than the limit", func(fake *registrytest.Registry, _ registrytest.Published) {
			fake.SetManifest("stable", registry.MediaTypeOCIManifest, make([]byte, 1<<20+1))
		}, registry.WrongShape, "the limit is"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			fake := registrytest.New(t, repository)
			published := fake.Publish("stable", registrytest.OCIIndex, "1.2.3", layerOf("1.2.3"))
			test.break_(fake, published)

			_, err := newClient(t, fake).Resolve(context.Background(), "stable")
			if registry.KindOf(err) != test.kind {
				t.Fatalf("kind = %d (%v), want %d", registry.KindOf(err), err, test.kind)
			}
			if !strings.Contains(err.Error(), test.reason) {
				t.Errorf("reason = %q, want it to contain %q", err, test.reason)
			}
		})
	}
}

func TestResolveByDigestRefusesOtherBytes(t *testing.T) {
	fake := registrytest.New(t, repository)
	published := fake.Publish("stable", registrytest.OCIManifest, "1.2.3", layerOf("1.2.3"))
	fake.SetManifest(published.Image.Digest, registry.MediaTypeOCIManifest,
		registrytest.Manifest(registry.MediaTypeOCIManifest, published.Config, published.Layer, published.Layer))

	_, err := newClient(t, fake).Resolve(context.Background(), published.Image.Digest)
	if registry.KindOf(err) != registry.Damaged {
		t.Fatalf("err = %v, want a digest mismatch", err)
	}
}

func TestOpenLayerDeliversTheVerifiedBytes(t *testing.T) {
	fake := registrytest.New(t, repository)
	published := fake.Publish("stable", registrytest.OCIManifest, "1.2.3", layerOf("1.2.3"))
	client := newClient(t, fake)

	layer := registry.Layer{Digest: published.Layer.Digest, Size: published.Layer.Size}
	body, err := client.OpenLayer(context.Background(), layer)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	content, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != string(fake.Blob(published.Layer.Digest)) {
		t.Error("the bytes read are not the layer")
	}
}

func TestOpenLayerNeverEndsCleanlyOnABadDownload(t *testing.T) {
	cases := []struct {
		name   string
		break_ func(fake *registrytest.Registry, layer registrytest.Descriptor)
		kind   registry.Kind
		reason string
	}{
		{"a body that ends early", func(fake *registrytest.Registry, layer registrytest.Descriptor) {
			fake.BreakBlob(layer.Digest, registrytest.EndsEarly)
		}, registry.Interrupted, "cut short"},
		{"a body that stalls", func(fake *registrytest.Registry, layer registrytest.Descriptor) {
			fake.BreakBlob(layer.Digest, registrytest.Stalls)
		}, registry.Timeout, "stalled"},
		{"a connection reset part of the way", func(fake *registrytest.Registry, layer registrytest.Descriptor) {
			fake.BreakBlob(layer.Digest, registrytest.Resets)
		}, registry.Interrupted, "the layer"},
		{"more bytes than the manifest gives", func(fake *registrytest.Registry, layer registrytest.Descriptor) {
			fake.BreakBlob(layer.Digest, registrytest.RunsOn)
		}, registry.WrongShape, "longer than"},
		{"a Content-Length larger than the manifest gives", func(fake *registrytest.Registry, layer registrytest.Descriptor) {
			fake.SetBlob(layer.Digest, append(fake.Blob(layer.Digest), 0))
		}, registry.WrongShape, "at the update server"},
		{"bytes that do not match the digest", func(fake *registrytest.Registry, layer registrytest.Descriptor) {
			damaged := append([]byte(nil), fake.Blob(layer.Digest)...)
			damaged[len(damaged)/2] ^= 1
			fake.SetBlob(layer.Digest, damaged)
		}, registry.Damaged, "does not match its digest"},
		{"a blob the registry lost", func(fake *registrytest.Registry, layer registrytest.Descriptor) {
			fake.Fault = registrytest.Status("/blobs/", http.StatusNotFound)
		}, registry.NotFound, "the layer"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			fake := registrytest.New(t, repository)
			published := fake.Publish("stable", registrytest.OCIManifest, "1.2.3", layerOf(strings.Repeat("x", 4096)))
			client := newClient(t, fake)
			if _, err := client.Resolve(context.Background(), "stable"); err != nil {
				t.Fatal(err)
			}
			test.break_(fake, published.Layer)

			started := time.Now()
			body, err := client.OpenLayer(context.Background(),
				registry.Layer{Digest: published.Layer.Digest, Size: published.Layer.Size})
			if err == nil {
				defer body.Close()
				_, err = io.Copy(io.Discard, body)
			}
			if registry.KindOf(err) != test.kind {
				t.Fatalf("kind = %d (%v), want %d", registry.KindOf(err), err, test.kind)
			}
			if !strings.Contains(err.Error(), test.reason) {
				t.Errorf("reason = %q, want it to contain %q", err, test.reason)
			}
			if elapsed := time.Since(started); elapsed > 5*time.Second {
				t.Errorf("the failure took %v to surface", elapsed)
			}
		})
	}
}

func TestACertificateNobodySignedIsRefused(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	client, err := registry.New(registry.Settings{BaseURL: server.URL, Repository: repository}, quickTimeouts)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.Resolve(context.Background(), "stable")
	if registry.KindOf(err) != registry.BadCertificate {
		t.Fatalf("err = %v, want a refused certificate", err)
	}
}

func TestARegistryThatIsNotThereIsUnreachable(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	address := server.URL
	server.Close()
	client, err := registry.New(registry.Settings{BaseURL: address, Repository: repository}, quickTimeouts)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.Resolve(context.Background(), "stable")
	if registry.KindOf(err) != registry.Unreachable {
		t.Fatalf("err = %v, want unreachable", err)
	}
	// The owner reads the reason, and the journal says the rest
	var failure *registry.Error
	if errors.As(err, &failure); failure.Reason != "the update server could not be reached" {
		t.Errorf("reason = %q", failure.Reason)
	}
	if !strings.HasPrefix(err.Error(), failure.Reason+": the manifest of stable: ") {
		t.Errorf("err = %q, want what was asked for and why it failed as well", err)
	}
}

func TestACallerThatStopsIsNotARegistryFailure(t *testing.T) {
	fake := registrytest.New(t, repository)
	fake.Publish("stable", registrytest.OCIManifest, "1.2.3", layerOf("1.2.3"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := newClient(t, fake).Resolve(ctx, "stable")
	if err == nil || registry.KindOf(err) != 0 {
		t.Fatalf("err = %v (kind %d), want the bare cancellation", err, registry.KindOf(err))
	}
}

func TestNewRefusesAddressesAndNamesItCannotUse(t *testing.T) {
	bad := []registry.Settings{
		{BaseURL: "ftp://ghcr.io", Repository: repository},
		{BaseURL: "https://ghcr.io/v2", Repository: repository},
		{BaseURL: "https://user@ghcr.io", Repository: repository},
		{BaseURL: "ghcr.io", Repository: repository},
		{BaseURL: "https://ghcr.io", Repository: "Owner/Device"},
		{BaseURL: "https://ghcr.io", Repository: "owner/../device"},
	}
	for _, settings := range bad {
		if _, err := registry.New(settings, quickTimeouts); err == nil {
			t.Errorf("New(%+v) succeeded", settings)
		}
	}
}

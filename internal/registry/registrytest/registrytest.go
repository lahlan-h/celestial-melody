// Package registrytest is a container registry for tests: it serves the images a test publishes over
// the OCI distribution API, with the anonymous token challenge, and lets a test break any answer.
package registrytest

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
	"github.com/lahlan-h/celestial-melody/internal/registry"
)

const token = "registrytest-anonymous-token"

// Descriptor is an OCI content descriptor.
type Descriptor struct {
	MediaType   string            `json:"mediaType"`
	Digest      string            `json:"digest"`
	Size        int64             `json:"size"`
	Annotations map[string]string `json:"annotations,omitempty"`
	Platform    *Platform         `json:"platform,omitempty"`
}

// Platform is the platform of an index entry.
type Platform struct {
	Architecture string `json:"architecture"`
	OS           string `json:"os"`
}

// Shape is how a published image is laid out at the registry.
type Shape int

const (
	// OCIManifest is a single-platform image under the OCI media types.
	OCIManifest Shape = iota
	// DockerManifest is a single-platform image under the Docker v2 media types.
	DockerManifest
	// OCIIndex is what buildx pushes: amd64 and arm64 images, each followed by its attestation.
	OCIIndex
)

// Published is what Publish stored, so a test can break one part of it.
type Published struct {
	// ID is the release id: the SHA-256 of what the tag resolves to.
	ID string
	// Image is the linux/arm64 image manifest.
	Image  Descriptor
	Config Descriptor
	Layer  Descriptor
}

// Registry is a running fake registry.
type Registry struct {
	*httptest.Server
	Repository string

	// Fault may answer any request itself; it returns true when it did.
	Fault func(response http.ResponseWriter, request *http.Request) bool
	// WithoutToken makes the registry answer without the token challenge.
	WithoutToken bool
	// Notes is the notes label of the images published from now on. Empty leaves it out, as releases up to 0.5.1 do.
	Notes string

	mutex     sync.Mutex
	manifests map[string]stored
	blobs     map[string][]byte
	requests  []string
	// closing releases the handlers that stall on purpose, so that the server can shut down.
	closing chan struct{}
}

type stored struct {
	mediaType string
	content   []byte
}

// New starts a registry that serves one repository over plain http.
func New(t testing.TB, repository string) *Registry {
	fake := &Registry{
		Repository: repository, manifests: map[string]stored{}, blobs: map[string][]byte{},
		closing: make(chan struct{}),
	}
	fake.Server = httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(fake.Server.Close)
	t.Cleanup(func() { close(fake.closing) })
	return fake
}

// Settings returns the client settings that reach this registry.
func (fake *Registry) Settings(reference string) registry.Settings {
	return registry.Settings{BaseURL: fake.URL, Repository: fake.Repository, Reference: reference}
}

// Requests lists every request received so far, as "METHOD path".
func (fake *Registry) Requests() []string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return append([]string(nil), fake.requests...)
}

// PutManifest stores a manifest under its digest and under a tag, if one is given.
func (fake *Registry) PutManifest(tag, mediaType string, content []byte) Descriptor {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	digest := Digest(content)
	fake.manifests[digest] = stored{mediaType, content}
	if tag != "" {
		fake.manifests[tag] = stored{mediaType, content}
	}
	return Descriptor{MediaType: mediaType, Digest: digest, Size: int64(len(content))}
}

// PutBlob stores a blob under its digest.
func (fake *Registry) PutBlob(mediaType string, content []byte) Descriptor {
	descriptor := Descriptor{MediaType: mediaType, Digest: Digest(content), Size: int64(len(content))}
	fake.SetBlob(descriptor.Digest, content)
	return descriptor
}

// SetBlob stores content under a digest whether or not it matches: the way to serve damaged bytes.
func (fake *Registry) SetBlob(digest string, content []byte) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.blobs[digest] = content
}

// SetManifest stores content under a tag or digest whether or not it matches.
func (fake *Registry) SetManifest(reference, mediaType string, content []byte) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.manifests[reference] = stored{mediaType, content}
}

// Blob returns the bytes stored under a digest.
func (fake *Registry) Blob(digest string) []byte {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.blobs[digest]
}

// Publish stores an image with one layer under a tag, in the given shape.
func (fake *Registry) Publish(tag string, shape Shape, version string, layer []byte) Published {
	configType, layerType, manifestType := registry.MediaTypeOCIConfig, registry.MediaTypeOCILayer,
		registry.MediaTypeOCIManifest
	if shape == DockerManifest {
		configType, layerType, manifestType = registry.MediaTypeDockerConfig, registry.MediaTypeDockerLayer,
			registry.MediaTypeDockerManifest
	}

	published := Published{
		Config: fake.PutBlob(configType, configOf(fake.labels(version), "arm64")),
		Layer:  fake.PutBlob(layerType, layer),
	}
	content := Manifest(manifestType, published.Config, published.Layer)
	if shape != OCIIndex {
		published.Image = fake.PutManifest(tag, manifestType, content)
		published.ID = strings.TrimPrefix(published.Image.Digest, "sha256:")
		return published
	}

	published.Image = fake.PutManifest("", manifestType, content)
	published.Image.Platform = &Platform{Architecture: "arm64", OS: "linux"}
	other := fake.PutManifest("", manifestType, Manifest(manifestType,
		fake.PutBlob(configType, configOf(fake.labels(version), "amd64")), published.Layer))
	other.Platform = &Platform{Architecture: "amd64", OS: "linux"}

	index := Index(other, Attestation(other), published.Image, Attestation(published.Image))
	top := fake.PutManifest(tag, registry.MediaTypeOCIIndex, index)
	published.ID = strings.TrimPrefix(top.Digest, "sha256:")
	return published
}

func (fake *Registry) labels(version string) map[string]string {
	labels := map[string]string{registry.VersionLabel: version}
	if fake.Notes != "" {
		labels[registry.NotesLabel] = fake.Notes
	}
	return labels
}

func (fake *Registry) serve(response http.ResponseWriter, request *http.Request) {
	fake.mutex.Lock()
	fake.requests = append(fake.requests, request.Method+" "+request.URL.Path)
	fault := fake.Fault
	fake.mutex.Unlock()

	if fault != nil && fault(response, request) {
		return
	}

	if request.URL.Path == "/token" {
		if request.URL.Query().Get("scope") != "repository:"+fake.Repository+":pull" {
			http.Error(response, "wrong scope", http.StatusBadRequest)
			return
		}
		response.Header().Set("Content-Type", "application/json")
		json.NewEncoder(response).Encode(map[string]string{"token": token})
		return
	}

	if !fake.WithoutToken && request.Header.Get("Authorization") != "Bearer "+token {
		challenge := `Bearer realm="` + fake.URL + `/token",service="registrytest",scope="repository:` +
			fake.Repository + `:pull"`
		response.Header().Set("WWW-Authenticate", challenge)
		registryError(response, http.StatusUnauthorized, "UNAUTHORIZED")
		return
	}

	prefix := "/v2/" + fake.Repository + "/"
	kind, reference, found := strings.Cut(strings.TrimPrefix(request.URL.Path, prefix), "/")
	if !strings.HasPrefix(request.URL.Path, prefix) || !found || request.Method != http.MethodGet {
		registryError(response, http.StatusNotFound, "NAME_UNKNOWN")
		return
	}

	fake.mutex.Lock()
	manifest, hasManifest := fake.manifests[reference]
	blob, hasBlob := fake.blobs[reference]
	fake.mutex.Unlock()

	switch {
	case kind == "manifests" && hasManifest:
		response.Header().Set("Content-Type", manifest.mediaType)
		response.Header().Set("Docker-Content-Digest", Digest(manifest.content))
		response.Header().Set("Content-Length", strconv.Itoa(len(manifest.content)))
		response.Write(manifest.content)
	case kind == "manifests":
		registryError(response, http.StatusNotFound, "MANIFEST_UNKNOWN")
	case kind == "blobs" && hasBlob:
		response.Header().Set("Content-Type", "application/octet-stream")
		response.Header().Set("Content-Length", strconv.Itoa(len(blob)))
		response.Write(blob)
	default:
		registryError(response, http.StatusNotFound, "BLOB_UNKNOWN")
	}
}

func registryError(response http.ResponseWriter, status int, code string) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	response.Write([]byte(`{"errors":[{"code":"` + code + `","message":"registrytest"}]}`))
}

// Status returns a Fault that answers every request whose path contains the fragment with a status
// and no challenge.
func Status(pathFragment string, status int) func(http.ResponseWriter, *http.Request) bool {
	return func(response http.ResponseWriter, request *http.Request) bool {
		if !strings.Contains(request.URL.Path, pathFragment) {
			return false
		}
		http.Error(response, http.StatusText(status), status)
		return true
	}
}

// Ending is a way for the download of a blob to go wrong part of the way through.
type Ending int

const (
	// EndsEarly sends half of the blob and then ends the response cleanly.
	EndsEarly Ending = iota
	// Stalls sends half of the blob and then nothing, keeping the connection open.
	Stalls
	// Resets sends half of the blob and then resets the connection.
	Resets
	// RunsOn sends the whole blob and then more bytes.
	RunsOn
)

// BreakBlob makes the download of one blob end in the given way.
func (fake *Registry) BreakBlob(digest string, ending Ending) {
	fake.Fault = func(response http.ResponseWriter, request *http.Request) bool {
		if !strings.HasSuffix(request.URL.Path, "/blobs/"+digest) {
			return false
		}
		blob := fake.Blob(digest)
		half := blob[:len(blob)/2]

		switch ending {
		case EndsEarly:
			// Flushing before the end makes the response chunked, so the early end is a valid one
			response.Write(half)
			response.(http.Flusher).Flush()
		case Stalls:
			response.Header().Set("Content-Length", strconv.Itoa(len(blob)))
			response.Write(half)
			response.(http.Flusher).Flush()
			select {
			case <-request.Context().Done():
			case <-fake.closing:
			}
		case Resets:
			connection, buffered, err := response.(http.Hijacker).Hijack()
			if err != nil {
				panic(err)
			}
			buffered.WriteString("HTTP/1.1 200 OK\r\nContent-Length: " + strconv.Itoa(len(blob)) + "\r\n\r\n")
			buffered.Write(half)
			buffered.Flush()
			// Closing with unsent-data lingering switched off sends a reset instead of a clean end
			connection.(*net.TCPConn).SetLinger(0)
			connection.Close()
		case RunsOn:
			response.Write(blob)
			response.(http.Flusher).Flush()
			response.Write(make([]byte, 4096))
		}
		return true
	}
}

// Digest returns the sha256 digest of content, as "sha256:<hex>".
func Digest(content []byte) string {
	sum := sha256.Sum256(content)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Config returns an image configuration for linux on the given architecture, with the version label.
func Config(version, architecture string) []byte {
	return configOf(map[string]string{registry.VersionLabel: version}, architecture)
}

func configOf(labels map[string]string, architecture string) []byte {
	return encode(map[string]any{
		"architecture": architecture,
		"os":           "linux",
		"config": map[string]any{
			"Entrypoint": []string{"/release/app", "--dev"},
			"Labels":     labels,
		},
		"rootfs": map[string]any{"type": "layers", "diff_ids": []string{}},
	})
}

// Manifest returns an image manifest of the given media type.
func Manifest(mediaType string, config Descriptor, layers ...Descriptor) []byte {
	return encode(map[string]any{"schemaVersion": 2, "mediaType": mediaType, "config": config, "layers": layers})
}

// Index returns an OCI image index.
func Index(entries ...Descriptor) []byte {
	return encode(map[string]any{
		"schemaVersion": 2, "mediaType": registry.MediaTypeOCIIndex, "manifests": entries,
	})
}

// Attestation returns the index entry buildx adds beside an image: platform unknown/unknown and the
// annotation that says what it refers to.
func Attestation(image Descriptor) Descriptor {
	return Descriptor{
		MediaType: registry.MediaTypeOCIManifest,
		Digest:    Digest([]byte("attestation for " + image.Digest)),
		Size:      841,
		Annotations: map[string]string{
			"vnd.docker.reference.digest":  image.Digest,
			registry.AttestationAnnotation: "attestation-manifest",
		},
		Platform: &Platform{Architecture: "unknown", OS: "unknown"},
	}
}

func encode(document any) []byte {
	content, err := json.Marshal(document)
	if err != nil {
		panic(err)
	}
	return content
}

// Entry is one member of a tar archive.
type Entry struct {
	Header  tar.Header
	Content []byte
}

// File returns a regular file entry.
func File(name string, content []byte, mode int64) Entry {
	return Entry{
		Header:  tar.Header{Typeflag: tar.TypeReg, Name: name, Mode: mode, Size: int64(len(content))},
		Content: content,
	}
}

// Directory returns a directory entry.
func Directory(name string) Entry {
	return Entry{Header: tar.Header{Typeflag: tar.TypeDir, Name: name, Mode: 0o755}}
}

// Tar returns the entries as an uncompressed tar archive.
func Tar(entries ...Entry) []byte {
	var archive bytes.Buffer
	writer := tar.NewWriter(&archive)
	for _, entry := range entries {
		header := entry.Header
		if err := writer.WriteHeader(&header); err != nil {
			panic(err)
		}
		if _, err := writer.Write(entry.Content); err != nil {
			panic(err)
		}
	}
	if err := writer.Close(); err != nil {
		panic(err)
	}
	return archive.Bytes()
}

// Gzip compresses content as one gzip member.
func Gzip(content []byte) []byte {
	var compressed bytes.Buffer
	writer, err := gzip.NewWriterLevel(&compressed, gzip.BestSpeed)
	if err != nil {
		panic(err)
	}
	if _, err := writer.Write(content); err != nil {
		panic(err)
	}
	if err := writer.Close(); err != nil {
		panic(err)
	}
	return compressed.Bytes()
}

// ReleaseEntries returns the tar entries of a release layer: the directory release/ and its files,
// programs executable.
func ReleaseEntries(files map[string][]byte) []Entry {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)

	entries := []Entry{Directory("release/")}
	for _, name := range names {
		mode := int64(0o644)
		for _, program := range bundle.Programs {
			if name == program {
				mode = 0o755
			}
		}
		entries = append(entries, File("release/"+name, files[name], mode))
	}
	return entries
}

// ReleaseLayer returns the gzip tar layer of a release image holding the files.
func ReleaseLayer(files map[string][]byte) []byte {
	return Gzip(Tar(ReleaseEntries(files)...))
}

// Programs are the scripts ReleaseFiles uses for the three programs. Each answers --version; a test
// replaces one to make a release that misbehaves.
func Programs(version string) map[string]string {
	answer := "#!/bin/sh\necho " + version + "\n"
	return map[string]string{
		"app":   answer,
		"panel": answer,
		// The staged updater is also asked to prove it can reach the registry
		"updater": "#!/bin/sh\nif [ \"$1\" = self-check ]; then exit 0; fi\necho " + version + "\n",
	}
}

// ReleaseFiles returns the files of a release whose programs are the given shell scripts, with a
// MANIFEST written by the real bundle code.
func ReleaseFiles(t testing.TB, version string, programs map[string]string) map[string][]byte {
	t.Helper()
	directory := t.TempDir()
	for name, script := range programs {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(directory, bundle.VersionName), []byte(version+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := bundle.WriteManifest(directory); err != nil {
		t.Fatal(err)
	}

	files := map[string][]byte{}
	for _, name := range append([]string{bundle.VersionName, bundle.ManifestName}, bundle.Programs...) {
		content, err := os.ReadFile(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = content
	}
	return files
}

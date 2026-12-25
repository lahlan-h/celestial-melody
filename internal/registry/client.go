// Package registry is a read-only, anonymous client for the one image a device installs from an OCI
// registry. It accepts exactly the shape the release image has and refuses everything else loudly:
// the project controls both ends, so anything unexpected is a mistake or an attack.
package registry

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/releasenotes"
)

// The media types of the OCI image specification and their Docker v2 equivalents.
const (
	MediaTypeOCIIndex       = "application/vnd.oci.image.index.v1+json"
	MediaTypeDockerList     = "application/vnd.docker.distribution.manifest.list.v2+json"
	MediaTypeOCIManifest    = "application/vnd.oci.image.manifest.v1+json"
	MediaTypeDockerManifest = "application/vnd.docker.distribution.manifest.v2+json"
	MediaTypeOCIConfig      = "application/vnd.oci.image.config.v1+json"
	MediaTypeDockerConfig   = "application/vnd.docker.container.image.v1+json"
	MediaTypeOCILayer       = "application/vnd.oci.image.layer.v1.tar+gzip"
	MediaTypeDockerLayer    = "application/vnd.docker.image.rootfs.diff.tar.gzip"

	// VersionLabel is the label of the image configuration that holds the release's version.
	VersionLabel = "org.opencontainers.image.version"
	// NotesLabel is the label that holds what the release brings, as dev/release-notes prints it.
	NotesLabel = "io.github.lahlan-h.celestial-melody.notes"
	// AttestationAnnotation marks the index entries buildx adds for provenance; they are not images.
	AttestationAnnotation = "vnd.docker.reference.type"

	// MaxLayerBytes is the largest layer a device downloads.
	MaxLayerBytes = 64 << 20

	maxManifestBytes  = 1 << 20
	maxConfigBytes    = 1 << 20
	maxTokenBytes     = 64 << 10
	maxErrorBodyBytes = 4 << 10
	maxVersionLength  = 64
	maxRedirects      = 5
)

const acceptedManifests = MediaTypeOCIIndex + ", " + MediaTypeDockerList + ", " + MediaTypeOCIManifest +
	", " + MediaTypeDockerManifest

// Timeouts bound every wait on the network.
type Timeouts struct {
	// Connect bounds the TCP connection and the TLS handshake, each.
	Connect time.Duration
	// Request bounds a whole small request: token, manifest, configuration.
	Request time.Duration
	// BodyIdle is how long a layer download may go without a byte arriving.
	BodyIdle time.Duration
}

// DefaultTimeouts are the limits a device uses.
var DefaultTimeouts = Timeouts{Connect: 10 * time.Second, Request: 30 * time.Second, BodyIdle: 30 * time.Second}

// Layer names the one blob that holds a release's files.
type Layer struct {
	Digest string
	Size   int64
}

// Release is what a tag or digest resolves to.
type Release struct {
	// ID is the SHA-256, in hex, of the bytes the reference resolved to.
	ID      string
	Version string
	Layer   Layer
	// Notes say what the release brings. The list is empty when the image has none that can be shown, and
	// NotesProblem is then why. That is no reason not to install the release.
	Notes        []string
	NotesProblem error
}

// Client talks to one repository of one registry. It is not for concurrent use.
type Client struct {
	base       *url.URL
	repository string
	timeouts   Timeouts
	http       *http.Client
	// token is kept between requests so that one challenge serves a whole resolve and download.
	token string
}

// New returns a client for the repository at the registry's base address.
func New(settings Settings, timeouts Timeouts) (*Client, error) {
	base, err := url.Parse(settings.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("registry address %q: %w", settings.BaseURL, err)
	}
	isBare := base.Host != "" && base.User == nil && base.RawQuery == "" && base.Fragment == "" &&
		(base.Path == "" || base.Path == "/")
	if (base.Scheme != "https" && base.Scheme != "http") || !isBare {
		return nil, fmt.Errorf("registry address %q must be http(s)://host and nothing more", settings.BaseURL)
	}
	if !repositoryPattern.MatchString(settings.Repository) {
		return nil, fmt.Errorf("image name %q is not a valid repository name", settings.Repository)
	}
	base.Path = ""

	transport := &http.Transport{
		DialContext:            (&net.Dialer{Timeout: timeouts.Connect}).DialContext,
		TLSHandshakeTimeout:    timeouts.Connect,
		ResponseHeaderTimeout:  timeouts.Request,
		MaxResponseHeaderBytes: 64 << 10,
		IdleConnTimeout:        30 * time.Second,
		ForceAttemptHTTP2:      true,
		// The digests are of the bytes as stored, so nothing may decode them on the way
		DisableCompression: true,
	}
	secure := base.Scheme == "https"
	client := &http.Client{
		Transport: transport,
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			if len(via) > maxRedirects {
				return wrongShape("the update server redirects without end")
			}
			if secure && next.URL.Scheme != "https" {
				return wrongShape("the update server redirects from https to an address without it")
			}
			return nil
		},
	}
	return &Client{base: base, repository: settings.Repository, timeouts: timeouts, http: client}, nil
}

// Resolve finds the release a tag or a sha256 digest names: its id, its version, its one layer and its
// notes.
func (c *Client) Resolve(ctx context.Context, reference string) (Release, error) {
	if !tagPattern.MatchString(reference) && !digestPattern.MatchString(reference) {
		return Release{}, fmt.Errorf("%q is neither a tag nor a sha256 digest", reference)
	}

	expected := descriptor{}
	if digestPattern.MatchString(reference) {
		expected.Digest = reference
	}
	top, err := c.manifest(ctx, reference, expected)
	if err != nil {
		return Release{}, err
	}

	image := top
	if top.isIndex() {
		child, err := pickDevicePlatform(top.Manifests)
		if err != nil {
			return Release{}, err
		}
		if image, err = c.manifest(ctx, child.Digest, child); err != nil {
			return Release{}, err
		}
		if image.isIndex() {
			return Release{}, wrongShape("the linux/arm64 entry of the index is itself an index")
		}
	}

	config, layer, err := imageParts(image)
	if err != nil {
		return Release{}, err
	}
	labels, err := c.labels(ctx, config)
	if err != nil {
		return Release{}, err
	}
	version, err := versionOf(labels)
	if err != nil {
		return Release{}, err
	}
	notes, notesProblem := releasenotes.Decode(labels[NotesLabel])
	return Release{ID: top.id, Version: version, Layer: layer, Notes: notes, NotesProblem: notesProblem}, nil
}

// OpenLayer starts the download of a layer. The reader reports io.EOF only after every byte has
// arrived and matched the digest; any other end is an error.
func (c *Client) OpenLayer(ctx context.Context, layer Layer) (io.ReadCloser, error) {
	const what = "the layer"
	if !digestPattern.MatchString(layer.Digest) || layer.Size <= 0 || layer.Size > MaxLayerBytes {
		return nil, fmt.Errorf("layer %q of %d bytes is not one this client downloads", layer.Digest, layer.Size)
	}

	ctx, cancel := context.WithCancelCause(ctx)
	idle := time.AfterFunc(c.timeouts.BodyIdle, func() { cancel(errBodyIdle) })
	stop := func() {
		idle.Stop()
		cancel(nil)
	}

	response, err := c.get(ctx, what, c.blobURL(layer.Digest), "")
	if err != nil {
		stop()
		return nil, err
	}
	if err := checkBlobHeaders(what, response, layer.Digest, layer.Size); err != nil {
		response.Body.Close()
		stop()
		return nil, err
	}

	body := &verifiedReader{
		what: what, source: response.Body, expected: layer.Digest, size: layer.Size, hash: sha256.New(),
		progressed: func() { idle.Reset(c.timeouts.BodyIdle) },
		failed:     func(err error) error { return transportError(ctx, what, err) },
	}
	return &layerBody{verifiedReader: body, closeBody: response.Body.Close, stop: stop}, nil
}

type layerBody struct {
	*verifiedReader
	closeBody func() error
	stop      func()
}

func (body *layerBody) Close() error {
	body.stop()
	return body.closeBody()
}

// descriptor is the OCI content descriptor, with the fields an index entry adds.
type descriptor struct {
	MediaType   string            `json:"mediaType"`
	Digest      string            `json:"digest"`
	Size        int64             `json:"size"`
	Annotations map[string]string `json:"annotations"`
	Platform    *platform         `json:"platform"`
}

type platform struct {
	Architecture string `json:"architecture"`
	OS           string `json:"os"`
	Variant      string `json:"variant"`
}

// manifest is an image index or an image manifest: which one is decided by its media type.
type manifest struct {
	SchemaVersion int          `json:"schemaVersion"`
	MediaType     string       `json:"mediaType"`
	Manifests     []descriptor `json:"manifests"`
	Config        *descriptor  `json:"config"`
	Layers        []descriptor `json:"layers"`

	id string
}

func (m manifest) isIndex() bool {
	return m.MediaType == MediaTypeOCIIndex || m.MediaType == MediaTypeDockerList
}

// manifest fetches a manifest by tag or digest. expected holds whatever is already known about it:
// a digest when it was asked for by digest, a size as well when an index named it.
func (c *Client) manifest(ctx context.Context, reference string, expected descriptor) (manifest, error) {
	what := "the manifest of " + reference
	if expected.Digest != "" {
		what = "the manifest " + shortDigest(expected.Digest)
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeouts.Request)
	defer cancel()
	target := c.base.JoinPath("v2", c.repository, "manifests", reference)
	response, err := c.get(ctx, what, target, acceptedManifests)
	if err != nil {
		return manifest{}, err
	}
	defer response.Body.Close()

	content, err := readCapped(ctx, what, response, maxManifestBytes)
	if err != nil {
		return manifest{}, err
	}
	sum := sha256.Sum256(content)
	digest := "sha256:" + hex.EncodeToString(sum[:])
	if expected.Digest != "" && digest != expected.Digest {
		return manifest{}, &Error{Kind: Damaged, Reason: what + " does not match its digest"}
	}
	if expected.Size != 0 && int64(len(content)) != expected.Size {
		return manifest{}, &Error{Kind: Damaged, Reason: what + " is not the size the index gives for it"}
	}
	// The header is optional, but the specification requires a client to check one that is sent
	if header := response.Header.Get("Docker-Content-Digest"); header != "" && header != digest {
		reason := what + " does not match the digest the update server sent with it"
		return manifest{}, &Error{Kind: Damaged, Reason: reason}
	}

	var parsed manifest
	if err := json.Unmarshal(content, &parsed); err != nil {
		return manifest{}, wrongShape("%s is not JSON", what)
	}
	if parsed.SchemaVersion != 2 {
		return manifest{}, wrongShape("%s has schema version %d, not 2", what, parsed.SchemaVersion)
	}

	contentType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if err != nil {
		return manifest{}, wrongShape("%s came without a usable Content-Type", what)
	}
	if parsed.MediaType == "" {
		// OCI lets a manifest leave the field out; the header then decides
		parsed.MediaType = contentType
	}
	if parsed.MediaType != contentType {
		return manifest{}, wrongShape("%s says it is %s but was sent as %s", what, parsed.MediaType, contentType)
	}
	switch parsed.MediaType {
	case MediaTypeOCIIndex, MediaTypeDockerList, MediaTypeOCIManifest, MediaTypeDockerManifest:
	default:
		return manifest{}, wrongShape("%s has the unknown type %q", what, printable(parsed.MediaType))
	}

	parsed.id = hex.EncodeToString(sum[:])
	return parsed, nil
}

// pickDevicePlatform returns the index entry for the device: linux on arm64.
func pickDevicePlatform(entries []descriptor) (descriptor, error) {
	for _, entry := range entries {
		// Attestations are listed like images but carry platform unknown/unknown
		if _, isAttestation := entry.Annotations[AttestationAnnotation]; isAttestation || entry.Platform == nil {
			continue
		}
		isArm64 := entry.Platform.Architecture == "arm64" &&
			(entry.Platform.Variant == "" || entry.Platform.Variant == "v8")
		if entry.Platform.OS != "linux" || !isArm64 {
			continue
		}

		if entry.MediaType != MediaTypeOCIManifest && entry.MediaType != MediaTypeDockerManifest {
			return descriptor{}, wrongShape("the linux/arm64 entry of the index has the type %q",
				printable(entry.MediaType))
		}
		if !digestPattern.MatchString(entry.Digest) {
			return descriptor{}, wrongShape("the linux/arm64 entry of the index has no sha256 digest")
		}
		if entry.Size <= 0 || entry.Size > maxManifestBytes {
			return descriptor{}, wrongShape("the linux/arm64 manifest is %d bytes; the limit is %d",
				entry.Size, maxManifestBytes)
		}
		// The image specification says to use the first entry that matches
		return entry, nil
	}
	return descriptor{}, wrongShape("the index has no linux/arm64 image")
}

// imageParts checks an image manifest and returns its configuration and its one layer.
func imageParts(image manifest) (config descriptor, layer Layer, err error) {
	if image.Config == nil {
		return descriptor{}, Layer{}, wrongShape("the manifest has no configuration")
	}
	config = *image.Config
	if config.MediaType != MediaTypeOCIConfig && config.MediaType != MediaTypeDockerConfig {
		return descriptor{}, Layer{}, wrongShape("the configuration has the type %q", printable(config.MediaType))
	}
	if !digestPattern.MatchString(config.Digest) {
		return descriptor{}, Layer{}, wrongShape("the configuration has no sha256 digest")
	}
	if config.Size <= 0 || config.Size > maxConfigBytes {
		return descriptor{}, Layer{}, wrongShape("the configuration is %d bytes; the limit is %d",
			config.Size, maxConfigBytes)
	}

	if len(image.Layers) != 1 {
		return descriptor{}, Layer{}, wrongShape("the image has %d layers; a release has exactly one",
			len(image.Layers))
	}
	only := image.Layers[0]
	if only.MediaType != MediaTypeOCILayer && only.MediaType != MediaTypeDockerLayer {
		return descriptor{}, Layer{}, wrongShape("the layer has the type %q, not a gzip tar",
			printable(only.MediaType))
	}
	if !digestPattern.MatchString(only.Digest) {
		return descriptor{}, Layer{}, wrongShape("the layer has no sha256 digest")
	}
	if only.Size <= 0 || only.Size > MaxLayerBytes {
		return descriptor{}, Layer{}, wrongShape("the layer is %d bytes; the limit is %d", only.Size, MaxLayerBytes)
	}
	return config, Layer{Digest: only.Digest, Size: only.Size}, nil
}

// labels downloads the image configuration and returns its labels.
func (c *Client) labels(ctx context.Context, config descriptor) (map[string]string, error) {
	const what = "the image configuration"
	ctx, cancel := context.WithTimeout(ctx, c.timeouts.Request)
	defer cancel()

	response, err := c.get(ctx, what, c.blobURL(config.Digest), "")
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if err := checkBlobHeaders(what, response, config.Digest, config.Size); err != nil {
		return nil, err
	}

	content, err := io.ReadAll(&verifiedReader{
		what: what, source: response.Body, expected: config.Digest, size: config.Size, hash: sha256.New(),
		progressed: func() {},
		failed:     func(err error) error { return transportError(ctx, what, err) },
	})
	if err != nil {
		return nil, err
	}

	var parsed struct {
		Architecture string `json:"architecture"`
		OS           string `json:"os"`
		Config       struct {
			Labels map[string]string `json:"Labels"`
		} `json:"config"`
	}
	if err := json.Unmarshal(content, &parsed); err != nil {
		return nil, wrongShape("%s is not JSON", what)
	}
	// A manifest reached without an index says nothing of its platform; only this does
	if parsed.OS != "linux" || parsed.Architecture != "arm64" {
		return nil, wrongShape("the image is for %s/%s, not linux/arm64", printable(parsed.OS),
			printable(parsed.Architecture))
	}
	return parsed.Config.Labels, nil
}

// versionOf returns the release version the labels of an image give.
func versionOf(labels map[string]string) (string, error) {
	version := labels[VersionLabel]
	if version == "" {
		return "", wrongShape("the image has no %s label", VersionLabel)
	}
	if len(version) > maxVersionLength || version != printable(version) || strings.ContainsAny(version, " \t") {
		return "", wrongShape("the %s label is not a plain version", VersionLabel)
	}
	return version, nil
}

func (c *Client) blobURL(digest string) *url.URL {
	return c.base.JoinPath("v2", c.repository, "blobs", digest)
}

// checkBlobHeaders refuses a blob before any of its body is read when the headers already disagree
// with what the manifest promised.
func checkBlobHeaders(what string, response *http.Response, digest string, size int64) error {
	if response.ContentLength >= 0 && response.ContentLength != size {
		return wrongShape("%s is %d bytes at the update server; its manifest says %d", what,
			response.ContentLength, size)
	}
	if header := response.Header.Get("Docker-Content-Digest"); header != "" && header != digest {
		return &Error{Kind: Damaged, Reason: what + " is not the one the manifest names"}
	}
	return nil
}

// get sends one GET, answering a token challenge once, and returns only a 200 response.
func (c *Client) get(ctx context.Context, what string, target *url.URL, accept string) (*http.Response, error) {
	response, err := c.send(ctx, what, target, accept, c.token)
	if err != nil {
		return nil, err
	}

	if response.StatusCode == http.StatusUnauthorized {
		realm, service, challenged := bearerChallenge(response.Header.Values("WWW-Authenticate"))
		if !challenged {
			return nil, c.statusError(what, response)
		}
		response.Body.Close()

		if c.token, err = c.fetchToken(ctx, realm, service); err != nil {
			return nil, err
		}
		if response, err = c.send(ctx, what, target, accept, c.token); err != nil {
			return nil, err
		}
	}

	if response.StatusCode != http.StatusOK {
		return nil, c.statusError(what, response)
	}
	return response, nil
}

func (c *Client) send(
	ctx context.Context, what string, target *url.URL, accept, token string,
) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("build the request for %s: %w", what, err)
	}
	request.Header.Set("User-Agent", "celestial-updater")
	if accept != "" {
		request.Header.Set("Accept", accept)
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return nil, transportError(ctx, what, err)
	}
	return response, nil
}

// fetchToken asks the token service a challenge names for anonymous pull access to the repository.
func (c *Client) fetchToken(ctx context.Context, realm, service string) (string, error) {
	const what = "the access token"
	target, err := url.Parse(realm)
	if err != nil || target.Host == "" || (target.Scheme != "https" && target.Scheme != c.base.Scheme) {
		reason := "the update server's login challenge names a token service this device will not use"
		return "", &Error{Kind: Unauthorised, Reason: reason}
	}
	query := target.Query()
	if service != "" {
		query.Set("service", service)
	}
	query.Set("scope", "repository:"+c.repository+":pull")
	target.RawQuery = query.Encode()

	ctx, cancel := context.WithTimeout(ctx, c.timeouts.Request)
	defer cancel()
	response, err := c.send(ctx, what, target, "", "")
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", c.statusError(what, response)
	}

	content, err := readCapped(ctx, what, response, maxTokenBytes)
	if err != nil {
		return "", err
	}
	var granted struct {
		Token       string `json:"token"`
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(content, &granted); err != nil {
		return "", wrongShape("%s is not JSON", what)
	}
	// The token specification allows either name and says they are the same when both are sent
	token := granted.Token
	if token == "" {
		token = granted.AccessToken
	}
	if token == "" {
		return "", wrongShape("the token service sent no token")
	}
	return token, nil
}

// statusError closes the response and turns its status into a plain reason.
func (c *Client) statusError(what string, response *http.Response) error {
	defer response.Body.Close()
	said := strconv.Itoa(response.StatusCode)
	if code := registryErrorCode(response.Body); code != "" {
		said += " " + code
	}

	status := response.StatusCode
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		reason := "the update server refused anonymous access to " + what + " (" + said + ")"
		return &Error{Kind: Unauthorised, Reason: reason}
	case status == http.StatusNotFound:
		return &Error{Kind: NotFound, Reason: "the update server does not have " + what + " (" + said + ")"}
	case status == http.StatusTooManyRequests:
		reason := "the update server is limiting requests (" + said + "); try again later"
		return &Error{Kind: RateLimited, Reason: reason}
	case status >= 500:
		return &Error{Kind: ServerError, Reason: "the update server failed while sending " + what + " (" + said + ")"}
	}
	return wrongShape("the update server answered %s for %s", said, what)
}

// registryErrorCode reads the first error code of a registry's JSON error body, such as
// MANIFEST_UNKNOWN. Anything that is not such a code is dropped, so no text from the network reaches
// the dashboard unchecked.
func registryErrorCode(body io.Reader) string {
	var failure struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	content, _ := io.ReadAll(io.LimitReader(body, maxErrorBodyBytes))
	if json.Unmarshal(content, &failure) != nil || len(failure.Errors) == 0 {
		return ""
	}
	code := failure.Errors[0].Code
	if len(code) == 0 || len(code) > 40 {
		return ""
	}
	for _, character := range []byte(code) {
		if (character < 'A' || character > 'Z') && character != '_' {
			return ""
		}
	}
	return code
}

// readCapped reads a whole small body, and fails if it is larger than the limit.
func readCapped(ctx context.Context, what string, response *http.Response, limit int64) ([]byte, error) {
	if response.ContentLength > limit {
		return nil, wrongShape("%s is %d bytes; the limit is %d", what, response.ContentLength, limit)
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, transportError(ctx, what, err)
	}
	if int64(len(content)) > limit {
		return nil, wrongShape("%s is larger than the limit of %d bytes", what, limit)
	}
	return content, nil
}

// bearerChallenge finds the Bearer challenge among WWW-Authenticate header values and returns its
// realm and service.
func bearerChallenge(headers []string) (realm, service string, found bool) {
	for _, header := range headers {
		scheme, rest, _ := strings.Cut(strings.TrimSpace(header), " ")
		if !strings.EqualFold(scheme, "Bearer") {
			continue
		}
		parameters := challengeParameters(rest)
		if parameters["realm"] != "" {
			return parameters["realm"], parameters["service"], true
		}
	}
	return "", "", false
}

// challengeParameters parses the comma-separated name=value pairs of a challenge, where a value is
// a token or a quoted string with backslash escapes (RFC 9110, section 11.2).
func challengeParameters(text string) map[string]string {
	parameters := map[string]string{}
	for {
		text = strings.TrimLeft(text, " \t,")
		name, rest, found := strings.Cut(text, "=")
		if !found {
			return parameters
		}
		name = strings.ToLower(strings.TrimSpace(name))
		rest = strings.TrimLeft(rest, " \t")

		var value strings.Builder
		if strings.HasPrefix(rest, `"`) {
			rest = rest[1:]
			closed := false
			for len(rest) > 0 && !closed {
				switch {
				case rest[0] == '\\' && len(rest) > 1:
					value.WriteByte(rest[1])
					rest = rest[2:]
				case rest[0] == '"':
					closed = true
					rest = rest[1:]
				default:
					value.WriteByte(rest[0])
					rest = rest[1:]
				}
			}
			if !closed {
				return parameters
			}
		} else {
			end := strings.IndexAny(rest, ", \t")
			if end < 0 {
				end = len(rest)
			}
			value.WriteString(rest[:end])
			rest = rest[end:]
		}

		parameters[name] = value.String()
		text = rest
	}
}

// printable makes text from the network safe to show: short, and without control characters.
func printable(text string) string {
	const longest = 80
	cleaned := strings.Map(func(character rune) rune {
		if character < 0x20 || character == 0x7f || character == '\uFFFD' {
			return -1
		}
		return character
	}, text)
	if len(cleaned) > longest {
		cleaned = cleaned[:longest]
	}
	return cleaned
}

func shortDigest(digest string) string {
	return digest[:len("sha256:")+12]
}

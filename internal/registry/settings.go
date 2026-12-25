package registry

import (
	"fmt"
	"regexp"
	"strings"
)

// The keys of /etc/celestial/device.env that say where releases come from.
const (
	EnvironmentImage   = "CELESTIAL_UPDATE_IMAGE"
	EnvironmentChannel = "CELESTIAL_UPDATE_CHANNEL"
	EnvironmentURL     = "CELESTIAL_REGISTRY_URL"

	defaultImage   = "ghcr.io/lahlan-h/celestial-melody"
	defaultChannel = "stable"
)

// One path component of a repository name.
const nameComponent = `[a-z0-9]+((\.|_|__|-+)[a-z0-9]+)*`

// The grammar of the OCI distribution specification for <name>, a tag and a sha256 digest.
var (
	repositoryPattern = regexp.MustCompile(`^` + nameComponent + `(/` + nameComponent + `)*$`)
	tagPattern        = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9._-]{0,127}$`)
	digestPattern     = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)
)

// Settings say which image the device follows and where its registry is.
type Settings struct {
	// BaseURL is the registry's address, for example https://ghcr.io.
	BaseURL string
	// Repository is the image's name inside the registry, for example lahlan-h/celestial-melody.
	Repository string
	// Reference is the tag (the channel) or the sha256 digest to resolve.
	Reference string
}

// SettingsFromEnvironment reads the device's registry settings, with the defaults of a real device.
func SettingsFromEnvironment(getenv func(string) string) (Settings, error) {
	image := getenv(EnvironmentImage)
	if image == "" {
		image = defaultImage
	}
	channel := getenv(EnvironmentChannel)
	if channel == "" {
		channel = defaultChannel
	}
	if !tagPattern.MatchString(channel) {
		return Settings{}, fmt.Errorf("%s=%q is not a valid tag", EnvironmentChannel, channel)
	}

	settings, err := SettingsForImage(image, getenv)
	if err != nil {
		return Settings{}, fmt.Errorf("%s: %w", EnvironmentImage, err)
	}
	if settings.Reference != "" {
		return Settings{}, fmt.Errorf("%s=%q must not name a tag or digest: the channel is %s",
			EnvironmentImage, image, EnvironmentChannel)
	}
	settings.Reference = channel
	return settings, nil
}

// SettingsForImage splits "host/name", "host/name:tag" or "host/name@sha256:..." into settings. The
// registry is https on the image's host unless the environment overrides its address.
func SettingsForImage(image string, getenv func(string) string) (Settings, error) {
	host, rest, found := strings.Cut(image, "/")
	if !found || !(strings.ContainsAny(host, ".:") || host == "localhost") {
		return Settings{}, fmt.Errorf("image %q must start with the registry's host, as in ghcr.io/owner/name",
			image)
	}

	settings := Settings{BaseURL: getenv(EnvironmentURL)}
	if settings.BaseURL == "" {
		settings.BaseURL = "https://" + host
	}

	repository, digest, hasDigest := strings.Cut(rest, "@")
	repository, tag, hasTag := strings.Cut(repository, ":")
	switch {
	case hasDigest && !digestPattern.MatchString(digest):
		return Settings{}, fmt.Errorf("image %q has a digest that is not sha256:<64 hex characters>", image)
	case hasTag && !tagPattern.MatchString(tag):
		return Settings{}, fmt.Errorf("image %q has an invalid tag", image)
	case hasDigest:
		// A digest fixes the content, so a tag beside it adds nothing
		settings.Reference = digest
	case hasTag:
		settings.Reference = tag
	}

	if !repositoryPattern.MatchString(repository) {
		return Settings{}, fmt.Errorf("image %q has an invalid name %q", image, repository)
	}
	settings.Repository = repository
	return settings, nil
}

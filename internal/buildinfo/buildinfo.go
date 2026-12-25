// Package buildinfo holds the release version every program reports.
package buildinfo

// Version is set at build time with -ldflags "-X .../internal/buildinfo.Version=1.2.3".
var Version = "dev"

// Package buildinfo holds what a program is told of its release when it is built.
package buildinfo

// Version is set at build time with -ldflags "-X .../internal/buildinfo.Version=1.2.3".
var Version = "dev"

// Notes are the notes of this version as dev/release-notes prints them, set in the same way. Empty in a build without.
var Notes = ""

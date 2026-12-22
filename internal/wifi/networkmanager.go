// Package wifi gets the display onto the home Wi-Fi: it runs the setup hotspot, takes the details the setup
// page collects, and says what the panel's QR code should carry meanwhile. NetworkManager does the actual
// networking.
package wifi

import (
	"context"
	"errors"
	"net/netip"
	"regexp"
	"unicode/utf8"
)

// hotspotAddress is the one NetworkManager gives itself on every hotspot it starts.
var hotspotAddress = netip.AddrFrom4([4]byte{10, 42, 0, 1})

// NetworkManager is what the display needs of it. The calls that take a context run a program and are slow;
// each gives up by itself after at most about a minute.
type NetworkManager interface {
	IsRunning(ctx context.Context) bool
	// SavedNetworks returns the ids of the networks the device can join by itself, however they were saved: one
	// set up by the Raspberry Pi Imager is treated like one from the setup page.
	SavedNetworks(ctx context.Context) ([]string, error)
	StartHotspot(ctx context.Context) error
	// StopHotspot succeeds when there is no hotspot to stop.
	StopHotspot(ctx context.Context) error
	JoinSaved(ctx context.Context, id string) error
	// Check refuses details that no network could have. Its errors are sentences for the owner, and it runs
	// nothing.
	Check(network Credentials) error
	// Join joins a new network, and only once that has worked saves it in place of every other one. The
	// hotspot must have been stopped.
	Join(ctx context.Context, network Credentials) error
	// Forget removes every saved network.
	Forget(ctx context.Context) error
	// NetworkName returns the name of the Wi-Fi network the device is on.
	NetworkName(ctx context.Context) (string, error)
	// Link says how the Wi-Fi is right now. It runs nothing and is cheap enough to poll.
	Link() Link
}

// Link is the state of the Wi-Fi interface.
type Link struct {
	// Address is the interface's IPv4 address, invalid while it is not connected.
	Address netip.Addr
	// SignalDBm is 0 when there is no signal to speak of.
	SignalDBm int
}

func (link Link) isHotspot() bool { return link.Address == hotspotAddress }

func (link Link) isHome() bool { return link.Address.IsValid() && !link.isHotspot() }

// Credentials are the name and password of a Wi-Fi network.
type Credentials struct {
	SSID     string
	Password string
}

var (
	sixtyFourHexDigits = regexp.MustCompile(`^[0-9A-Fa-f]{64}$`)
	controlCharacter   = regexp.MustCompile(`[\x00-\x1f\x7f]`)
)

// check refuses what no WPA network could have. Its errors are sentences for the owner.
func (network Credentials) check() error {
	if network.SSID == "" {
		return errors.New("Enter the name of your Wi-Fi.")
	}
	if len(network.SSID) > 32 || !utf8.ValidString(network.SSID) || controlCharacter.MatchString(network.SSID) {
		return errors.New("That Wi-Fi name isn't one a network can have. Check it and try again.")
	}
	if len(network.Password) < 8 {
		return errors.New("A Wi-Fi password has at least 8 characters. Check it and try again.")
	}
	// 64 hexadecimal digits are a key rather than a password
	if len(network.Password) > 63 && !sixtyFourHexDigits.MatchString(network.Password) ||
		!utf8.ValidString(network.Password) || controlCharacter.MatchString(network.Password) {
		return errors.New("That password isn't one a Wi-Fi network can have. Check it and try again.")
	}
	return nil
}

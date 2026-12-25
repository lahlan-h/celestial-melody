package wifi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/qr"
)

const (
	// DefaultHotspotName is the setup hotspot's unless HOTSPOT_SSID names another.
	DefaultHotspotName = "celestial-melody-setup"

	nmcliPath     = "/usr/bin/nmcli"
	wifiInterface = "wlan0"

	homeProfile    = "celestial-melody-home"
	joiningProfile = "celestial-melody-joining"
	hotspotProfile = "Hotspot"

	wifiProfileType = "802-11-wireless"

	// Questions are answered at once; the rest wait for the radio. nmcli's own limit is the shorter one, so that
	// it can say what went wrong before it is killed.
	questionTimeout   = 15 * time.Second
	activationWait    = "30"
	activationTimeout = 40 * time.Second

	// nmcli's exit status when the connection it was told to act on does not exist or is not active
	exitNoSuchConnection = 10
)

// NMCLI is the real NetworkManager, told what to do through nmcli.
type NMCLI struct {
	hotspotName string
	log         *log.Logger
	run         func(ctx context.Context, arguments ...string) (string, error)
}

// NewNMCLI returns the device's NetworkManager. A hotspot name that is empty, that no network can have or that
// is too long for the panel's QR code gives way to the default: a mistake in the device's settings must not
// leave it without a way in.
func NewNMCLI(hotspotName string, logger *log.Logger) *NMCLI {
	name := hotspotName
	if name == "" {
		name = DefaultHotspotName
	}
	if err := checkName(name); err != nil || !qr.Fits(joinCode(name, makePassword())) {
		logger.Printf("HOTSPOT_SSID is no network's name or does not fit in the QR code, so the hotspot is called %s",
			DefaultHotspotName)
		name = DefaultHotspotName
	}
	return &NMCLI{hotspotName: name, log: logger, run: runNMCLI}
}

func runNMCLI(ctx context.Context, arguments ...string) (string, error) {
	command := exec.CommandContext(ctx, nmcliPath, arguments...)
	// Nothing of the app's environment, which holds secrets. In the plain C locale nmcli mangles names that are
	// not ASCII.
	command.Env = []string{"LC_ALL=C.UTF-8"}
	command.WaitDelay = 2 * time.Second

	output, err := command.Output()
	if ctx.Err() != nil {
		return "", fmt.Errorf("nmcli did not finish: %w", ctx.Err())
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", fmt.Errorf("nmcli: %s: %w", strings.TrimSpace(string(exit.Stderr)), err)
	}
	return string(output), err
}

func (nmcli *NMCLI) ask(ctx context.Context, arguments ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, questionTimeout)
	defer cancel()
	return nmcli.run(ctx, arguments...)
}

// activate runs a command that brings a connection up.
func (nmcli *NMCLI) activate(ctx context.Context, arguments ...string) error {
	ctx, cancel := context.WithTimeout(ctx, activationTimeout)
	defer cancel()
	_, err := nmcli.run(ctx, append([]string{"--wait", activationWait}, arguments...)...)
	return err
}

// IsRunning reports whether NetworkManager answers.
func (nmcli *NMCLI) IsRunning(ctx context.Context) bool {
	output, err := nmcli.ask(ctx, "-t", "-f", "RUNNING", "general")
	return err == nil && strings.TrimSpace(output) == "running"
}

// SavedNetworks implements NetworkManager.
func (nmcli *NMCLI) SavedNetworks(ctx context.Context) ([]string, error) {
	profiles, err := nmcli.wifiProfiles(ctx)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, profile := range profiles {
		// One left behind by a join that a power cut interrupted has never been proven to work
		if profile.name != joiningProfile {
			ids = append(ids, profile.id)
		}
	}
	return ids, nil
}

// HotspotName implements NetworkManager.
func (nmcli *NMCLI) HotspotName() string { return nmcli.hotspotName }

// StartHotspot implements NetworkManager. One that is already running is started afresh.
func (nmcli *NMCLI) StartHotspot(ctx context.Context, password string) error {
	// The profile of the last start may hold another password, and deleting it stops a hotspot that is running
	if err := nmcli.deleteProfile(ctx, "id", hotspotProfile); err != nil {
		return withoutPassword(err, password)
	}
	// Said outright and not left to "nmcli device wifi hotspot": on the Pi no phone got as far as the radio noticing
	// it on the hotspot which that command makes, and one joined a hotspot with exactly these settings at once. Not
	// saved on the card: it is made anew at every start.
	_, err := nmcli.ask(ctx, "connection", "add", "save", "no", "type", "wifi", "ifname", wifiInterface,
		"con-name", hotspotProfile, "autoconnect", "no", "ssid", nmcli.hotspotName,
		"802-11-wireless.mode", "ap", "ipv4.method", "shared", "ipv6.method", "ignore",
		"wifi-sec.key-mgmt", "wpa-psk", "wifi-sec.proto", "rsn", "wifi-sec.pairwise", "ccmp", "wifi-sec.group", "ccmp",
		// The one that matters. Left to NetworkManager, the hotspot offers WPA3 (SAE) beside WPA2, and that is
		// the hotspot nothing could join; with this it offers WPA2 alone.
		"wifi-sec.pmf", "disable", "wifi-sec.psk", password)
	if err == nil {
		err = nmcli.activate(ctx, "connection", "up", "id", hotspotProfile)
	}
	return withoutPassword(err, password)
}

// StopHotspot implements NetworkManager.
func (nmcli *NMCLI) StopHotspot(ctx context.Context) error {
	_, err := nmcli.ask(ctx, "connection", "down", "id", hotspotProfile)
	return unlessMissing(err)
}

// JoinSaved implements NetworkManager.
func (nmcli *NMCLI) JoinSaved(ctx context.Context, id string) error {
	return nmcli.activate(ctx, "connection", "up", "uuid", id)
}

// Check implements NetworkManager.
func (nmcli *NMCLI) Check(network Credentials) error { return network.check() }

// Join implements NetworkManager. The network gets a profile of its own while it is tried, where "nmcli
// device wifi connect" would write a wrong password into the saved profile of the same network.
func (nmcli *NMCLI) Join(ctx context.Context, network Credentials) error {
	if err := nmcli.deleteProfile(ctx, "id", joiningProfile); err != nil {
		return err
	}
	// NetworkManager doesn't scan while it runs the hotspot, and only joins a network it has seen. A scan that
	// fails is no reason to give up: joining looks for the network once more.
	_, scanErr := nmcli.ask(ctx, "device", "wifi", "list", "--rescan", "yes")

	_, err := nmcli.ask(ctx, "connection", "add", "type", "wifi", "ifname", wifiInterface,
		"con-name", joiningProfile, "autoconnect", "no", "ssid", network.SSID,
		// This is WPA3 as well, where the network and the radio both have it
		"wifi-sec.key-mgmt", "wpa-psk", "wifi-sec.psk", network.Password)
	if err != nil {
		return withoutPassword(err, network.Password)
	}

	var id string
	err = nmcli.activate(ctx, "connection", "up", "id", joiningProfile)
	if err == nil {
		id, err = nmcli.keepJoined(ctx)
	}
	if err != nil {
		return errors.Join(withoutPassword(err, network.Password), scanErr,
			nmcli.deleteProfile(ctx, "id", joiningProfile))
	}

	if err := nmcli.deleteAllBut(ctx, id); err != nil {
		// The display is on the new network, which is what was asked for. An old one that stays saved does no harm.
		nmcli.log.Printf("an old network is still saved: %v", err)
	}
	return nil
}

// keepJoined turns the profile that has just worked into the saved home network and returns its id.
func (nmcli *NMCLI) keepJoined(ctx context.Context) (string, error) {
	output, err := nmcli.ask(ctx, "-g", "connection.uuid", "connection", "show", "id", joiningProfile)
	if err != nil {
		return "", err
	}
	id := strings.TrimSpace(output)
	_, err = nmcli.ask(ctx, "connection", "modify", "uuid", id,
		"connection.id", homeProfile, "connection.autoconnect", "yes")
	return id, err
}

// Forget implements NetworkManager.
func (nmcli *NMCLI) Forget(ctx context.Context) error {
	return nmcli.deleteAllBut(ctx, "")
}

func (nmcli *NMCLI) deleteAllBut(ctx context.Context, keptID string) error {
	profiles, err := nmcli.wifiProfiles(ctx)
	if err != nil {
		return err
	}
	var failures []error
	for _, profile := range profiles {
		if profile.id != keptID {
			failures = append(failures, nmcli.deleteProfile(ctx, "uuid", profile.id))
		}
	}
	return errors.Join(failures...)
}

func (nmcli *NMCLI) deleteProfile(ctx context.Context, by, value string) error {
	_, err := nmcli.ask(ctx, "connection", "delete", by, value)
	return unlessMissing(err)
}

// NetworkName implements NetworkManager.
func (nmcli *NMCLI) NetworkName(ctx context.Context) (string, error) {
	// Escaping is off and SSID is last, as a Wi-Fi name may itself contain nmcli's ":" separator. Without
	// "--rescan no" nmcli scans when its list is old, which takes the radio away from what it is doing.
	output, err := nmcli.ask(ctx,
		"-e", "no", "-t", "-f", "ACTIVE,SSID", "device", "wifi", "list", "--rescan", "no")
	if err != nil {
		return "", err
	}
	return parseActiveNetwork(output)
}

type profile struct{ id, name string }

// wifiProfiles returns every saved Wi-Fi network other than the setup hotspot.
func (nmcli *NMCLI) wifiProfiles(ctx context.Context) ([]profile, error) {
	// Escaping is off and NAME is last, as a profile's name may itself contain nmcli's ":" separator
	output, err := nmcli.ask(ctx, "-e", "no", "-g", "UUID,TYPE,NAME", "connection", "show")
	if err != nil {
		return nil, err
	}
	return parseWiFiProfiles(output)
}

func parseWiFiProfiles(output string) ([]profile, error) {
	var profiles []profile
	for line := range strings.Lines(output) {
		line = strings.TrimSuffix(line, "\n")
		if line == "" {
			continue
		}
		fields := strings.SplitN(line, ":", 3)
		if len(fields) != 3 || fields[0] == "" {
			return nil, fmt.Errorf("nmcli listed a connection as %q", line)
		}
		if fields[1] == wifiProfileType && fields[2] != hotspotProfile {
			profiles = append(profiles, profile{id: fields[0], name: fields[2]})
		}
	}
	return profiles, nil
}

func parseActiveNetwork(output string) (string, error) {
	for line := range strings.Lines(output) {
		if name, active := strings.CutPrefix(strings.TrimSuffix(line, "\n"), "yes:"); active {
			return name, nil
		}
	}
	return "", errors.New(wifiInterface + " is not on a Wi-Fi network")
}

// Link implements NetworkManager from what the kernel says, so that nothing has to be run.
func (nmcli *NMCLI) Link() Link {
	state, err := os.ReadFile("/sys/class/net/" + wifiInterface + "/operstate")
	// The address outlives a lost connection for a while, so it proves nothing by itself
	if err != nil || strings.TrimSpace(string(state)) != "up" {
		return Link{}
	}
	device, err := net.InterfaceByName(wifiInterface)
	if err != nil {
		return Link{}
	}
	addresses, err := device.Addrs()
	if err != nil {
		return Link{}
	}
	wireless, _ := os.ReadFile("/proc/net/wireless")
	return Link{Address: firstIPv4(addresses), SignalDBm: parseSignal(string(wireless))}
}

// PhonesOnHotspot implements NetworkManager. Every phone that joins asks this device for an address and for
// names, and the kernel notes whom it answered. It forgets them when the hotspot stops, and not before.
func (nmcli *NMCLI) PhonesOnHotspot() int {
	neighbours, _ := os.ReadFile("/proc/net/arp")
	return countNeighbours(string(neighbours))
}

// countNeighbours counts the devices on the interface in /proc/net/arp ("address type flags hardware-address
// mask device"). One that never answered has the flags 0x0.
func countNeighbours(neighbours string) int {
	count := 0
	for line := range strings.Lines(neighbours) {
		fields := strings.Fields(line)
		if len(fields) == 6 && fields[5] == wifiInterface && fields[2] != "0x0" {
			count++
		}
	}
	return count
}

func firstIPv4(addresses []net.Addr) netip.Addr {
	for _, address := range addresses {
		prefix, err := netip.ParsePrefix(address.String())
		// A link-local address is what a device gives itself when nobody gave it one
		if err == nil && prefix.Addr().Is4() && !prefix.Addr().IsLinkLocalUnicast() {
			return prefix.Addr()
		}
	}
	return netip.Addr{}
}

// parseSignal reads the interface's line of /proc/net/wireless ("wlan0: status link level ..."), and gives 0
// when there is no signal.
func parseSignal(wireless string) int {
	for line := range strings.Lines(wireless) {
		fields := strings.Fields(line)
		if len(fields) < 4 || fields[0] != wifiInterface+":" {
			continue
		}
		// A real signal in dBm is negative; the trailing full stop marks a value read for the first time
		if level, err := strconv.Atoi(strings.TrimSuffix(fields[3], ".")); err == nil && level < 0 {
			return level
		}
	}
	return 0
}

// unlessMissing passes over the failure to end something that is not there.
func unlessMissing(err error) error {
	var exit interface{ ExitCode() int }
	if errors.As(err, &exit) && exit.ExitCode() == exitNoSuchConnection {
		return nil
	}
	return err
}

// withoutPassword keeps a password that nmcli quotes in its complaint out of the log.
func withoutPassword(err error, password string) error {
	if err == nil {
		return nil
	}
	return errors.New(strings.ReplaceAll(err.Error(), password, "[password]"))
}

package wifi

import (
	"bytes"
	"context"
	"errors"
	"log"
	"net"
	"net/netip"
	"slices"
	"strings"
	"testing"
)

// The outputs below are nmcli 1.52.1's own, Debian trixie's version, taken from NetworkManager driving
// simulated radios in a virtual machine.
const (
	connectionsOutput = `6f5f06b9-295c-4354-802e-b0f030d99bb9:802-11-wireless:celestial-melody-home
bc6c7ce1-b654-4497-9d77-b847b3607373:loopback:lo
63f783c4-222e-4070-ad0e-075e8c822206:802-11-wireless:Hotspot
`
	noNetworksOutput = "bc6c7ce1-b654-4497-9d77-b847b3607373:loopback:lo\n"
	joiningIDOutput  = "0b9f4d5a-7e5c-4f0a-9f0e-3a6c1d2e4b58\n"

	wrongPasswordComplaint = `Passwords or encryption keys are required to access the wireless network 'Home: Net'.
Warning: password for '802-11-wireless-security.psk' not given in 'passwd-file' and nmcli cannot ask without '--ask' option.
Error: Connection activation failed: Secrets were required, but not provided`
	outOfRangeComplaint = "Error: Connection activation failed: The Wi-Fi network could not be found"
	notActiveComplaint  = "Error: 'Hotspot' is not an active connection.\nError: no active connection provided."
)

// exitError is a failure of nmcli with its exit status.
type exitError struct {
	complaint string
	status    int
}

func (err *exitError) Error() string { return err.complaint }
func (err *exitError) ExitCode() int { return err.status }

// script answers nmcli's commands by the first rule whose words the command contains, and with nothing where
// there is none.
type script struct {
	rules []rule
	calls []string
}

type rule struct {
	words  string
	output string
	err    error
}

func (script *script) run(_ context.Context, arguments ...string) (string, error) {
	call := strings.Join(arguments, " ")
	script.calls = append(script.calls, call)
	for _, rule := range script.rules {
		if strings.Contains(call, rule.words) {
			return rule.output, rule.err
		}
	}
	return "", nil
}

func scripted(rules ...rule) (*NMCLI, *script) {
	script := &script{rules: rules}
	nmcli := NewNMCLI("", log.New(&bytes.Buffer{}, "", 0))
	nmcli.run = script.run
	return nmcli, script
}

var (
	_ NetworkManager = (*NMCLI)(nil)
	_ NetworkManager = (*Fake)(nil)
)

var missing = &exitError{"Error: cannot delete unknown connection(s): 'celestial-melody-joining'.", 10}

func TestJoiningSavesTheNewNetworkBeforeTheOldOnesGo(t *testing.T) {
	const old = "11111111-0000-4000-8000-000000000000:802-11-wireless:netplan-wlan0-Old: Net\n"
	nmcli, script := scripted(
		rule{words: "delete id", err: missing},
		rule{words: "-g connection.uuid", output: joiningIDOutput},
		rule{words: "UUID,TYPE,NAME", output: old + connectionsOutput + strings.TrimSpace(joiningIDOutput) +
			":802-11-wireless:celestial-melody-home\n"},
	)
	if err := nmcli.Join(t.Context(), homeWiFi); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"connection delete id celestial-melody-joining",
		"device wifi list --rescan yes",
		"connection add type wifi ifname wlan0 con-name celestial-melody-joining autoconnect no ssid Home: Net " +
			"wifi-sec.key-mgmt wpa-psk wifi-sec.psk rightpassword",
		"--wait 30 connection up id celestial-melody-joining",
		"-g connection.uuid connection show id celestial-melody-joining",
		"connection modify uuid 0b9f4d5a-7e5c-4f0a-9f0e-3a6c1d2e4b58 connection.id celestial-melody-home " +
			"connection.autoconnect yes",
		"-e no -g UUID,TYPE,NAME connection show",
		"connection delete uuid 11111111-0000-4000-8000-000000000000",
		"connection delete uuid 6f5f06b9-295c-4354-802e-b0f030d99bb9",
	}
	if !slices.Equal(script.calls, want) {
		t.Errorf("nmcli was told\n%s\nwant\n%s", strings.Join(script.calls, "\n"), strings.Join(want, "\n"))
	}
}

func TestAFailedJoinRemovesOnlyItsOwnProfile(t *testing.T) {
	for step, failing := range map[string]rule{
		"adding the network": {words: "connection add",
			err: &exitError{"Error: failed to modify psk: 'rightpassword' is not a valid PSK.", 2}},
		"a wrong password":    {words: "connection up", err: &exitError{wrongPasswordComplaint, 4}},
		"a network not there": {words: "connection up", err: &exitError{outOfRangeComplaint, 4}},
		"a timeout":           {words: "connection up", err: context.DeadlineExceeded},
		"asking for its id":   {words: "-g connection.uuid", err: &exitError{"Error: Timeout expired.", 3}},
		"keeping it":          {words: "connection modify", err: &exitError{"Error: Insufficient privileges", 1}},
	} {
		t.Run(step, func(t *testing.T) {
			nmcli, script := scripted(failing, rule{words: "UUID,TYPE,NAME", output: connectionsOutput})
			err := nmcli.Join(t.Context(), homeWiFi)
			if err == nil {
				t.Fatal("the join was reported as successful")
			}
			if strings.Contains(err.Error(), homeWiFi.Password) {
				t.Errorf("the password is in the error: %v", err)
			}
			for _, call := range script.calls {
				if strings.Contains(call, "delete") && call != "connection delete id celestial-melody-joining" {
					t.Errorf("a saved network was touched: %s", call)
				}
			}
		})
	}
}

func TestAFailedScanDoesNotStopAJoin(t *testing.T) {
	nmcli, _ := scripted(
		rule{words: "--rescan yes", err: &exitError{"Error: Scanning not allowed immediately following previous scan", 1}},
		rule{words: "-g connection.uuid", output: joiningIDOutput},
	)
	if err := nmcli.Join(t.Context(), homeWiFi); err != nil {
		t.Error(err)
	}
}

func TestAnOldNetworkThatCannotBeDeletedDoesNotUndoAJoin(t *testing.T) {
	nmcli, _ := scripted(
		rule{words: "-g connection.uuid", output: joiningIDOutput},
		rule{words: "UUID,TYPE,NAME", output: connectionsOutput},
		rule{words: "delete uuid", err: &exitError{"Error: Timeout expired.", 3}},
	)
	if err := nmcli.Join(t.Context(), homeWiFi); err != nil {
		t.Error(err)
	}
}

func TestForgettingDeletesEveryNetworkButTheHotspotAndReportsWhatIsLeft(t *testing.T) {
	const second = "22222222-0000-4000-8000-000000000000:802-11-wireless:preconfigured\n"
	failure := &exitError{"Error: Connection deletion failed.", 7}
	nmcli, script := scripted(
		rule{words: "UUID,TYPE,NAME", output: connectionsOutput + second},
		rule{words: "delete uuid 6f5f06b9", err: failure},
	)

	if err := nmcli.Forget(t.Context()); !errors.Is(err, failure) {
		t.Errorf("Forget = %v, want the failure", err)
	}
	want := []string{
		"-e no -g UUID,TYPE,NAME connection show",
		"connection delete uuid 6f5f06b9-295c-4354-802e-b0f030d99bb9",
		"connection delete uuid 22222222-0000-4000-8000-000000000000",
	}
	if !slices.Equal(script.calls, want) {
		t.Errorf("nmcli was told %q, want %q", script.calls, want)
	}
}

func TestOnlyNetworksThatHaveWorkedCountAsSaved(t *testing.T) {
	cases := map[string]struct {
		output string
		want   []string
	}{
		"a fresh device":          {noNetworksOutput, nil},
		"one network and hotspot": {connectionsOutput, []string{"6f5f06b9-295c-4354-802e-b0f030d99bb9"}},
		"a join cut short": {"33333333-0000-4000-8000-000000000000:802-11-wireless:celestial-melody-joining\n",
			nil},
		"a name with colons, like the hotspot's": {
			"44444444-0000-4000-8000-000000000000:802-11-wireless:Hotspot: upstairs\n",
			[]string{"44444444-0000-4000-8000-000000000000"}},
	}
	for name, test := range cases {
		nmcli, _ := scripted(rule{words: "UUID,TYPE,NAME", output: test.output})
		if got, err := nmcli.SavedNetworks(t.Context()); err != nil || !slices.Equal(got, test.want) {
			t.Errorf("%s: %v, %v, want %v", name, got, err, test.want)
		}
	}

	nmcli, _ := scripted(rule{words: "UUID,TYPE,NAME", output: "something else entirely\n"})
	if got, err := nmcli.SavedNetworks(t.Context()); err == nil {
		t.Errorf("an answer that makes no sense was read as %v", got)
	}
}

func TestStoppingAHotspotThatIsNotOnSucceeds(t *testing.T) {
	nmcli, _ := scripted(rule{words: "connection down", err: &exitError{notActiveComplaint, 10}})
	if err := nmcli.StopHotspot(t.Context()); err != nil {
		t.Error(err)
	}

	nmcli, _ = scripted(rule{words: "connection down", err: &exitError{"Error: Timeout expired.", 3}})
	if err := nmcli.StopHotspot(t.Context()); err == nil {
		t.Error("a real failure was passed over")
	}
}

func TestTheHotspotIsMadeAnewWithoutProtectedManagementFramesAndInMemoryOnly(t *testing.T) {
	nmcli, script := scripted(rule{words: "connection delete", err: &exitError{"Error: unknown connection 'Hotspot'.", 10}})
	if err := nmcli.StartHotspot(t.Context(), "k7m2x9qphd4t"); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"connection delete id Hotspot",
		"connection add save no type wifi ifname wlan0 con-name Hotspot autoconnect no ssid celestial-melody-setup" +
			" 802-11-wireless.mode ap ipv4.method shared ipv6.method ignore" +
			" wifi-sec.key-mgmt wpa-psk wifi-sec.proto rsn wifi-sec.pairwise ccmp wifi-sec.group ccmp" +
			" wifi-sec.pmf disable wifi-sec.psk k7m2x9qphd4t",
		"--wait 30 connection up id Hotspot",
	}
	if !slices.Equal(script.calls, want) {
		t.Errorf("nmcli was asked %q", script.calls)
	}
}

func TestAHotspotThatCannotBeMadeIsNotStartedAndItsPasswordStaysOutOfTheComplaint(t *testing.T) {
	for name, failing := range map[string]string{
		"the old one stays": "connection delete", "none is added": "connection add", "it does not come up": "connection up",
	} {
		t.Run(name, func(t *testing.T) {
			nmcli, script := scripted(rule{words: failing, err: &exitError{"Error: no, not with k7m2x9qphd4t.", 4}})
			err := nmcli.StartHotspot(t.Context(), "k7m2x9qphd4t")
			if err == nil || strings.Contains(err.Error(), "k7m2x9qphd4t") {
				t.Errorf("the complaint is %v", err)
			}
			if last := script.calls[len(script.calls)-1]; !strings.Contains(last, failing) {
				t.Errorf("it went on to %q", last)
			}
		})
	}
}

func TestTheHotspotHasTheConfiguredNameOrTheDefault(t *testing.T) {
	for _, test := range []struct {
		configured, want string
		logs             bool
	}{
		{"", "celestial-melody-setup", false},
		{"Ada's display", "Ada's display", false},
		{strings.Repeat("x", 23), strings.Repeat("x", 23), false},
		{strings.Repeat("x", 24), "celestial-melody-setup", true}, // too long for the QR code
		{strings.Repeat(";", 12), "celestial-melody-setup", true}, // each is two characters there
		{"two\nlines", "celestial-melody-setup", true},
	} {
		logged := &bytes.Buffer{}
		nmcli := NewNMCLI(test.configured, log.New(logged, "", 0))
		script := &script{}
		nmcli.run = script.run
		if err := nmcli.StartHotspot(t.Context(), "k7m2x9qphd4t"); err != nil {
			t.Fatal(err)
		}
		if len(script.calls) != 3 || !strings.Contains(script.calls[1], " ssid "+test.want+" 802-11-wireless.mode ap ") ||
			nmcli.HotspotName() != test.want || (logged.Len() > 0) != test.logs {
			t.Errorf("%q: %q, logged %q", test.configured, script.calls, logged)
		}
	}
}

func TestThePhonesOnTheHotspotAreThoseTheKernelHasAnswered(t *testing.T) {
	const neighbours = `IP address       HW type     Flags       HW address            Mask     Device
10.42.0.57       0x1         0x2         02:00:00:00:01:00     *        wlan0
10.42.0.58       0x1         0x0         00:00:00:00:00:00     *        wlan0
192.168.1.1      0x1         0x2         02:00:00:00:02:00     *        eth0
`
	if got := countNeighbours(neighbours); got != 1 {
		t.Errorf("%d phones, want 1", got)
	}
	if got := countNeighbours(""); got != 0 {
		t.Errorf("%d phones without a list", got)
	}
}

func TestTheNetworkNameIsReadWhateverItContains(t *testing.T) {
	for output, want := range map[string]string{
		"yes:Home: Net\n": "Home: Net",
		"no:Neighbour\nno:\nyes:Café 🏠 \\ a:b\n": "Café 🏠 \\ a:b",
		"no:yes:trap\nyes:Home \n":               "Home ",
	} {
		nmcli, _ := scripted(rule{words: "ACTIVE,SSID", output: output})
		if got, err := nmcli.NetworkName(t.Context()); err != nil || got != want {
			t.Errorf("%q: %q, %v, want %q", output, got, err, want)
		}
	}
	nmcli, _ := scripted(rule{words: "ACTIVE,SSID", output: "no:Neighbour\n"})
	if got, err := nmcli.NetworkName(t.Context()); err == nil {
		t.Errorf("off the Wi-Fi the name is %q", got)
	}
}

func TestNetworkManagerRunsOnlyWhenItSaysSo(t *testing.T) {
	for _, test := range []struct {
		rule rule
		want bool
	}{
		{rule{output: "running\n"}, true},
		{rule{output: "not running\n"}, false},
		{rule{err: &exitError{"Error: NetworkManager is not running.", 8}}, false},
	} {
		nmcli, _ := scripted(test.rule)
		if got := nmcli.IsRunning(t.Context()); got != test.want {
			t.Errorf("%+v: %v", test.rule, got)
		}
	}
}

func TestDetailsNoNetworkCouldHaveAreRefused(t *testing.T) {
	const password = "rightpassword"
	for _, accepted := range []Credentials{
		{"H", "12345678"}, {strings.Repeat("h", 32), strings.Repeat("p", 63)}, {"-x", "-pass \\word:1"},
		{"Café 🏠", "pässwörter"}, {"Home", strings.Repeat("0aF9", 16)},
	} {
		if err := accepted.check(); err != nil {
			t.Errorf("%q was refused: %v", accepted, err)
		}
	}
	for _, refused := range []Credentials{
		{"", password}, {strings.Repeat("h", 33), password}, {"Ho\nme", password}, {"Ho\x00me", password},
		{"\xff\xfe", password}, {"Home", ""}, {"Home", "1234567"}, {"Home", "rightpass\nword"},
		{"Home", strings.Repeat("p", 64)}, {"Home", strings.Repeat("0", 65)},
	} {
		if refused.check() == nil {
			t.Errorf("%q was accepted", refused)
		}
	}
}

func TestTheAddressIsTheFirstRealIPv4One(t *testing.T) {
	parse := func(texts ...string) []net.Addr {
		var addresses []net.Addr
		for _, text := range texts {
			address, network, err := net.ParseCIDR(text)
			if err != nil {
				t.Fatal(err)
			}
			network.IP = address
			addresses = append(addresses, network)
		}
		return addresses
	}
	for _, test := range []struct {
		addresses []net.Addr
		want      netip.Addr
	}{
		{parse("192.168.77.86/24", "fe80::1/64"), netip.MustParseAddr("192.168.77.86")},
		{parse("fe80::1/64", "169.254.3.4/16", "10.0.0.7/8"), netip.MustParseAddr("10.0.0.7")},
		{parse("fe80::1/64"), netip.Addr{}},
		{nil, netip.Addr{}},
	} {
		if got := firstIPv4(test.addresses); got != test.want {
			t.Errorf("%v: %v, want %v", test.addresses, got, test.want)
		}
	}
	if link := (Link{Address: netip.MustParseAddr("10.42.0.1")}); link.isHome() || !link.isHotspot() {
		t.Error("the hotspot counts as a home network")
	}
}

func TestTheSignalIsReadOrUnknown(t *testing.T) {
	const header = "Inter-| sta-|   Quality        |   Discarded packets               | Missed | WE\n" +
		" face | tus | link level noise |  nwid  crypt   frag  retry   misc | beacon | 22\n"
	for content, want := range map[string]int{
		header + " wlan0: 0000   70.  -30.  -256        0      0      0      0     13        0\n": -30,
		header + " wlan0: 0000    0     0     0        0      0      0      0      0        0\n":  0,
		header + "  p2p0: 0000   70.  -30.  -256        0      0      0      0     13        0\n": 0,
		header + " wlan0: 0000   70.\n": 0,
		header:                          0,
		"":                              0,
	} {
		if got := parseSignal(content); got != want {
			t.Errorf("%q: %d, want %d", content, got, want)
		}
	}
}

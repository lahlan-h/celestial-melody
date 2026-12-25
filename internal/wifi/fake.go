package wifi

import (
	"context"
	"errors"
	"net/netip"
	"slices"
	"sync"
	"time"
)

const (
	// fakeWrongPassword is the one password that the fake's home network turns down.
	fakeWrongPassword = "wrong"
	fakeJoinTime      = 3 * time.Second
	fakeSignalDBm     = -55
)

var fakeHomeAddress = netip.AddrFrom4([4]byte{192, 168, 1, 20})

// Fake is a NetworkManager that joins every network except with the password "wrong". It stands in for the
// real one in --dev and in tests.
type Fake struct {
	mutex sync.Mutex

	saved   []string
	name    string
	address netip.Addr
	// password is the hotspot's, and phones how many have joined it
	password string
	phones   int

	// The rest is for tests: what is out of order, and what has been asked for
	notRunning bool
	outOfReach bool
	failing    map[string]error
	calls      []string
}

// NewFake returns a device that is on the named home network, or a fresh one when the name is empty.
func NewFake(network string) *Fake {
	fake := &Fake{failing: map[string]error{}}
	if network != "" {
		fake.joinHome(network)
	}
	return fake
}

// Connect puts the device on the named home network without the setup page.
func (fake *Fake) Connect(network string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.joinHome(network)
}

func (fake *Fake) joinHome(network string) {
	fake.saved, fake.name, fake.address = []string{network}, network, fakeHomeAddress
}

// begin notes a call and returns the failure a test has arranged for it.
func (fake *Fake) begin(call string) error {
	fake.calls = append(fake.calls, call)
	return fake.failing[call]
}

// IsRunning implements NetworkManager.
func (fake *Fake) IsRunning(context.Context) bool {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return !fake.notRunning
}

// SavedNetworks implements NetworkManager.
func (fake *Fake) SavedNetworks(context.Context) ([]string, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if err := fake.begin("saved"); err != nil {
		return nil, err
	}
	return slices.Clone(fake.saved), nil
}

// HotspotName implements NetworkManager.
func (fake *Fake) HotspotName() string { return DefaultHotspotName }

// StartHotspot implements NetworkManager.
func (fake *Fake) StartHotspot(_ context.Context, password string) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	err := fake.begin("hotspot")
	if err == nil {
		fake.name, fake.address, fake.password, fake.phones = "", HotspotAddress, password, 0
	}
	return err
}

// StopHotspot implements NetworkManager.
func (fake *Fake) StopHotspot(context.Context) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	err := fake.begin("stop hotspot")
	if err == nil {
		fake.name, fake.address = "", netip.Addr{}
	}
	return err
}

// JoinSaved implements NetworkManager.
func (fake *Fake) JoinSaved(ctx context.Context, id string) error {
	sleep(ctx, fakeJoinTime)

	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	err := fake.begin("join saved")
	if err == nil && fake.outOfReach {
		err = errors.New("the Wi-Fi network could not be found")
	}
	if err == nil {
		fake.joinHome(id)
	}
	return err
}

// Check implements NetworkManager. The password "wrong" is too short to be one, and is let through to fail.
func (fake *Fake) Check(network Credentials) error {
	if network.Password == fakeWrongPassword {
		return nil
	}
	return network.check()
}

// Join implements NetworkManager.
func (fake *Fake) Join(ctx context.Context, network Credentials) error {
	sleep(ctx, fakeJoinTime)

	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	err := fake.begin("join")
	if err == nil && network.Password == fakeWrongPassword {
		err = errors.New("secrets were required, but not provided")
	}
	if err == nil {
		fake.joinHome(network.SSID)
	}
	return err
}

// Forget implements NetworkManager.
func (fake *Fake) Forget(context.Context) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	err := fake.begin("forget")
	if err == nil {
		fake.saved = nil
		fake.name, fake.address = "", netip.Addr{}
	}
	return err
}

// NetworkName implements NetworkManager.
func (fake *Fake) NetworkName(context.Context) (string, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.name, fake.begin("name")
}

// PhonesOnHotspot implements NetworkManager.
func (fake *Fake) PhonesOnHotspot() int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.phones
}

// Link implements NetworkManager.
func (fake *Fake) Link() Link {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	link := Link{Address: fake.address}
	if link.isHome() {
		link.SignalDBm = fakeSignalDBm
	}
	return link
}

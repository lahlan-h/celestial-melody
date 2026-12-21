package device

import (
	"sync"
)

// Fake is a Source whose metrics are whatever was last set. It stands in for the device in --dev and
// in tests.
type Fake struct {
	mutex    sync.Mutex
	snapshot Snapshot
}

// NewFake returns a fake that reports a healthy, idle Pi Zero 2 W.
func NewFake() *Fake {
	return &Fake{snapshot: Snapshot{
		TemperatureCelsius: Of(48.0),
		UptimeSeconds:      Of(3600.0),
		Memory:             Of(Memory{TotalBytes: 415 << 20, AvailableBytes: 260 << 20}),
		Load:               Of(Load{One: 0.6, Five: 0.6, Fifteen: 0.5}),
		Disk:               Of(Disk{TotalBytes: 2 << 30, FreeBytes: 1800 << 20}),
		Throttle:           Missing[Throttle]("unknown: this kernel does not expose get_throttled"),
		UnderVoltage:       Of(false),
		WiFi:               Of(WiFi{Interface: "wlan0", SignalDBm: -55}),
	}}
}

// Set replaces every metric the fake reports.
func (fake *Fake) Set(snapshot Snapshot) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.snapshot = snapshot
}

// Temperature returns the temperature last set.
func (fake *Fake) Temperature() Reading[float64] {
	return fake.Snapshot().TemperatureCelsius
}

// Snapshot returns the metrics last set.
func (fake *Fake) Snapshot() Snapshot {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.snapshot
}

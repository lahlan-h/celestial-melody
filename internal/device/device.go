// Package device reports the health of the computer the app runs on: temperature, memory, disk, power
// and Wi-Fi. Every value is read from /proc and /sys, so nothing is ever spawned to get one.
package device

import (
	"encoding/json"
)

// Reading is one metric: a real value, or the reason there is none. Its zero value is "not available",
// so a metric nobody filled in can never pass for a measurement.
type Reading[T any] struct {
	// Value means something only when Available is true.
	Value     T
	Available bool
	// Reason says why there is no value.
	Reason string
}

// Of returns a reading that holds a real value.
func Of[T any](value T) Reading[T] {
	return Reading[T]{Value: value, Available: true}
}

// Missing returns a reading with no value and the reason why.
func Missing[T any](reason string) Reading[T] {
	return Reading[T]{Reason: reason}
}

// MarshalJSON writes {"value": ...} or {"unavailable": "reason"}, never both, so a page cannot show the
// zero of a metric that was not read.
func (reading Reading[T]) MarshalJSON() ([]byte, error) {
	if !reading.Available {
		return json.Marshal(struct {
			Unavailable string `json:"unavailable"`
		}{reading.Reason})
	}
	return json.Marshal(struct {
		Value T `json:"value"`
	}{reading.Value})
}

// Memory is the RAM the kernel manages and how much of it programs could still take.
type Memory struct {
	TotalBytes     uint64 `json:"total_bytes"`
	AvailableBytes uint64 `json:"available_bytes"`
}

// Load is the kernel's load average over the last one, five and fifteen minutes.
type Load struct {
	One     float64 `json:"one"`
	Five    float64 `json:"five"`
	Fifteen float64 `json:"fifteen"`
}

// Disk is the size of one filesystem and the space an unprivileged program can still fill.
type Disk struct {
	TotalBytes uint64 `json:"total_bytes"`
	FreeBytes  uint64 `json:"free_bytes"`
}

// Throttle is the Raspberry Pi firmware's get_throttled value, decoded. The Occurred flags are sticky
// in the firmware; the Now flags are the state at the last time the kernel asked.
type Throttle struct {
	UnderVoltageNow              bool `json:"under_voltage_now"`
	UnderVoltageOccurred         bool `json:"under_voltage_occurred"`
	FrequencyCappedNow           bool `json:"frequency_capped_now"`
	FrequencyCappedOccurred      bool `json:"frequency_capped_occurred"`
	ThrottledNow                 bool `json:"throttled_now"`
	ThrottledOccurred            bool `json:"throttled_occurred"`
	SoftTemperatureLimitNow      bool `json:"soft_temperature_limit_now"`
	SoftTemperatureLimitOccurred bool `json:"soft_temperature_limit_occurred"`
}

// WiFi is the signal of the wireless interface that is connected to a network.
type WiFi struct {
	Interface string `json:"interface"`
	SignalDBm int    `json:"signal_dbm"`
}

// Snapshot is every metric at one moment. Each can be unavailable without affecting the others.
type Snapshot struct {
	TemperatureCelsius Reading[float64] `json:"temperature_celsius"`
	UptimeSeconds      Reading[float64] `json:"uptime_seconds"`
	Memory             Reading[Memory]  `json:"memory"`
	Load               Reading[Load]    `json:"load"`
	Disk               Reading[Disk]    `json:"disk"`
	// Throttle is available only on kernels up to 6.6: later Raspberry Pi kernels removed the file.
	Throttle Reading[Throttle] `json:"throttle"`
	// UnderVoltage is true when the supply sagged during the kernel's last two-second check. It is the
	// one throttle flag that current Raspberry Pi kernels still expose.
	UnderVoltage Reading[bool] `json:"under_voltage"`
	WiFi         Reading[WiFi] `json:"wifi"`
}

// Source is where the app gets its metrics: the real computer, or a fake.
type Source interface {
	// Temperature reads only the SoC temperature, for the thermal governor's once-a-second check.
	Temperature() Reading[float64]
	// Snapshot reads every metric.
	Snapshot() Snapshot
}

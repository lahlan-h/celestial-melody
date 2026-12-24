package mimic

import (
	"context"
	"io"
	"slices"

	"github.com/lahlan-h/celestial-melody/internal/wifi"
)

// The keys that turn the switches of the device, each shown before the line that it changes
const (
	keyInternet    = 'i'
	keySetup       = 'w'
	keyMusic       = 'm'
	keyClock       = 'c'
	keyTemperature = 't'
	keyCardFull    = 'f'
	keyUpdate      = 'u'
	keyQuit        = 'q'
)

var (
	// What the dashboard's Preview sheet offers: ordinary, warm enough to be dimmed, and too warm to stay on
	switchTemperatures = []float64{48, 76, 85}
	// The states of an update in the words of /api/dev, in the order they follow each other
	switchUpdates = []string{"none", "available", "installing", "failed"}
)

// turned returns the change of /api/dev that a key asks for as the switches stand, or nil for a key that asks for none.
func turned(key byte, now deviceSwitches) map[string]any {
	switch key {
	case keyInternet:
		return map[string]any{"offline": !now.Offline}
	case keySetup:
		if now.Setup == wifi.SetupDone {
			return map[string]any{"setup": wifi.SetupNeeded}
		}
		return map[string]any{"setup": wifi.SetupDone}
	case keyMusic:
		return map[string]any{"music": !now.Music}
	case keyClock:
		return map[string]any{"clock_synced": !now.ClockSynced}
	case keyTemperature:
		return map[string]any{"temperature_c": following(switchTemperatures, now.TemperatureC)}
	case keyCardFull:
		return map[string]any{"storage_full": !now.StorageFull}
	case keyUpdate:
		return map[string]any{"update": following(switchUpdates, now.Update)}
	}
	return nil
}

// following returns the choice after the present one, and the first after the last or after one that is not a choice.
func following[Choice comparable](choices []Choice, present Choice) Choice {
	return choices[(slices.Index(choices, present)+1)%len(choices)]
}

// readKeys hands on the keys that are pressed. A read from a terminal cannot be interrupted, so this ends with the
// keys or at the first key after the context, and nobody waits for it.
func readKeys(ctx context.Context, keys io.Reader, pressed chan<- byte) {
	key := make([]byte, 1)
	for {
		if _, err := keys.Read(key); err != nil {
			return
		}
		select {
		case pressed <- key[0]:
		case <-ctx.Done():
			return
		}
	}
}

// obeyKeys turns a switch for each key that asks for one and hands on the state that follows, so that the screen
// answers the key at once. It returns when the context ends or the key to quit is pressed.
func (d device) obeyKeys(ctx context.Context, pressed <-chan byte, states chan<- deviceState, log io.Writer) {
	for {
		var key byte
		select {
		case key = <-pressed:
		case <-ctx.Done():
			return
		}
		if key == keyQuit {
			return
		}

		state := d.readState(ctx)
		if change := turned(key, state.switches); change != nil && state.failure == nil {
			if err := d.turnSwitches(ctx, change); err != nil && ctx.Err() == nil {
				io.WriteString(log, "the key "+string(key)+" changed nothing: "+err.Error()+"\n")
			}
			state = d.readState(ctx)
		}
		select {
		case states <- state:
		case <-ctx.Done():
			return
		}
	}
}

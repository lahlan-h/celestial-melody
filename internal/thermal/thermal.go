// Package thermal decides, from the SoC temperature, how far to dim the panel and when to switch it off.
//
// The LEDs are the main source of heat when the picture is bright, and the panel's refresh thread is the
// main CPU load whatever is shown. Producing frames is a few percent of one core, so the frame rate is
// deliberately not something this package touches: lowering it would cool nothing.
package thermal

import (
	"errors"
	"fmt"
	"math"
)

// Stages name what the governor is doing, for the status page.
const (
	StageNormal  = "normal"
	StageDimming = "dimming"
	StageOff     = "off"
	StageUnknown = "unknown"
)

// Config holds the governor's thresholds. The defaults are estimates to be tuned in the closed housing.
type Config struct {
	// DimAtCelsius is the temperature up to which the brightness is not capped. From there the cap falls in a
	// straight line to FloorPercent at OffAtCelsius.
	DimAtCelsius float64
	// OffAtCelsius is the temperature from which the panel is switched off.
	OffAtCelsius float64
	// RecoverCelsius is the temperature at which a panel that was switched off returns. It is well under
	// DimAtCelsius so that the panel does not soon have to go off again.
	RecoverCelsius float64
	// SlackCelsius is how far it has to cool before the cap rises again. It is more than a reading wavers, or
	// the picture would pump with every degree up and down.
	SlackCelsius float64
	// FloorPercent is the lowest the brightness cap goes.
	FloorPercent int
	// StepPercent is the most the cap moves per reading. It is small so that dimming is never seen as a jump.
	StepPercent int
}

// DefaultConfig returns the thresholds used until the hardware says otherwise.
func DefaultConfig() Config {
	return Config{
		DimAtCelsius:   70,
		OffAtCelsius:   78,
		RecoverCelsius: 65,
		SlackCelsius:   2,
		FloorPercent:   20,
		StepPercent:    1,
	}
}

func (config Config) validate() error {
	if !(config.RecoverCelsius < config.DimAtCelsius && config.DimAtCelsius < config.OffAtCelsius) {
		return fmt.Errorf("thermal thresholds must rise: recover %v, dim at %v, off at %v",
			config.RecoverCelsius, config.DimAtCelsius, config.OffAtCelsius)
	}
	if config.SlackCelsius < 0 {
		return errors.New("thermal slack must not be negative")
	}
	if config.FloorPercent < 1 || config.FloorPercent > 100 {
		return fmt.Errorf("thermal brightness floor %d is outside 1..100", config.FloorPercent)
	}
	if config.StepPercent < 1 {
		return errors.New("thermal brightness step must be at least 1")
	}
	return nil
}

// capAt is the point on the line at that temperature.
func (config Config) capAt(celsius float64) int {
	way := (celsius - config.DimAtCelsius) / (config.OffAtCelsius - config.DimAtCelsius)
	return 100 - int(math.Round(min(max(way, 0), 1)*float64(100-config.FloorPercent)))
}

// Output is what the app must do after a reading.
type Output struct {
	// BrightnessCapPercent limits the brightness sent to the panel. 100 means no limit.
	BrightnessCapPercent int
	// PanelOff asks for the panel to be switched off, which also stops its refresh thread.
	PanelOff bool
	// Stage is one of the Stage constants.
	Stage string
}

// EffectiveBrightness is the brightness to send to the panel for the brightness the user chose.
func (output Output) EffectiveBrightness(userPercent int) int {
	return max(1, min(userPercent, output.BrightnessCapPercent))
}

// Governor is the over-temperature state machine. It holds no clock: the caller gives it one reading a
// second, so StepPercent is a rate per second.
type Governor struct {
	config     Config
	capPercent int
	panelOff   bool
}

// New returns a governor that starts with no cap and the panel on.
func New(config Config) (*Governor, error) {
	if err := config.validate(); err != nil {
		return nil, err
	}
	return &Governor{config: config, capPercent: 100}, nil
}

// Observe takes one temperature reading and returns what to do.
func (governor *Governor) Observe(celsius float64) Output {
	config := governor.config

	if celsius >= config.OffAtCelsius {
		governor.panelOff = true
	} else if celsius <= config.RecoverCelsius {
		governor.panelOff = false
	}
	if governor.panelOff {
		// The panel comes back dim and climbs from there, instead of at the brightness that overheated it
		governor.capPercent = config.FloorPercent
		return governor.output(governor.stage())
	}

	highest, lowest := config.capAt(celsius), config.capAt(celsius+config.SlackCelsius)
	switch {
	case governor.capPercent > highest:
		governor.capPercent = max(governor.capPercent-config.StepPercent, highest)
	case governor.capPercent < lowest:
		governor.capPercent = min(governor.capPercent+config.StepPercent, lowest)
	}

	return governor.output(governor.stage())
}

// ObserveFailure records that the temperature could not be read. The last decision stands: a panel that
// is on stays on, because a broken sensor is no evidence of heat, and one that was switched off for heat
// stays off, because it is no evidence of cooling either.
func (governor *Governor) ObserveFailure() Output {
	return governor.output(StageUnknown)
}

func (governor *Governor) stage() string {
	switch {
	case governor.panelOff:
		return StageOff
	case governor.capPercent < 100:
		return StageDimming
	default:
		return StageNormal
	}
}

func (governor *Governor) output(stage string) Output {
	return Output{BrightnessCapPercent: governor.capPercent, PanelOff: governor.panelOff, Stage: stage}
}

package thermal

import (
	"math"
	"testing"
)

// A step is one second: a reading (or a failed one) and what the governor must answer.
type step struct {
	celsius float64
	failed  bool
	want    Output
}

func reading(celsius float64, capPercent int, panelOff bool, stage string) step {
	return step{celsius: celsius, want: Output{capPercent, panelOff, stage}}
}

func failure(capPercent int, panelOff bool, stage string) step {
	return step{failed: true, want: Output{capPercent, panelOff, stage}}
}

// The test thresholds are the defaults with a coarser step, so sequences stay short. A degree over 70 takes 10 off.
func testConfig() Config {
	config := DefaultConfig()
	config.StepPercent = 10
	return config
}

func TestGovernorFollowsTemperatureSequences(t *testing.T) {
	cases := map[string][]step{
		"a cool device is left alone": {
			reading(40, 100, false, StageNormal),
			reading(64.9, 100, false, StageNormal),
			reading(70, 100, false, StageNormal),
		},
		"the cap falls a step a second as far as the temperature asks, and no further": {
			reading(70, 100, false, StageNormal),
			reading(71, 90, false, StageDimming),
			reading(73, 80, false, StageDimming),
			reading(73, 70, false, StageDimming),
			reading(73, 70, false, StageDimming),
			reading(73.5, 65, false, StageDimming),
		},
		"the cap comes back as it cools, two degrees behind": {
			reading(72, 90, false, StageDimming),
			reading(72, 80, false, StageDimming),
			reading(70, 80, false, StageDimming),
			reading(69, 90, false, StageDimming),
			reading(69, 90, false, StageDimming),
			reading(68, 100, false, StageNormal),
		},
		"a reading that wavers does not make the picture pump": {
			reading(72.5, 90, false, StageDimming),
			reading(72.5, 80, false, StageDimming),
			reading(72.5, 75, false, StageDimming),
			reading(71.5, 75, false, StageDimming),
			reading(72.5, 75, false, StageDimming),
			reading(70.5, 75, false, StageDimming),
			reading(72.5, 75, false, StageDimming),
		},
		"the panel goes off at the off threshold and returns, dim, only at the recovery temperature": {
			reading(75, 90, false, StageDimming),
			reading(77.9, 80, false, StageDimming),
			reading(78, 20, true, StageOff),
			reading(77, 20, true, StageOff),
			reading(65.1, 20, true, StageOff),
			reading(65, 30, false, StageDimming),
			reading(66, 40, false, StageDimming),
		},
		"a sudden jump past the off threshold switches off, also on the way back": {
			reading(50, 100, false, StageNormal),
			reading(85, 20, true, StageOff),
			reading(60, 30, false, StageDimming),
			reading(78, 20, true, StageOff),
			reading(77.9, 20, true, StageOff),
		},
		"a sensor that fails before any reading leaves the panel on": {
			failure(100, false, StageUnknown),
			failure(100, false, StageUnknown),
			reading(50, 100, false, StageNormal),
		},
		"a sensor that fails while dimming holds the cap, and the governor carries on when it recovers": {
			reading(72, 90, false, StageDimming),
			failure(90, false, StageUnknown),
			failure(90, false, StageUnknown),
			reading(72, 80, false, StageDimming),
			failure(80, false, StageUnknown),
			reading(60, 90, false, StageDimming),
		},
		"a sensor that fails while the panel is off for heat does not switch it back on": {
			reading(79, 20, true, StageOff),
			failure(20, true, StageUnknown),
			failure(20, true, StageUnknown),
			reading(66, 20, true, StageOff),
			reading(65, 30, false, StageDimming),
		},
	}

	for name, steps := range cases {
		t.Run(name, func(t *testing.T) {
			governor, err := New(testConfig())
			if err != nil {
				t.Fatal(err)
			}

			for index, step := range steps {
				var got Output
				if step.failed {
					got = governor.ObserveFailure()
				} else {
					got = governor.Observe(step.celsius)
				}
				if got != step.want {
					t.Fatalf("step %d (%.1f C, failed %v): got %+v, want %+v",
						index, step.celsius, step.failed, got, step.want)
				}
			}
		})
	}
}

func TestDefaultThresholdsAreTheOnesTheInvestigationChose(t *testing.T) {
	config := DefaultConfig()

	if config.DimAtCelsius != 70 || config.RecoverCelsius != 65 || config.OffAtCelsius != 78 {
		t.Fatalf("defaults = %+v, want dimming from 70, recovery below 65, off at 78", config)
	}
	if _, err := New(config); err != nil {
		t.Fatalf("the default configuration is refused: %v", err)
	}
}

func TestDefaultDimmingIsTooSlowToSeeAsAJump(t *testing.T) {
	governor, err := New(DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}

	previous := 100
	for second := 0; second < 200; second++ {
		output := governor.Observe(75)
		if previous-output.BrightnessCapPercent > 1 {
			t.Fatalf("second %d: cap fell from %d to %d in one step",
				second, previous, output.BrightnessCapPercent)
		}
		previous = output.BrightnessCapPercent
	}
	if previous != 50 {
		t.Fatalf("cap settled at %d at 75 C, want 50", previous)
	}
}

// A housing takes hours to warm and to cool, so the chip can spend them a little over the dimming threshold. That
// must cost a little brightness and not nearly all of it.
func TestAHousingThatWarmsAndCoolsSlowlyIsDimmedOnlyAsFarAsItsHeatAsks(t *testing.T) {
	const second, hour = 1.0, 3600.0
	governor, err := New(DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}

	// An afternoon that takes the chip from 60 C to 72 C and back, with a sensor that wavers by half a degree
	lowest, previous, turns, isRising := 100, 100, 0, false
	for at := 0.0; at < 6*hour; at++ {
		celsius := 66 - 6*math.Cos(at/(6*hour)*2*math.Pi) + 0.5*math.Sin(at/(7*second))
		now := governor.Observe(celsius).BrightnessCapPercent
		if now != previous && (now > previous) != isRising {
			turns, isRising = turns+1, !isRising
		}
		lowest, previous = min(lowest, now), now
	}
	if lowest < 74 || lowest > 76 {
		t.Errorf("at its warmest, 72.5 C, the cap was %d, want 75", lowest)
	}
	if turns != 1 {
		t.Errorf("the cap turned round %d times, want down once and up once", turns)
	}
	if previous != 100 {
		t.Errorf("cooled down, the cap is still %d", previous)
	}
}

func TestInconsistentConfigurationsAreRefused(t *testing.T) {
	cases := map[string]func(config *Config){
		"recovery at the dimming threshold":   func(config *Config) { config.RecoverCelsius = 70 },
		"dimming above the off threshold":     func(config *Config) { config.DimAtCelsius = 79 },
		"a slack that is negative":            func(config *Config) { config.SlackCelsius = -1 },
		"a floor of zero":                     func(config *Config) { config.FloorPercent = 0 },
		"a floor above full brightness":       func(config *Config) { config.FloorPercent = 101 },
		"a step of zero, which never dims":    func(config *Config) { config.StepPercent = 0 },
		"a negative step, which would invert": func(config *Config) { config.StepPercent = -1 },
	}

	for name, damage := range cases {
		t.Run(name, func(t *testing.T) {
			config := DefaultConfig()
			damage(&config)

			if _, err := New(config); err == nil {
				t.Fatalf("New accepted %+v", config)
			}
		})
	}
}

func TestEffectiveBrightnessIsTheLowerOfUserAndCapAndNeverBelowOne(t *testing.T) {
	cases := []struct {
		name       string
		capPercent int
		user       int
		want       int
	}{
		{"no cap leaves the user's choice", 100, 60, 60},
		{"a cap below the user's choice wins", 40, 60, 40},
		{"a cap above the user's choice changes nothing", 80, 60, 60},
		{"the lowest user brightness survives any cap", 20, 1, 1},
		{"a brightness of zero is raised to the panel's minimum", 100, 0, 1},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			output := Output{BrightnessCapPercent: test.capPercent}

			if got := output.EffectiveBrightness(test.user); got != test.want {
				t.Fatalf("EffectiveBrightness(%d) with cap %d = %d, want %d",
					test.user, test.capPercent, got, test.want)
			}
		})
	}
}

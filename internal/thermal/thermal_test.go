package thermal

import (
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

// The test thresholds are the defaults with a coarser step and a higher floor, so sequences stay short.
func testConfig() Config {
	config := DefaultConfig()
	config.StepPercent = 10
	config.FloorPercent = 70
	return config
}

func TestGovernorFollowsTemperatureSequences(t *testing.T) {
	cases := map[string][]step{
		"a cool device is left alone": {
			reading(40, 100, false, StageNormal),
			reading(64.9, 100, false, StageNormal),
			reading(69.9, 100, false, StageNormal),
		},
		"the cap falls a step a second from the dimming threshold and stops at the floor": {
			reading(69.9, 100, false, StageNormal),
			reading(70, 90, false, StageDimming),
			reading(72, 80, false, StageDimming),
			reading(74, 70, false, StageDimming),
			reading(74, 70, false, StageDimming),
			reading(77.9, 70, false, StageDimming),
		},
		"the cap holds between the thresholds and rises only below the recovery temperature": {
			reading(71, 90, false, StageDimming),
			reading(71, 80, false, StageDimming),
			reading(69.9, 80, false, StageDimming),
			reading(67, 80, false, StageDimming),
			reading(65, 80, false, StageDimming),
			reading(64.9, 90, false, StageDimming),
			reading(64, 100, false, StageNormal),
			reading(64, 100, false, StageNormal),
		},
		"hovering at the dimming threshold only ever dims, it never pumps": {
			reading(70.1, 90, false, StageDimming),
			reading(69.9, 90, false, StageDimming),
			reading(70.1, 80, false, StageDimming),
			reading(69.9, 80, false, StageDimming),
			reading(70.1, 70, false, StageDimming),
			reading(69.9, 70, false, StageDimming),
		},
		"hovering at the recovery temperature only ever brightens": {
			reading(75, 90, false, StageDimming),
			reading(75, 80, false, StageDimming),
			reading(64.9, 90, false, StageDimming),
			reading(65.1, 90, false, StageDimming),
			reading(64.9, 100, false, StageNormal),
			reading(65.1, 100, false, StageNormal),
		},
		"the panel goes off at the off threshold and returns only at the recovery temperature": {
			reading(75, 90, false, StageDimming),
			reading(77.9, 80, false, StageDimming),
			reading(78, 70, true, StageOff),
			reading(77, 70, true, StageOff),
			reading(70, 70, true, StageOff),
			reading(65.1, 70, true, StageOff),
			reading(65, 70, false, StageDimming),
			reading(64, 80, false, StageDimming),
			reading(64, 90, false, StageDimming),
			reading(64, 100, false, StageNormal),
		},
		"a sudden jump past the off threshold switches off and leaves the cap at the floor": {
			reading(50, 100, false, StageNormal),
			reading(85, 70, true, StageOff),
			reading(60, 80, false, StageDimming),
		},
		"hovering at the off threshold does not switch the panel back on": {
			reading(78.1, 70, true, StageOff),
			reading(77.9, 70, true, StageOff),
			reading(78.1, 70, true, StageOff),
			reading(77.9, 70, true, StageOff),
		},
		"hovering at the recovery temperature after an overheat does not switch the panel off again": {
			reading(80, 70, true, StageOff),
			reading(65.1, 70, true, StageOff),
			reading(64.9, 80, false, StageDimming),
			reading(65.1, 80, false, StageDimming),
			reading(64.9, 90, false, StageDimming),
			reading(69.9, 90, false, StageDimming),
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
			reading(79, 70, true, StageOff),
			failure(70, true, StageUnknown),
			failure(70, true, StageUnknown),
			reading(66, 70, true, StageOff),
			reading(65, 70, false, StageDimming),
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
		if previous-output.BrightnessCapPercent > 2 {
			t.Fatalf("second %d: cap fell from %d to %d in one step",
				second, previous, output.BrightnessCapPercent)
		}
		previous = output.BrightnessCapPercent
	}
	if previous != DefaultConfig().FloorPercent {
		t.Fatalf("cap settled at %d, want the floor %d", previous, DefaultConfig().FloorPercent)
	}
}

func TestInconsistentConfigurationsAreRefused(t *testing.T) {
	cases := map[string]func(config *Config){
		"recovery at the dimming threshold":   func(config *Config) { config.RecoverCelsius = 70 },
		"dimming above the off threshold":     func(config *Config) { config.DimAtCelsius = 79 },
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

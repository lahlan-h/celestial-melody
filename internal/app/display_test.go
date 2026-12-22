package app

import (
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/panelclient"
	"github.com/lahlan-h/celestial-melody/internal/preview"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/thermal"
	"github.com/lahlan-h/celestial-melody/internal/updater"
)

// newTestDisplay returns a render loop connected to a 30 frames a second panel, showing the test pattern at
// the brightness.
func newTestDisplay(t *testing.T, pattern string, brightness int) *display {
	t.Helper()
	store := settings.Load(t.TempDir())
	if err := store.Patch(fmt.Appendf(nil, `{"brightness":%d}`, brightness)); err != nil {
		t.Fatal(err)
	}
	plays, err := director.New(director.Config{
		NewScene:      scene.New,
		LoadPhoto:     func(string) (*frame.Frame, error) { return nil, errors.New("no photos here") },
		StartupLength: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	plays.SetPlan(director.Plan{TestPattern: pattern, Layout: director.Planets, PhotoTransition: "cut"})
	d := newDisplay(store, plays, preview.NewHub(0))
	d.isTrialJudged.Store(true)
	d.panelEvent(panelclient.Event{Kind: panelclient.Connected, Hello: panelHello})
	return d
}

func TestBrightnessIsTheUsersUnlessTheThermalCapIsLower(t *testing.T) {
	for _, test := range []struct {
		name         string
		user, cap    int
		wantSentToIt uint8
	}{
		{"no cap", 60, 100, 60},
		{"a cap above the user's choice", 30, 50, 30},
		{"a cap below the user's choice", 60, 25, 25},
		{"the user's lowest", 1, 100, 1},
		{"full brightness", 100, 100, 100},
	} {
		d := newTestDisplay(t, "white", test.user)
		d.governed.Store(&thermal.Output{BrightnessCapPercent: test.cap, Stage: thermal.StageDimming})

		var picture frame.Frame
		brightness, off := d.render(&picture)
		if off || brightness != test.wantSentToIt {
			t.Errorf("%s: render gave brightness %d, off %t; want %d, on", test.name, brightness, off,
				test.wantSentToIt)
		}
	}
}

func TestThePanelIsSwitchedOffWhileTheGovernorSaysSoAndNoFrameIsDrawn(t *testing.T) {
	d := newTestDisplay(t, "white", 60)
	d.governed.Store(&thermal.Output{BrightnessCapPercent: 20, PanelOff: true, Stage: thermal.StageOff})

	var picture frame.Frame
	if _, off := d.render(&picture); !off {
		t.Fatal("render asked for a frame while the governor wants the panel off")
	}
	if !picture.IsBlack() || d.lit.Load() {
		t.Error("a frame was drawn while the panel is off")
	}

	d.governed.Store(&thermal.Output{BrightnessCapPercent: 20, Stage: thermal.StageDimming})
	if brightness, off := d.render(&picture); off || brightness != 20 {
		t.Errorf("after cooling render gave brightness %d, off %t; want 20, on", brightness, off)
	}
}

func TestThePreviewGoesDarkWithThePanel(t *testing.T) {
	d := newTestDisplay(t, "white", 60)
	watched := d.hub.Subscribe(t.Context())
	var picture frame.Frame
	d.render(&picture)
	if (<-watched).IsBlack() {
		t.Fatal("the preview of a white panel is black")
	}
	d.governed.Store(&thermal.Output{PanelOff: true, Stage: thermal.StageOff})
	d.render(&picture)
	if !(<-watched).IsBlack() {
		t.Error("the preview still shows the picture of a panel that is off")
	}
}

func TestLitTurnsTrueWithTheFirstFrameThatHasLight(t *testing.T) {
	d := newTestDisplay(t, "white", 60)
	if d.lit.Load() {
		t.Fatal("lit before any frame")
	}
	var picture frame.Frame
	d.render(&picture)
	if !d.lit.Load() {
		t.Error("not lit after a white frame")
	}
}

// Garbage collection is a pause the display would show, so a frame must not leave any garbage.
func TestRenderingAFrameAllocatesNothing(t *testing.T) {
	d := newTestDisplay(t, "scroll", 60)
	d.clockSynced.Store(true)

	var picture frame.Frame
	d.render(&picture)
	if allocations := testing.AllocsPerRun(200, func() { d.render(&picture) }); allocations != 0 {
		t.Errorf("render allocates %v times a frame, want 0", allocations)
	}
}

// systemd gives up a panel that is started ten times in two minutes, and only a restart lights one that is off.
func TestNobodyCanWearOutThePanelWithTheSwitch(t *testing.T) {
	const allowedStarts, within = 10, 2 * time.Minute
	for _, every := range []time.Duration{time.Second, 4 * time.Second, 31 * time.Second, 45 * time.Second} {
		t.Run(every.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				d := newTestDisplay(t, "", 60)
				var picture frame.Frame
				var restarts []time.Time
				wasPanelOff, isSwitchedOff := false, false
				start, switched := time.Now(), time.Now()
				for time.Since(start) < 10*time.Minute {
					if time.Since(switched) >= every {
						isSwitchedOff, switched = !isSwitchedOff, time.Now()
						d.director.SetPlan(director.Plan{Layout: director.Planets, SwitchedOff: isSwitchedOff})
					}
					_, off := d.render(&picture)
					if wasPanelOff && !off {
						restarts = append(restarts, time.Now())
					}
					wasPanelOff = off
					time.Sleep(100 * time.Millisecond)
				}
				// Half of what is allowed, because a panel may also restart for a reason of its own
				for index := allowedStarts / 2; index < len(restarts); index++ {
					if restarts[index].Sub(restarts[index-allowedStarts/2]) < within {
						t.Fatalf("the panel is restarted at %v", restarts)
					}
				}
			})
		})
	}
}

func TestThePanelIsGivenBlackFramesUntilItIsSwitchedOffForGood(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newTestDisplay(t, "white", 60)
		var picture frame.Frame
		d.render(&picture)
		d.director.SetPlan(director.Plan{Layout: director.Planets, Schedule: []director.ScheduleEntry{{Show: director.Off}}})
		d.clockSynced.Store(true)

		if brightness, off := d.render(&picture); off || brightness == 0 || !picture.IsBlack() {
			t.Errorf("at first: brightness %d, off %t, black %t; want a black frame", brightness, off, picture.IsBlack())
		}
		time.Sleep(panelOffAfter)
		if _, off := d.render(&picture); !off {
			t.Error("the panel is never switched off")
		}

		// A panel that is off would be started again by a black frame
		d.governed.Store(&thermal.Output{PanelOff: true, Stage: thermal.StageOff})
		d.render(&picture)
		d.governed.Store(&thermal.Output{BrightnessCapPercent: 100, Stage: thermal.StageNormal})
		if _, off := d.render(&picture); !off {
			t.Error("the panel is lit when the heat is over, although the schedule has it off")
		}
	})
}

// The app alone is started again after a crash, while the panel goes on as it was.
func TestAnAppThatRestartsWhileThePanelIsOffDoesNotLightIt(t *testing.T) {
	a := idleApp(t, t.TempDir(), `{"power":"off"}`)
	a.onTrial = true
	a.applySettings()
	a.display.panelEvent(panelclient.Event{Kind: panelclient.Connected, Hello: panelHello})
	a.display.panelEvent(panelclient.Event{Kind: panelclient.StatsReceived,
		Stats: panelclient.Stats{State: panelclient.StateOffByRequest}})
	var picture frame.Frame
	isLit := func() bool {
		_, off := a.display.render(&picture)
		return !off
	}
	if isLit() {
		t.Error("the panel is lit before anybody knows whether the release is on trial")
	}
	a.judgeTrial(&updater.Status{Phase: updater.PhaseIdle})
	if isLit() {
		t.Error("the panel is lit although no release is on trial")
	}
	a.judgeTrial(&updater.Status{Phase: updater.PhaseConfirming})
	if !isLit() {
		t.Error("the panel stays off although the release has to prove itself")
	}
	a.judgeTrial(&updater.Status{Phase: updater.PhaseIdle})
	a.choose(t, `{"power":"on"}`)
	if !isLit() {
		t.Error("the switch does not light the panel")
	}
}

func TestAnAppWhoseUpdaterIsSilentLightsAPanelThatWasOffOnlyAfterItsPatience(t *testing.T) {
	a := idleApp(t, t.TempDir())
	a.display.panelEvent(panelclient.Event{Kind: panelclient.StatsReceived,
		Stats: panelclient.Stats{State: panelclient.StateOffByRequest}})
	var picture frame.Frame
	a.judgeTrial(nil)
	if _, off := a.display.render(&picture); !off {
		t.Error("the panel is lit at once")
	}
	a.started = time.Now().Add(-updaterPatience)
	a.judgeTrial(nil)
	if _, off := a.display.render(&picture); off {
		t.Error("the panel stays off")
	}
}

package app

import (
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/panelclient"
	"github.com/lahlan-h/celestial-melody/internal/preview"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/thermal"
)

// newTestDisplay returns a render loop with its own settings, connected to a 30 frames a second panel.
func newTestDisplay(t *testing.T) (*display, *settings.Store) {
	t.Helper()
	store := settings.Load(t.TempDir())
	d := newDisplay(store, preview.NewHub(0))
	d.panelEvent(panelclient.Event{Kind: panelclient.Connected, Hello: panelHello})
	return d, store
}

func choose(t *testing.T, store *settings.Store, scene string, brightness int) {
	t.Helper()
	err := store.Update(func(chosen *settings.Settings) { chosen.Scene, chosen.Brightness = scene, brightness })
	if err != nil {
		t.Fatal(err)
	}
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
		d, store := newTestDisplay(t)
		choose(t, store, "white", test.user)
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
	d, store := newTestDisplay(t)
	choose(t, store, "white", 60)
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

func TestAChangeOfSceneShowsOnTheVeryNextFrame(t *testing.T) {
	d, store := newTestDisplay(t)
	choose(t, store, "white", 60)

	var picture, white, grey frame.Frame
	white.Fill(frame.Color{R: 255, G: 255, B: 255})
	grey.Fill(frame.Color{R: 96, G: 96, B: 96})

	d.render(&picture)
	if !picture.Equal(&white) {
		t.Fatal("the white scene did not draw white")
	}
	choose(t, store, "grey", 60)
	d.render(&picture)
	if !picture.Equal(&grey) {
		t.Error("the frame after the change still shows the old scene")
	}
}

func TestASceneThisVersionDoesNotHaveIsShownAsTheDefaultScene(t *testing.T) {
	d, store := newTestDisplay(t)
	// Settings do not know the scene list: a newer version may have stored this before a rollback
	choose(t, store, "aurora-from-a-newer-version", 60)

	var picture frame.Frame
	if _, off := d.render(&picture); off {
		t.Fatal("render turned the panel off for an unknown scene")
	}
	if picture.IsBlack() {
		t.Error("an unknown scene left the panel black; want the default scene")
	}
}

func TestEveryRenderAdvancesTheAnimationByExactlyOneTick(t *testing.T) {
	d, store := newTestDisplay(t)
	choose(t, store, "sweep", 60)

	var picture frame.Frame
	for rendered := uint64(1); rendered <= 5; rendered++ {
		d.render(&picture)
		if d.inputs.Tick != rendered {
			t.Fatalf("after %d renders the tick is %d", rendered, d.inputs.Tick)
		}
	}
	if d.inputs.TicksPerSecond != 30 {
		t.Errorf("ticks per second = %d, want the panel's 150 Hz / 5 = 30", d.inputs.TicksPerSecond)
	}
}

func TestLitTurnsTrueWithTheFirstFrameThatHasLight(t *testing.T) {
	d, store := newTestDisplay(t)
	choose(t, store, "white", 60)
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
	d, store := newTestDisplay(t)
	choose(t, store, "scroll", 60)

	var picture frame.Frame
	d.render(&picture)
	if allocations := testing.AllocsPerRun(200, func() { d.render(&picture) }); allocations != 0 {
		t.Errorf("render allocates %v times a frame, want 0", allocations)
	}
}

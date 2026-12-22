package app

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/panelclient"
	"github.com/lahlan-h/celestial-melody/internal/preview"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/thermal"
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
	plays.SetPlan(director.Plan{TestPattern: pattern, Layout: director.ClockWeather, PhotoTransition: "cut"})
	d := newDisplay(store, plays, preview.NewHub(0))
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

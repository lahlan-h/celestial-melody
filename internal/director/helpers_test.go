package director

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

const (
	ticksPerSecond = 30
	startupLength  = 2 * time.Second
	photoInterval  = 30 * time.Second
	// pieceFrames is how many frames the fake piece for a special day takes
	pieceFrames = 45
)

var knownScenes = []string{startupScene, photoScene, planetsScene, earthScene, nowPlayingScene, restScene,
	noticeScene, "grey", "bars", specialScene, forestScene, gardenScene}

// rig is a director with fake scenes and photos, and a clock the test moves. It has to be made inside a
// synctest bubble, where waiting for the loader to have done all it can do is exact.
type rig struct {
	*Director
	t           *testing.T
	now         time.Time
	clockSynced bool
	picture     frame.Frame
	off         bool
	// darkRim is how many LEDs along every edge the scenes leave dark, which is room for the trimmings of a
	// special day.
	darkRim int

	// What the scenes were given
	made  []string
	drawn string
	given scene.Inputs

	// The card, which the loader reads
	card       sync.Mutex
	loads      []string
	unreadable []string
}

// fakeScene fills the frame with a colour of its own, up to the rig's dark rim, and records what it was given.
type fakeScene struct {
	rig   *rig
	name  string
	color frame.Color
	drawn int
}

func (s *fakeScene) Draw(f *frame.Frame, in *scene.Inputs) {
	s.drawn++
	s.rig.drawn, s.rig.given = s.name, *in
	if s.name == photoScene {
		f.CopyFrom(in.Photo)
		return
	}
	rim := s.rig.darkRim
	f.Fill(frame.Color{})
	f.FillRect(rim, rim, frame.Width-2*rim, frame.Height-2*rim, s.color)
}

type fakePiece struct{ fakeScene }

func (s *fakePiece) Done(*scene.Inputs) bool { return s.drawn >= pieceFrames }

// piece is a piece for a special day that may begin from now on, for an hour.
func (r *rig) piece(name string) *SpecialPiece {
	return &SpecialPiece{Name: name, From: r.now, Until: r.now.Add(time.Hour),
		Scene: &fakePiece{fakeScene{rig: r, name: specialScene, color: colorOf(specialScene)}}}
}

func colorOf(name string) frame.Color {
	return frame.Color{R: 200, G: uint8(10 + 10*slices.Index(knownScenes, name)), B: 100}
}

func (r *rig) newScene(name string) (scene.Scene, error) {
	if !slices.Contains(knownScenes, name) {
		return nil, fmt.Errorf("there is no scene named %q", name)
	}
	r.made = append(r.made, name)
	return &fakeScene{rig: r, name: name, color: colorOf(name)}, nil
}

func (r *rig) loadPhoto(id string) (*frame.Frame, error) {
	r.card.Lock()
	defer r.card.Unlock()
	r.loads = append(r.loads, id)
	if slices.Contains(r.unreadable, id) {
		return nil, errors.New("the photo cannot be read")
	}
	return photoOf(id), nil
}

// spoil makes these photos the ones that cannot be read.
func (r *rig) spoil(ids ...string) {
	r.card.Lock()
	defer r.card.Unlock()
	r.unreadable = ids
}

func (r *rig) photosRead() []string {
	r.card.Lock()
	defer r.card.Unlock()
	return slices.Clone(r.loads)
}

// photoOf is a picture nothing else looks like. The factor sets neighbouring letters far enough apart for
// every step between them to show.
func photoOf(id string) *frame.Frame {
	picture := &frame.Frame{}
	picture.Fill(frame.Color{R: id[0] * 77, G: id[len(id)-1] * 77, B: 1})
	return picture
}

func noticeOf(id string) *Notice { return &Notice{Picture: photoOf(id)} }

func basicPlan() Plan {
	return Plan{
		Layout:          Planets,
		PhotoInterval:   photoInterval,
		PhotoTransition: "crossfade",
		MusicTakesOver:  true,
	}
}

// photoPlan is the slideshow without anything else.
func photoPlan() Plan {
	plan := basicPlan()
	plan.Layout = Photos
	return plan
}

// inBubble runs the test with a rig whose start-up is over.
func inBubble(t *testing.T, plan Plan, photos []string, test func(t *testing.T, r *rig)) {
	t.Helper()
	inFreshBubble(t, plan, photos, func(t *testing.T, r *rig) {
		r.frame()
		r.after(startupLength)
		test(t, r)
	})
}

// inFreshBubble runs the test with a rig that has not drawn a frame yet.
func inFreshBubble(t *testing.T, plan Plan, photos []string, test func(t *testing.T, r *rig)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		r := &rig{t: t, clockSynced: true}
		r.now = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
		director, err := New(Config{NewScene: r.newScene, LoadPhoto: r.loadPhoto,
			StartupLength: startupLength, Seed: 1})
		if err != nil {
			t.Fatal(err)
		}
		r.Director = director
		r.SetPlan(plan)
		r.SetPlaylist(photos)

		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		go r.Run(ctx)
		test(t, r)
	})
}

// after lets that much time pass and draws the one frame at its end.
func (r *rig) after(passed time.Duration) {
	synctest.Wait()
	r.now = r.now.Add(passed)
	r.off = r.Render(&r.picture, r.now, r.clockSynced, ticksPerSecond)
	synctest.Wait()
}

// frame draws the next frame. The nanosecond makes thirty of them no less than a second.
func (r *rig) frame() { r.after(time.Second/ticksPerSecond + 1) }

func (r *rig) frames(count int) {
	for range count {
		r.frame()
	}
}

// at sets the time of day and draws a frame.
func (r *rig) at(timeOfDay string) {
	r.t.Helper()
	parsed, err := time.Parse("15:04:05", timeOfDay)
	if err != nil {
		r.t.Fatal(err)
	}
	r.now = time.Date(2026, 12, 22, parsed.Hour(), parsed.Minute(), parsed.Second(), 0, time.UTC)
	r.after(0)
}

func (r *rig) wantDrawn(moment, scene string) {
	r.t.Helper()
	if r.off || r.drawn != scene {
		r.t.Fatalf("%s: drawing %q (off %t), want %q", moment, r.drawn, r.off, scene)
	}
}

func (r *rig) wantView(moment, showing, because string) {
	r.t.Helper()
	if status := r.Status(); status.Showing != showing || status.Because != because {
		r.t.Fatalf("%s: showing %s because %s, want %s because %s", moment, status.Showing, status.Because,
			showing, because)
	}
}

// wantPhoto checks what the photo scene was given as well as what the status says.
func (r *rig) wantBetween(moment, layout string) {
	r.t.Helper()
	if got := r.Status().Between; got != layout {
		r.t.Errorf("%s: %q is said to come between the photos, want %q", moment, got, layout)
	}
}

func (r *rig) wantPhoto(moment, id string) {
	r.t.Helper()
	r.wantDrawn(moment, photoScene)
	if got := r.Status().PhotoID; got != id || !r.given.Photo.Equal(photoOf(id)) {
		r.t.Fatalf("%s: showing photo %q, want %q", moment, got, id)
	}
}

// photosShown collects the next photos, one per interval, starting with the one on display.
func (r *rig) photosShown(count int) []string {
	shown := []string{r.Status().PhotoID}
	for len(shown) < count {
		r.after(photoInterval)
		shown = append(shown, r.Status().PhotoID)
	}
	return shown
}

func track(playing bool) *scene.Track {
	return &scene.Track{Title: "Clair de lune", Playing: playing, Cover: &scene.Cover{}}
}

func minutes(hour, minute int) int { return hour*60 + minute }

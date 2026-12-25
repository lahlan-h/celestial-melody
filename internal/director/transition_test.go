package director

import (
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

func TestTransitionsEndOnTheNewPictureAndPassThroughTheRightOnes(t *testing.T) {
	var from, to, nothing frame.Frame
	from.Fill(frame.Color{R: 200, G: 100})
	to.Fill(frame.Color{G: 100, B: 200})
	between := &frame.Frame{}
	between.Fill(frame.Color{R: 100, G: 100, B: 100})

	for _, test := range []struct {
		name                string
		steps               int
		before, half, after *frame.Frame
	}{
		{"crossfade", 18, &from, between, &to},
		{"fade", 30, &from, &nothing, &to},
		{"cut", 1, nil, nil, &to},
	} {
		transition, steps := transitionNamed(test.name, 30)
		if steps != test.steps {
			t.Errorf("%s takes %d frames, want %d", test.name, steps, test.steps)
		}
		for _, moment := range []struct {
			step int
			want *frame.Frame
		}{{0, test.before}, {steps / 2, test.half}, {steps, test.after}} {
			if moment.want == nil {
				continue
			}
			var got frame.Frame
			transition.Draw(&got, &from, &to, moment.step, steps)
			if difference := int(got.Pix[0]) - int(moment.want.Pix[0]); difference < -1 || difference > 1 ||
				(moment.step != steps/2 && !got.Equal(moment.want)) {
				t.Errorf("%s at %d of %d is %v, want %v", test.name, moment.step, steps, got.At(0, 0),
					moment.want.At(0, 0))
			}
		}
	}
}

func TestAnyLengthOfTransitionEndsExactly(t *testing.T) {
	from, to := photoOf("from"), photoOf("to")
	for _, entry := range transitions {
		for steps := 1; steps <= 90; steps++ {
			var got frame.Frame
			entry.transition.Draw(&got, from, to, steps, steps)
			if !got.Equal(to) {
				t.Errorf("%s of %d frames does not end on the new picture", entry.name, steps)
			}
		}
	}
}

func TestPhotosChangeWithTheChosenTransitionAndScenesWithACrossfade(t *testing.T) {
	first, second := photoOf("a").At(0, 0), photoOf("b").At(0, 0)
	for _, test := range []struct {
		transition string
		// frames is how many frames pass until the second photo stands alone
		frames int
	}{{"crossfade", 18}, {"fade", 30}, {"cut", 1}} {
		plan := photoPlan()
		plan.PhotoTransition = test.transition
		inBubble(t, plan, []string{"a", "b"}, func(t *testing.T, r *rig) {
			r.frames(17)
			if got := r.picture.At(0, 0); got != first {
				t.Fatalf("%s: after the crossfade from startup the picture is %v, want %v", test.transition, got, first)
			}
			r.after(photoInterval)
			for passed := 1; passed < test.frames; passed++ {
				if r.picture.At(0, 0) == second {
					t.Fatalf("%s: over after %d frames, want %d", test.transition, passed, test.frames)
				}
				r.frame()
			}
			if got := r.picture.At(0, 0); got != second {
				t.Errorf("%s: after %d frames the picture is %v, want %v", test.transition, test.frames, got, second)
			}
		})
	}
}

func TestTheRecordFadesToANewCoverButTurnsOnThroughAPause(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		playing := track(true)
		r.SetTrack(playing)
		r.frames(r.steps)
		r.frames(r.steps)

		paused := *playing
		paused.Playing = false
		r.SetTrack(&paused)
		r.frame()
		if r.step != r.steps {
			t.Error("a pause started a transition")
		}
		made := len(r.made)
		r.SetTrack(track(true))
		r.frame()
		if r.step != 1 || len(r.made) != made {
			t.Errorf("a new cover is at step %d with %d new scenes, want a transition within the scene", r.step,
				len(r.made)-made)
		}
	})
}

func TestATransitionThatIsInterruptedSetsOutFromWhatIsOnThePanel(t *testing.T) {
	inBubble(t, photoPlan(), []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.frames(20)
		r.SetTrack(track(true))
		r.frames(9)
		halfway := r.picture.At(0, 0)
		r.SetNotice(noticeOf("qr"))
		r.frame()
		// One frame of eighteen away from where it was, and not back at the photo or on at the record
		if got := r.picture.At(0, 0); int(got.R)-int(halfway.R) > 20 || int(halfway.R)-int(got.R) > 20 {
			t.Errorf("the picture jumped from %v to %v", halfway, got)
		}
	})
}

package director

import (
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// previewLength is how long the app lets a preview stay up.
const previewLength = 20 * time.Second

var (
	liveWeather = &scene.Weather{Condition: sky.Clear, IsDay: true, Temperature: 20}
	stormAhead  = &scene.Weather{Ahead: "+2h", Condition: sky.Thunderstorm, IsDay: true, Temperature: 17}
	nightAhead  = &scene.Weather{Ahead: "+9h", Condition: sky.Thunderstorm, Temperature: 12}
)

// lookAt previews the weather of an entry from now on and draws a frame.
func (r *rig) lookAt(ahead *scene.Weather) {
	r.PreviewForecast(&ForecastPreview{Weather: ahead, Until: r.now.Add(previewLength)})
	r.frame()
}

func (r *rig) wantPreview(moment string, ahead *scene.Weather) {
	r.t.Helper()
	r.wantView(moment, Weather, BecauseForecast)
	r.wantDrawn(moment, earthScene)
	if r.given.Weather != ahead {
		r.t.Fatalf("%s: the scene was given %+v, want %+v", moment, r.given.Weather, ahead)
	}
}

// leaving are the two ways in which a preview ends.
var leaving = map[string]func(r *rig){
	"when somebody stops looking": func(r *rig) {
		r.PreviewForecast(nil)
		r.frame()
	},
	"when nobody asks for it again": func(r *rig) {
		r.after(previewLength - time.Second)
		r.wantPreview("just before its time is up", stormAhead)
		r.after(time.Second)
	},
}

func TestTheForecastTakesThePlaceOfAnyLayoutAndGivesItBack(t *testing.T) {
	for _, test := range []struct {
		name, layout     string
		schedule         []ScheduleEntry
		music            bool
		photos           []string
		showing, because string
		drawn            string
	}{
		{"the planets", Planets, nil, false, nil, Planets, BecauseChosen, planetsScene},
		{"the live weather", Weather, nil, false, nil, Weather, BecauseChosen, earthScene},
		{"the forest", Forest, nil, false, nil, Forest, BecauseChosen, forestScene},
		{"the photos", Photos, nil, false, []string{"a", "b"}, Photos, BecauseChosen, photoScene},
		{"the planets for want of photos", Photos, nil, false, nil, Planets, BecauseNoPhotos, planetsScene},
		{"the record by choice", NowPlaying, nil, true, nil, NowPlaying, BecauseChosen, nowPlayingScene},
		{"no music by choice", NowPlaying, nil, false, nil, NowPlaying, BecauseChosen, restScene},
		{"a scheduled layout", Photos, []ScheduleEntry{{Show: Planets}}, false, []string{"a"}, Planets, BecauseSchedule,
			planetsScene},
		{"music that took over", Photos, nil, true, []string{"a"}, NowPlaying, BecauseMusic, nowPlayingScene},
	} {
		for how, leave := range leaving {
			t.Run(test.name+", "+how, func(t *testing.T) {
				plan := basicPlan()
				plan.Layout, plan.Schedule = test.layout, test.schedule
				inBubble(t, plan, test.photos, func(t *testing.T, r *rig) {
					r.SetWeather(liveWeather)
					if test.music {
						r.SetTrack(track(true))
					}
					r.frames(2 * ticksPerSecond)
					r.wantView("before", test.showing, test.because)

					r.lookAt(stormAhead)
					r.wantPreview("at once", stormAhead)
					if got := r.Status().Layout; got != test.layout {
						t.Errorf("the chosen layout is said to be %s", got)
					}

					leave(r)
					r.wantView("afterwards", test.showing, test.because)
					r.wantDrawn("afterwards", test.drawn)
					if r.given.Weather != liveWeather {
						t.Errorf("afterwards the scene was given %+v, want the live weather", r.given.Weather)
					}
					if !r.isFading() {
						t.Error("the way back is a cut")
					}
				})
			})
		}
	}
}

func TestThePreviewStaysForAsLongAsItIsAskedForAgain(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		for range 20 {
			r.lookAt(stormAhead)
			r.after(8 * time.Second)
			r.wantPreview("while somebody looks", stormAhead)
		}
		r.after(previewLength)
		r.wantView("afterwards", Planets, BecauseChosen)
	})
}

func TestMovingThroughTheForecastFadesOnlyToAnotherPicture(t *testing.T) {
	warmer := *stormAhead
	warmer.Ahead, warmer.Temperature = "+3h", 18
	for _, test := range []struct {
		name  string
		next  *scene.Weather
		fades bool
	}{
		{"to the night", nightAhead, true},
		{"to other weather", &scene.Weather{Ahead: "+1d", Condition: sky.Snow, IsDay: true}, true},
		{"to an hour that looks the same", &warmer, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
				r.lookAt(stormAhead)
				if !r.isFading() {
					t.Error("the preview appears at once instead of fading in")
				}
				r.frames(ticksPerSecond)
				if r.isFading() {
					t.Fatal("the preview is still fading in after a second")
				}
				r.lookAt(test.next)
				r.wantPreview("then", test.next)
				if r.isFading() != test.fades {
					t.Errorf("fades: %t", !test.fades)
				}
			})
		})
	}
}

func TestTheLiveWeatherGivesWayToAForecastThatLooksTheSame(t *testing.T) {
	plan := basicPlan()
	plan.Layout = Weather
	inBubble(t, plan, nil, func(t *testing.T, r *rig) {
		same := *liveWeather
		same.Ahead = "+1h"
		r.SetWeather(liveWeather)
		r.frames(ticksPerSecond)
		r.lookAt(&same)
		r.wantPreview("at once", &same)

		// What comes in meanwhile is not lost, and not shown before its time
		newer := &scene.Weather{Condition: sky.Rain, IsDay: true}
		r.SetWeather(newer)
		r.frame()
		r.wantPreview("with new weather", &same)
		r.PreviewForecast(nil)
		r.frame()
		r.wantView("afterwards", Weather, BecauseChosen)
		if r.given.Weather != newer {
			t.Errorf("afterwards the scene was given %+v", r.given.Weather)
		}
	})
}

func TestTheForecastCanBeLookedThroughWhenThereIsNoLiveWeather(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.lookAt(stormAhead)
		r.wantPreview("then", stormAhead)
		r.PreviewForecast(nil)
		r.frame()
		if r.given.Weather != nil {
			t.Errorf("afterwards the scene was given %+v", r.given.Weather)
		}
	})
}

func TestTheSlideshowGoesOnFromTheSamePhotoAfterAPreview(t *testing.T) {
	for how, leave := range leaving {
		t.Run(how, func(t *testing.T) {
			inBubble(t, photoPlan(), []string{"a", "b", "c"}, func(t *testing.T, r *rig) {
				r.after(photoInterval)
				r.after(photoInterval - time.Second)
				r.wantPhoto("before", "b")
				r.lookAt(stormAhead)
				if status := r.Status(); status.PhotoID != "" {
					t.Errorf("the status names photo %q while the forecast shows", status.PhotoID)
				}
				leave(r)
				r.wantPhoto("afterwards", "b")
				r.after(photoInterval - time.Second)
				r.wantPhoto("for a whole interval", "b")
				r.after(time.Second)
				r.wantPhoto("after that", "c")
			})
		})
	}
}

func TestAScreenBetweenThePhotosComesBackAfterAPreview(t *testing.T) {
	inBubble(t, photosWithOthers(2), []string{"a", "b", "c"}, func(t *testing.T, r *rig) {
		r.SetWeather(liveWeather)
		// Twice as long as the turn of a screen
		lookForAMinute := func(ahead *scene.Weather) {
			for range 6 {
				r.lookAt(ahead)
				r.after(10 * time.Second)
				r.wantPreview("while somebody looks", ahead)
			}
			r.PreviewForecast(nil)
			r.frame()
		}
		lookForAMinute(stormAhead)
		r.wantPhoto("after the first preview", "a")
		r.after(photoInterval)
		r.wantPhoto("then", "b")
		lookForAMinute(stormAhead)
		r.wantPhoto("after the second", "b")
		r.after(photoInterval)
		r.wantBetween("after two photos", Planets)

		lookForAMinute(stormAhead)
		r.wantDrawn("after a preview over the planets", planetsScene)
		r.wantBetween("after a preview over the planets", Planets)
		r.after(photoInterval)
		r.wantBetween("then", Weather)

		// The same scene shows both, and this forecast even looks like the weather now
		same := *liveWeather
		same.Ahead = "+1h"
		for _, ahead := range []*scene.Weather{stormAhead, &same} {
			lookForAMinute(ahead)
			r.wantDrawn("after a preview over the weather", earthScene)
			r.wantBetween("after a preview over the weather", Weather)
			if r.given.Weather != liveWeather {
				t.Errorf("the scene was given %+v", r.given.Weather)
			}
		}
		r.after(photoInterval - time.Second)
		r.wantBetween("for a whole interval", Weather)
		r.after(time.Second)
		r.wantPhoto("after that", "c")
	})
}

func TestTheRecordComesBackWithoutANeedleDrop(t *testing.T) {
	isNeedle := func(r *rig) bool { return r.transition == Transition(r.needleDrop) }
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.SetTrack(track(true))
		r.frame()
		if !isNeedle(r) {
			t.Fatal("the music did not begin with a needle drop")
		}
		r.frames(2 * ticksPerSecond)
		for how, leave := range leaving {
			r.lookAt(stormAhead)
			leave(r)
			r.wantDrawn(how, nowPlayingScene)
			if isNeedle(r) {
				t.Errorf("%s the needle drops again", how)
			}
			r.frames(2 * ticksPerSecond)
		}
	})
}

func TestMusicThatBeginsDuringAPreviewWaitsForItsEnd(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.lookAt(stormAhead)
		r.SetTrack(track(true))
		r.frame()
		r.wantPreview("when the music begins", stormAhead)
		r.PreviewForecast(nil)
		r.frame()
		r.wantView("afterwards", NowPlaying, BecauseMusic)
	})
}

func TestTheForecastLightsNoDisplayThatIsOff(t *testing.T) {
	scheduledOff := basicPlan()
	scheduledOff.Schedule = []ScheduleEntry{{Show: Off}}
	for because, plan := range map[string]Plan{BecausePower: switchedOff(basicPlan()), BecauseSchedule: scheduledOff} {
		t.Run(because, func(t *testing.T) {
			inBubble(t, plan, nil, func(t *testing.T, r *rig) {
				r.lookAt(stormAhead)
				r.wantView("then", Off, because)
				if !r.off {
					t.Error("the panel is lit")
				}
			})
			inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
				r.lookAt(stormAhead)
				r.SetPlan(plan)
				r.frames(tipFrames + 1)
				r.wantView("switched off during a preview", Off, because)
				if !r.off {
					t.Error("the panel stays lit")
				}
			})
		})
	}
}

func TestANoticeAndATestPatternStandBeforeTheForecast(t *testing.T) {
	inBubble(t, photoPlan(), []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.lookAt(stormAhead)
		r.SetNotice(noticeOf("qr"))
		r.frame()
		r.wantView("with a notice", Setup, Setup)
		r.SetNotice(nil)
		r.frame()
		r.wantPreview("after the notice", stormAhead)

		// A preview that ends behind a notice leaves what was there before it
		r.SetNotice(noticeOf("qr"))
		r.frame()
		r.PreviewForecast(nil)
		r.SetNotice(nil)
		r.frame()
		r.wantPhoto("after both", "a")

		pattern := photoPlan()
		pattern.TestPattern = "bars"
		r.lookAt(stormAhead)
		r.SetPlan(pattern)
		r.frame()
		r.wantView("with a test pattern", Test, Test)
		r.wantDrawn("with a test pattern", "bars")
		r.SetPlan(photoPlan())
		r.frame()
		r.wantPreview("after the test pattern", stormAhead)
	})
}

func TestTheForecastWaitsForTheStartUp(t *testing.T) {
	inFreshBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.lookAt(stormAhead)
		r.wantDrawn("the first frame", startupScene)
		r.after(startupLength)
		r.wantPreview("after the start-up", stormAhead)
	})
}

func TestAPieceForASpecialDayPlaysOverTheForecast(t *testing.T) {
	for _, isStillWanted := range []bool{true, false} {
		inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
			r.lookAt(stormAhead)
			r.OfferSpecial(r.piece("birthday"))
			r.frame()
			r.wantView("when its time has come", Special, Special)
			if !isStillWanted {
				r.PreviewForecast(nil)
			}
			r.frames(pieceFrames)
			if isStillWanted {
				r.wantPreview("afterwards", stormAhead)
			} else {
				r.wantView("afterwards", Planets, BecauseChosen)
			}
		})
	}
}

func TestAPictureOfALayoutHasTheLiveWeatherDuringAPreview(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.SetWeather(liveWeather)
		r.lookAt(stormAhead)
		if _, err := r.Picture(Weather, nil, r.now, true); err != nil {
			t.Fatal(err)
		}
		if r.given.Weather != liveWeather {
			t.Errorf("it shows %+v", r.given.Weather)
		}
	})
}

func TestThePreviewDoesNotAllocate(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.lookAt(stormAhead)
		// The first frames counted are those of the transition, the others those after it
		allocations := testing.AllocsPerRun(60, func() {
			r.now = r.now.Add(time.Second / ticksPerSecond)
			r.Render(&r.picture, r.now, true, ticksPerSecond)
		})
		r.wantPreview("all the while", stormAhead)
		if allocations != 0 {
			t.Errorf("Render allocates %v times a frame", allocations)
		}
	})
}

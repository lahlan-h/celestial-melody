package director

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

func TestWhatIsShowingFollowsTheOrderOfPrecedence(t *testing.T) {
	always := func(show string) []ScheduleEntry { return []ScheduleEntry{{Show: show}} }

	for _, test := range []struct {
		name             string
		pattern          string
		notice           bool
		switchedOff      bool
		schedule         []ScheduleEntry
		special, music   bool
		layout           string
		showing, because string
		drawn            string
	}{
		{"a test pattern over everything", "bars", true, true, always(Off), true, true, Photos, Test, Test, "bars"},
		{"a notice over the rest", "", true, true, always(Off), true, true, Photos, Setup, Setup, noticeScene},
		{"switched off over a scheduled off", "", false, true, always(Off), true, true, Photos, Off, BecausePower, ""},
		{"scheduled off over a special day", "", false, false, always(Off), true, true, Photos, Off,
			BecauseSchedule, ""},
		{"a special day over music", "", false, false, always(Planets), true, true, Photos, Special, Special,
			specialScene},
		{"music over a scheduled layout", "", false, false, always(Planets), false, true, Photos, NowPlaying,
			BecauseMusic, nowPlayingScene},
		{"music over the chosen layout", "", false, false, nil, false, true, Photos, NowPlaying, BecauseMusic,
			nowPlayingScene},
		{"a scheduled layout over the chosen", "", false, false, always(Planets), false, false, Photos,
			Planets, BecauseSchedule, planetsScene},
		{"music over the forest", "", false, false, nil, false, true, Forest, NowPlaying, BecauseMusic,
			nowPlayingScene},
		{"a special day over the forest", "", false, false, nil, true, false, Forest, Special, Special, specialScene},
		{"a scheduled forest over the chosen", "", false, false, always(Forest), false, false, Photos, Forest,
			BecauseSchedule, forestScene},
		{"the forest switched off", "", false, true, nil, false, false, Forest, Off, BecausePower, ""},
		{"the chosen layout", "", false, false, nil, false, false, Photos, Photos, BecauseChosen, photoScene},
		{"now-playing by choice, with music", "", false, false, nil, false, true, NowPlaying, NowPlaying,
			BecauseChosen, nowPlayingScene},
		{"now-playing by choice, without music", "", false, false, nil, false, false, NowPlaying, NowPlaying,
			BecauseChosen, restScene},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan := basicPlan()
			plan.TestPattern, plan.Schedule, plan.Layout = test.pattern, test.schedule, test.layout
			inBubble(t, plan, []string{"a", "b"}, func(t *testing.T, r *rig) {
				if test.switchedOff {
					plan.SwitchedOff = true
					r.SetPlan(plan)
				}
				if test.special {
					r.OfferSpecial(r.piece("birthday"))
				}
				if test.notice {
					r.SetNotice(&Notice{Picture: &frame.Frame{}, LightsOffDisplay: true})
				}
				if test.music {
					r.SetTrack(track(true))
				}
				r.frame()
				if test.because == BecausePower {
					r.frames(int(tipSeconds * ticksPerSecond))
				}

				r.wantView("then", test.showing, test.because)
				if r.off != (test.showing == Off) {
					t.Errorf("Render returned off %t", r.off)
				}
				if !r.off {
					r.wantDrawn("then", test.drawn)
				}
				if got := r.Status().Layout; got != test.layout {
					t.Errorf("the status names %q as the chosen layout, want %q", got, test.layout)
				}
			})
		})
	}
}

func TestTheScheduleAppliesFromItsStartUntilJustBeforeItsEnd(t *testing.T) {
	night := ScheduleEntry{minutes(22, 30), minutes(7, 0), Off, 0}
	morning := ScheduleEntry{minutes(6, 0), minutes(9, 0), NowPlaying, 0}

	for _, test := range []struct {
		name     string
		schedule []ScheduleEntry
		at       string
		showing  string
	}{
		{"just before an entry", []ScheduleEntry{morning}, "05:59:59", Planets},
		{"at its first second", []ScheduleEntry{morning}, "06:00:00", NowPlaying},
		{"at its last second", []ScheduleEntry{morning}, "08:59:59", NowPlaying},
		{"at its end", []ScheduleEntry{morning}, "09:00:00", Planets},
		{"before an entry across midnight", []ScheduleEntry{night}, "22:29:59", Planets},
		{"at its start", []ScheduleEntry{night}, "22:30:00", Off},
		{"just before midnight", []ScheduleEntry{night}, "23:59:59", Off},
		{"at midnight", []ScheduleEntry{night}, "00:00:00", Off},
		{"at its last second the next day", []ScheduleEntry{night}, "06:59:59", Off},
		{"at its end the next day", []ScheduleEntry{night}, "07:00:00", Planets},
		{"where two overlap, the first listed", []ScheduleEntry{night, morning}, "06:30:00", Off},
		{"where two overlap, listed the other way", []ScheduleEntry{morning, night}, "06:30:00", NowPlaying},
		{"after the first of two has ended", []ScheduleEntry{night, morning}, "07:00:00", NowPlaying},
		{"an entry that ends at midnight", []ScheduleEntry{{minutes(20, 0), 0, Off, 0}}, "23:59:59", Off},
		{"and after it", []ScheduleEntry{{minutes(20, 0), 0, Off, 0}}, "00:00:00", Planets},
		{"an entry that ends when it starts lasts all day", []ScheduleEntry{{600, 600, Off, 0}}, "09:59:59", Off},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan := basicPlan()
			plan.Schedule = test.schedule
			inBubble(t, plan, nil, func(t *testing.T, r *rig) {
				r.at(test.at)
				because := BecauseSchedule
				if test.showing == Planets {
					because = BecauseChosen
				}
				r.wantView("at "+test.at, test.showing, because)
			})
		})
	}
}

func TestTheScheduleIsNotJudgedUntilTheClockIsSet(t *testing.T) {
	plan := basicPlan()
	plan.Schedule = []ScheduleEntry{{Show: Off}}
	inFreshBubble(t, plan, nil, func(t *testing.T, r *rig) {
		r.clockSynced = false
		r.frame()
		r.after(startupLength)
		r.wantView("before the clock is set", Planets, BecauseChosen)

		r.clockSynced = true
		r.frame()
		r.wantView("once it is", Off, BecauseSchedule)
	})
}

func TestComingBackFromOffFadesInFromBlack(t *testing.T) {
	plan := basicPlan()
	plan.Schedule = []ScheduleEntry{{minutes(22, 0), minutes(7, 0), Off, 0}}
	inBubble(t, plan, nil, func(t *testing.T, r *rig) {
		r.at("23:00:00")
		if !r.off {
			t.Fatal("the display is not off")
		}
		r.at("07:00:00")
		full := colorOf(planetsScene)
		if got := r.picture.At(0, 0); r.off || got.R >= full.R/4 {
			t.Errorf("the first frame is %v (off %t), want nearly black", got, r.off)
		}
		r.frames(20)
		if got := r.picture.At(0, 0); got != full {
			t.Errorf("after the fade the frame is %v, want %v", got, full)
		}
	})
}

func TestStartupPlaysOnceAndThenThePlanTakesOver(t *testing.T) {
	inFreshBubble(t, photoPlan(), []string{"a"}, func(t *testing.T, r *rig) {
		r.frame()
		r.wantDrawn("the first frame", startupScene)
		if got := r.picture.At(0, 0); got != colorOf(startupScene) {
			t.Errorf("the first frame is %v: startup must not be faded in", got)
		}
		r.frames(59)
		r.wantDrawn("just before two seconds", startupScene)
		r.wantView("what the status says meanwhile", Photos, BecauseChosen)
		r.frame()
		r.wantPhoto("after two seconds", "a")
		if slices.Contains(r.made[len(r.made)-1:], startupScene) {
			t.Error("startup was started again")
		}
	})
}

func TestStartupStaysUpWhileItIsHeldAndNeverComesBack(t *testing.T) {
	inFreshBubble(t, photoPlan(), []string{"a"}, func(t *testing.T, r *rig) {
		r.HoldStartup(true)
		r.frame()
		r.after(time.Minute)
		r.wantDrawn("held for a minute", startupScene)
		r.HoldStartup(false)
		r.frame()
		r.wantPhoto("let go", "a")
		r.HoldStartup(true)
		r.frame()
		r.wantPhoto("held too late", "a")
	})
}

func TestStartupIsSkippedForGoodWhereItWouldBeInTheWay(t *testing.T) {
	for _, test := range []struct {
		name    string
		prepare func(plan *Plan)
	}{
		{"a test pattern", func(plan *Plan) { plan.TestPattern = "grey" }},
		{"scheduled off", func(plan *Plan) { plan.Schedule = []ScheduleEntry{{Show: Off}} }},
		{"switched off", func(plan *Plan) { plan.SwitchedOff = true }},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan := basicPlan()
			test.prepare(&plan)
			inFreshBubble(t, plan, nil, func(t *testing.T, r *rig) {
				r.frame()
				if r.drawn == startupScene {
					t.Fatal("startup was drawn")
				}
				r.SetPlan(basicPlan())
				r.frame()
				r.wantDrawn("afterwards", planetsScene)
			})
		})
	}
}

func TestMusicGivesTheDisplayBack(t *testing.T) {
	inBubble(t, photoPlan(), []string{"a", "b"}, func(t *testing.T, r *rig) {
		playing := track(true)
		paused := *playing
		paused.Playing = false

		r.SetTrack(playing)
		r.frame()
		r.wantView("playing", NowPlaying, BecauseMusic)

		r.SetTrack(&paused)
		r.frame()
		r.after(29 * time.Second)
		r.wantView("paused for 29 s", NowPlaying, BecauseMusic)
		r.SetTrack(playing)
		r.frame()
		r.SetTrack(&paused)
		r.frame()
		r.after(29 * time.Second)
		r.wantView("paused for 29 s once more", NowPlaying, BecauseMusic)
		r.after(time.Second)
		r.wantView("paused for 30 s", Photos, BecauseChosen)

		r.SetTrack(playing)
		r.frame()
		r.wantView("playing again", NowPlaying, BecauseMusic)
		r.SetTrack(nil)
		r.frame()
		r.after(4 * time.Second)
		r.wantView("stopped for 4 s", NowPlaying, BecauseMusic)
		r.wantDrawn("stopped for 4 s", nowPlayingScene)
		if r.given.Track == nil || r.given.Track.Playing || r.given.Track.Cover != playing.Cover {
			t.Errorf("the scene was given %+v; want the last track, holding still", r.given.Track)
		}
		r.after(time.Second)
		r.wantView("stopped for 5 s", Photos, BecauseChosen)
		r.wantPhoto("and the slideshow is where it was", "a")
		r.after(photoInterval - time.Second)
		r.wantPhoto("and gets its whole interval", "a")
	})
}

func TestMusicDoesNotTakeOver(t *testing.T) {
	t.Run("when it is found paused", func(t *testing.T) {
		inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
			r.SetTrack(track(false))
			r.frame()
			r.wantView("then", Planets, BecauseChosen)
		})
	})
	t.Run("when the owner does not want it to", func(t *testing.T) {
		plan := basicPlan()
		plan.MusicTakesOver = false
		inBubble(t, plan, nil, func(t *testing.T, r *rig) {
			r.SetTrack(track(true))
			r.frame()
			r.wantView("then", Planets, BecauseChosen)
		})
	})
	t.Run("until the scheduled off has ended", func(t *testing.T) {
		plan := basicPlan()
		plan.Schedule = []ScheduleEntry{{minutes(22, 0), minutes(7, 0), Off, 0}}
		inBubble(t, plan, nil, func(t *testing.T, r *rig) {
			r.SetTrack(track(true))
			r.at("23:00:00")
			r.wantView("at night", Off, BecauseSchedule)
			r.at("07:00:00")
			r.wantView("in the morning", NowPlaying, BecauseMusic)
		})
	})
}

func TestThePausedMusicRunsOutWhileTheDisplayIsOff(t *testing.T) {
	plan := basicPlan()
	plan.Schedule = []ScheduleEntry{{minutes(22, 0), minutes(23, 0), Off, 0}}
	inBubble(t, plan, nil, func(t *testing.T, r *rig) {
		r.SetTrack(track(true))
		r.at("22:00:00")
		r.SetTrack(track(false))
		r.after(time.Second)
		r.at("23:00:00")
		r.wantView("afterwards", Planets, BecauseChosen)
	})
}

func TestTheLogoRestsUntilTheCoverHasArrivedAndGivesWayInACrossfade(t *testing.T) {
	plan := basicPlan()
	plan.Layout = NowPlaying
	inBubble(t, plan, nil, func(t *testing.T, r *rig) {
		withoutCover := *track(true)
		withoutCover.Cover = nil
		r.SetTrack(&withoutCover)
		r.frames(20)
		r.wantDrawn("without a cover", restScene)

		r.SetTrack(track(true))
		r.frame()
		r.wantDrawn("with one", nowPlayingScene)
		if r.picture.At(0, 0) == colorOf(nowPlayingScene) {
			t.Error("the record appeared at once instead of fading in")
		}
	})
}

func TestTheSceneIsGivenTheForestLook(t *testing.T) {
	plan := basicPlan()
	plan.Layout = Forest
	plan.Forest = scene.ForestLook{Background: "glade", Clock: scene.ForestClock{Shown: true, Date: true}}
	inBubble(t, plan, nil, func(t *testing.T, r *rig) {
		if r.given.Forest != plan.Forest {
			t.Errorf("given %+v, want %+v", r.given.Forest, plan.Forest)
		}
	})
}

func TestEachLayoutHasItsScene(t *testing.T) {
	for layout, want := range map[string]string{
		Planets: planetsScene, Weather: earthScene, Forest: forestScene, Garden: gardenScene, Photos: photoScene,
		NowPlaying: restScene,
	} {
		plan := basicPlan()
		plan.Layout = layout
		inBubble(t, plan, []string{"a"}, func(t *testing.T, r *rig) {
			r.wantView("then", layout, BecauseChosen)
			r.wantDrawn("then", want)
		})
	}
}

// photosWithOthers is the slideshow with the other screens after that many photos.
func photosWithOthers(infoEvery int) Plan {
	plan := photoPlan()
	plan.InfoEvery = infoEvery
	return plan
}

func TestThePlanetsAndTheWeatherComeBetweenThePhotos(t *testing.T) {
	inBubble(t, photosWithOthers(3), []string{"a", "b", "c", "d", "e", "f", "g"}, func(t *testing.T, r *rig) {
		r.SetWeather(&scene.Weather{})

		photo := 0
		for range 2 {
			for range 3 {
				r.wantPhoto("a photo", string(rune('a'+photo)))
				r.wantBetween("a photo", "")
				photo++
				r.after(photoInterval)
			}
			r.wantDrawn("after three photos", planetsScene)
			r.wantView("between the photos", Photos, BecauseChosen)
			r.wantBetween("after three photos", Planets)
			r.after(photoInterval - time.Second)
			r.wantDrawn("just before its time is up", planetsScene)
			r.after(time.Second)
			r.wantDrawn("second", earthScene)
			r.wantBetween("second", Weather)
			r.after(photoInterval - time.Second)
			r.wantDrawn("just before its time is up", earthScene)
			r.after(time.Second)
		}
		r.wantPhoto("after two rounds", "g")
	})
}

func TestNothingComesBetweenThePhotosUnlessItIsWanted(t *testing.T) {
	inBubble(t, photosWithOthers(0), []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.SetWeather(&scene.Weather{})
		for range 200 {
			r.after(photoInterval)
			r.wantDrawn("then", photoScene)
		}
	})
}

func TestNoLongerWantingTheOtherScreensEndsThemAtOnce(t *testing.T) {
	inBubble(t, photosWithOthers(1), []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.after(photoInterval)
		r.wantDrawn("after a photo", planetsScene)
		r.SetPlan(photosWithOthers(0))
		r.frame()
		r.wantPhoto("then", "b")
	})
}

func TestTheWeatherIsLeftOutBetweenThePhotosWhenThereIsNone(t *testing.T) {
	inBubble(t, photosWithOthers(1), []string{"a", "b", "c"}, func(t *testing.T, r *rig) {
		// The planets show also that the clock is not set
		r.clockSynced = false
		r.after(photoInterval)
		r.wantDrawn("after a photo", planetsScene)
		r.after(photoInterval)
		r.wantPhoto("after the planets", "b")

		r.SetWeather(&scene.Weather{})
		r.after(photoInterval)
		r.after(photoInterval)
		r.wantDrawn("with weather", earthScene)
		r.SetWeather(nil)
		r.frame()
		r.wantPhoto("once it is too old", "c")
	})
}

func TestASinglePhotoStillHasTheOtherScreensBetween(t *testing.T) {
	inBubble(t, photosWithOthers(3), []string{"a"}, func(t *testing.T, r *rig) {
		for range 2 {
			r.after(photoInterval)
			r.wantPhoto("again", "a")
		}
		r.after(photoInterval)
		r.wantDrawn("after three intervals", planetsScene)
	})
}

func TestScenesAreGivenWhatWasHandedIn(t *testing.T) {
	plan := photoPlan()
	plan.PhotoOverlay, plan.TwentyFourHour, plan.Fahrenheit = scene.OverlayClockWeather, true, true
	plan.Planets, plan.Southern = scene.PlanetsLook{Trails: true, Corners: [4]scene.Widget{3: scene.WidgetMoon}}, true
	inBubble(t, plan, []string{"a"}, func(t *testing.T, r *rig) {
		weather, notice := &scene.Weather{}, noticeOf("qr")
		r.SetWeather(weather)
		r.frame()
		if in := r.given; in.Weather != weather || !in.TwentyFourHour || !in.Fahrenheit || !in.ClockSynced ||
			in.PhotoOverlay != scene.OverlayClockWeather || !in.Now.Equal(r.now) ||
			in.TicksPerSecond != ticksPerSecond || in.Planets != plan.Planets || !in.Southern {
			t.Errorf("the photo scene was given %+v", in)
		}
		r.SetNotice(notice)
		r.frame()
		if r.given.Notice != notice.Picture {
			t.Error("the notice scene was not given the notice")
		}
	})
}

func TestOtherWeatherFadesInAndAnotherTemperatureDoesNot(t *testing.T) {
	clear := scene.Weather{Condition: sky.Clear, IsDay: true, Temperature: 20}
	night, storm, warmer := clear, clear, clear
	night.IsDay = false
	storm.Condition = sky.Thunderstorm
	warmer.Temperature = 21
	for _, test := range []struct {
		name          string
		before, after *scene.Weather
		fades         bool
	}{
		{"the sun sets", &clear, &night, true},
		{"the sun rises", &night, &clear, true},
		{"a storm passes", &storm, &clear, true},
		{"the forecast is lost", &clear, nil, true},
		{"the forecast is back", nil, &clear, true},
		{"it gets warmer", &clear, &warmer, false},
		{"it stays the same", &clear, &scene.Weather{Condition: sky.Clear, IsDay: true, Temperature: 20}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan := basicPlan()
			plan.Layout = Weather
			inBubble(t, plan, nil, func(t *testing.T, r *rig) {
				r.SetWeather(test.before)
				r.frames(2 * ticksPerSecond)
				if r.isFading() {
					t.Fatal("still fading before the weather changes")
				}
				r.SetWeather(test.after)
				r.frame()
				r.wantDrawn("afterwards", earthScene)
				if r.isFading() != test.fades {
					t.Errorf("fades: %t", !test.fades)
				}
				r.frames(2 * ticksPerSecond)
				if r.isFading() {
					t.Error("the transition does not end")
				}
			})
		})
	}
}

// isFading reports whether the last frame was one of a transition.
func (r *rig) isFading() bool { return r.step < r.steps }

func TestOtherWeatherDoesNotKeepTheNextPhotoWaiting(t *testing.T) {
	inBubble(t, photosWithOthers(1), []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.SetWeather(&scene.Weather{IsDay: true})
		r.after(photoInterval)
		r.after(photoInterval)
		r.wantDrawn("after the planets", earthScene)
		r.after(photoInterval - time.Second)
		r.SetWeather(&scene.Weather{IsDay: false})
		r.frame()
		r.wantDrawn("at night", earthScene)
		r.after(time.Second)
		r.wantDrawn("after a whole interval", photoScene)
	})
}

func TestPauseHoldsAPhotoAlsoFromBetweenTwoOfThem(t *testing.T) {
	for _, between := range []string{planetsScene, earthScene} {
		inBubble(t, photosWithOthers(1), []string{"a", "b"}, func(t *testing.T, r *rig) {
			r.SetWeather(&scene.Weather{})
			for r.drawn != between {
				r.after(photoInterval)
			}
			r.Pause()
			held := r.Status().PhotoID
			for range 10 {
				r.frame()
				r.wantPhoto("paused", held)
				r.after(photoInterval)
			}
			r.Resume()
			r.after(photoInterval)
			r.after(photoInterval)
			if r.Status().PhotoID == held {
				t.Error("the slideshow does not go on")
			}
		})
	}
}

func TestTheScenesAreToldOfAMarkWhileItShows(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		for _, want := range []bool{false, true, false} {
			if want {
				r.ShowMark(scene.MarkUpdated, 5*time.Second)
			}
			r.frame()
			if r.given.HasMark != want {
				t.Errorf("told of a mark: %t, want %t", r.given.HasMark, want)
			}
			r.after(5 * time.Second)
		}
	})
}

func TestTheTickMovesByOneAFrameHoweverMuchTimeHasPassed(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		before := r.given.Tick
		r.after(time.Hour)
		r.frame()
		if got := r.given.Tick - before; got != 2 {
			t.Errorf("two frames moved the tick by %d", got)
		}
	})
}

func TestASettingThisVersionDoesNotKnowIsPassedOver(t *testing.T) {
	plan := photoPlan()
	plan.TestPattern = "plasma"
	plan.Schedule = []ScheduleEntry{{Show: "aquarium"}}
	plan.PhotoTransition = "origami"
	inBubble(t, plan, []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.wantView("then", Photos, BecauseChosen)
		r.after(photoInterval)
		r.wantPhoto("after an interval", "b")

		plan.Layout = "aquarium"
		r.SetPlan(plan)
		r.frame()
		r.wantView("with an unknown layout", Planets, BecauseChosen)
	})
}

func TestAPlanInUseDoesNotChangeWithTheCallersSlices(t *testing.T) {
	plan := photoPlan()
	plan.Schedule = []ScheduleEntry{{Show: Planets}}
	photos := []string{"a", "b"}
	inBubble(t, plan, photos, func(t *testing.T, r *rig) {
		plan.Schedule[0].Show = Off
		photos[1] = "x"
		r.frame()
		r.wantView("then", Planets, BecauseSchedule)
		r.SetPlan(photoPlan())
		r.frame()
		r.after(photoInterval)
		r.wantPhoto("then", "b")
	})
}

func TestADirectorIsRefusedWhenASceneItNeedsIsMissing(t *testing.T) {
	missing := errors.New("no such scene")
	_, err := New(Config{NewScene: func(name string) (scene.Scene, error) {
		if name == earthScene {
			return nil, missing
		}
		return &fakeScene{}, nil
	}})
	if !errors.Is(err, missing) {
		t.Errorf("New returned %v, want the reason", err)
	}
}

func TestTheMarkGoesWhenItsTimeIsUp(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.frames(20)
		r.ShowMark(scene.MarkUpdated, 5*time.Second)
		// Its time starts with the first frame that carries it, however long that takes to come
		r.after(time.Minute)
		r.after(5*time.Second - time.Millisecond)
		if r.picture.At(63, 0) != (frame.Color{G: 0xdc, B: 0x5a}) {
			t.Error("the mark left early")
		}
		r.after(time.Millisecond)
		if r.picture.At(63, 0) != colorOf(planetsScene) {
			t.Error("the mark stayed")
		}
	})
}

func TestAMarkBeginsFromItsStartAndIsNotFadedByATransition(t *testing.T) {
	inBubble(t, photoPlan(), []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.frames(7)
		r.ShowMark(scene.MarkWifiDetailsWrong, 0)
		r.SetTrack(track(true))
		red := frame.Color{R: 0xff}
		for passed := range ticksPerSecond {
			r.frame()
			want := frame.Color{}
			if passed < ticksPerSecond/2 {
				want = red
			}
			if got := r.picture.At(63, 0); got != want {
				t.Fatalf("frame %d of the mark is %v, want %v", passed, got, want)
			}
		}
	})
}

func TestRenderDoesNotAllocateInAnySteadyState(t *testing.T) {
	quiet := func(*rig) {}
	for _, test := range []struct {
		name    string
		layout  string
		prepare func(r *rig)
		drawn   string
	}{
		{"photos", Photos, quiet, photoScene},
		{"photos, paused", Photos, func(r *rig) { r.Pause() }, photoScene},
		{"the planets between the photos", Photos, func(r *rig) {
			r.SetPlan(photosWithOthers(1))
			r.after(photoInterval)
		}, planetsScene},
		{"the planets", Planets, quiet, planetsScene},
		{"the weather", Weather, quiet, earthScene},
		{"the forest", Forest, quiet, forestScene},
		{"the garden", Garden, quiet, gardenScene},
		{"the planets for want of photos", Photos, func(r *rig) { r.SetPlaylist(nil) }, planetsScene},
		{"music", Photos, func(r *rig) { r.SetTrack(track(true)) }, nowPlayingScene},
		{"music that has stopped", Photos, func(r *rig) {
			r.SetTrack(track(true))
			r.frame()
			r.SetTrack(nil)
		}, nowPlayingScene},
		{"nothing playing", NowPlaying, quiet, restScene},
		{"a notice", Photos, func(r *rig) { r.SetNotice(&Notice{Picture: &frame.Frame{}, LightsOffDisplay: true}) }, noticeScene},
		{"a mark", Planets, func(r *rig) { r.ShowMark(scene.MarkUpdating, 0) }, planetsScene},
		{"a test pattern", Planets, func(r *rig) {
			plan := basicPlan()
			plan.TestPattern = "bars"
			r.SetPlan(plan)
		}, "bars"},
		{"off", Planets, func(r *rig) {
			plan := basicPlan()
			plan.Schedule = []ScheduleEntry{{Show: Off}}
			r.SetPlan(plan)
		}, ""},
		{"switching off", Planets, func(r *rig) {
			plan := basicPlan()
			plan.SwitchedOff = true
			r.SetPlan(plan)
		}, ""},
		{"a piece for a special day, and the way back", Planets, func(r *rig) {
			r.OfferSpecial(r.piece("birthday"))
		}, specialScene},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan := basicPlan()
			plan.Layout = test.layout
			inBubble(t, plan, []string{"a", "b"}, func(t *testing.T, r *rig) {
				test.prepare(r)
				r.frame()
				if test.drawn != "" {
					r.wantDrawn("to begin with", test.drawn)
				}
				// The first frames counted are those of the transition, the others those after it
				allocations := testing.AllocsPerRun(60, func() {
					r.now = r.now.Add(time.Second / ticksPerSecond)
					r.Render(&r.picture, r.now, true, ticksPerSecond)
				})
				if allocations != 0 {
					t.Errorf("Render allocates %v times a frame", allocations)
				}
			})
		})
	}
}

func TestAPictureOfAnyLayoutIsDrawnApartFromTheDisplay(t *testing.T) {
	plan := basicPlan()
	plan.Fahrenheit = true
	inBubble(t, plan, []string{"a"}, func(t *testing.T, r *rig) {
		books := scene.NewBooks(3, 1, 24)
		r.SetWeather(&scene.Weather{Temperature: 21})
		r.SetBooks(books)
		r.frames(20)
		if r.given.Books != books {
			t.Error("the display does not draw from the books it was handed")
		}
		shown := r.picture
		for _, test := range []struct {
			layout, drawn string
			track         *scene.Track
		}{
			{Planets, planetsScene, nil}, {Weather, earthScene, nil}, {Forest, forestScene, nil},
			{Garden, gardenScene, nil},
			{Photos, photoScene, nil}, {NowPlaying, restScene, nil}, {NowPlaying, nowPlayingScene, track(false)},
		} {
			r.SetTrack(test.track)
			picture, err := r.Picture(test.layout, photoOf("b"), r.now, false)
			if err != nil {
				t.Fatal(err)
			}
			want := colorOf(test.drawn)
			if test.layout == Photos {
				want = photoOf("b").At(0, 0)
			}
			if r.drawn != test.drawn || picture.At(0, 0) != want {
				t.Errorf("%s is drawn by %q", test.layout, r.drawn)
			}
			if in := r.given; in.Weather == nil || in.Books != books || in.Weather.Temperature != 21 || !in.Fahrenheit || in.ClockSynced {
				t.Errorf("%s was given %+v", test.layout, in)
			}
		}
		if _, err := r.Picture("aquarium", nil, r.now, true); err == nil {
			t.Error("a layout that does not exist was drawn")
		}
		r.SetTrack(nil)
		r.frame()
		if r.picture != shown {
			t.Error("the pictures changed what the display shows")
		}
	})
}

func TestANoticeThatComesNowAndThenDoesNotHoldASlowSlideshowUp(t *testing.T) {
	plan := photoPlan()
	plan.PhotoInterval, plan.InfoEvery = 10*time.Minute, 2
	inBubble(t, plan, []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.SetWeather(&scene.Weather{})
		var shown []string
		// An hour and a half in which a notice comes for 20 seconds every three minutes
		for range 30 {
			for range 16 {
				r.after(10 * time.Second)
				if name := r.drawn + r.Status().PhotoID; len(shown) == 0 || shown[len(shown)-1] != name {
					shown = append(shown, name)
				}
			}
			r.SetNotice(noticeOf("qr"))
			r.frame()
			r.wantDrawn("while there is a notice", noticeScene)
			r.after(20 * time.Second)
			r.SetNotice(nil)
			r.frame()
		}
		// The status names the photo that is still to come back while another scene is between two
		want := []string{"photoa", "photob", "planetsb", "earthb", "photoa", "photob", "planetsb", "earthb",
			"photoa"}
		if !slices.Equal(shown, want) {
			t.Errorf("shown %v, want %v", shown, want)
		}
	})
}

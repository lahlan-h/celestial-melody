package director

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

func TestWhatIsShowingFollowsTheOrderOfPrecedence(t *testing.T) {
	always := func(show string) []ScheduleEntry { return []ScheduleEntry{{Show: show}} }

	for _, test := range []struct {
		name             string
		pattern          string
		notice           bool
		schedule         []ScheduleEntry
		music            bool
		layout           string
		showing, because string
		drawn            string
	}{
		{"a test pattern over everything", "bars", true, always(Off), true, Photos, Test, Test, "bars"},
		{"a notice over the rest", "", true, always(Off), true, Photos, Setup, Setup, noticeScene},
		{"scheduled off over music", "", false, always(Off), true, Photos, Off, BecauseSchedule, ""},
		{"music over a scheduled layout", "", false, always(ClockWeather), true, Photos, NowPlaying, BecauseMusic,
			nowPlayingScene},
		{"music over the chosen layout", "", false, nil, true, Photos, NowPlaying, BecauseMusic, nowPlayingScene},
		{"a scheduled layout over the chosen", "", false, always(ClockWeather), false, Photos, ClockWeather,
			BecauseSchedule, clockWeatherScene},
		{"the chosen layout", "", false, nil, false, Photos, Photos, BecauseChosen, photoScene},
		{"now-playing by choice, with music", "", false, nil, true, NowPlaying, NowPlaying, BecauseChosen,
			nowPlayingScene},
		{"now-playing by choice, without music", "", false, nil, false, NowPlaying, NowPlaying, BecauseChosen,
			restScene},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan := basicPlan()
			plan.TestPattern, plan.Schedule, plan.Layout = test.pattern, test.schedule, test.layout
			inBubble(t, plan, []string{"a", "b"}, func(t *testing.T, r *rig) {
				if test.notice {
					r.SetNotice(&frame.Frame{})
				}
				if test.music {
					r.SetTrack(track(true))
				}
				r.frame()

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
	night := ScheduleEntry{minutes(22, 30), minutes(7, 0), Off}
	morning := ScheduleEntry{minutes(6, 0), minutes(9, 0), NowPlaying}

	for _, test := range []struct {
		name     string
		schedule []ScheduleEntry
		at       string
		showing  string
	}{
		{"just before an entry", []ScheduleEntry{morning}, "05:59:59", ClockWeather},
		{"at its first second", []ScheduleEntry{morning}, "06:00:00", NowPlaying},
		{"at its last second", []ScheduleEntry{morning}, "08:59:59", NowPlaying},
		{"at its end", []ScheduleEntry{morning}, "09:00:00", ClockWeather},
		{"before an entry across midnight", []ScheduleEntry{night}, "22:29:59", ClockWeather},
		{"at its start", []ScheduleEntry{night}, "22:30:00", Off},
		{"just before midnight", []ScheduleEntry{night}, "23:59:59", Off},
		{"at midnight", []ScheduleEntry{night}, "00:00:00", Off},
		{"at its last second the next day", []ScheduleEntry{night}, "06:59:59", Off},
		{"at its end the next day", []ScheduleEntry{night}, "07:00:00", ClockWeather},
		{"where two overlap, the first listed", []ScheduleEntry{night, morning}, "06:30:00", Off},
		{"where two overlap, listed the other way", []ScheduleEntry{morning, night}, "06:30:00", NowPlaying},
		{"after the first of two has ended", []ScheduleEntry{night, morning}, "07:00:00", NowPlaying},
		{"an entry that ends at midnight", []ScheduleEntry{{minutes(20, 0), 0, Off}}, "23:59:59", Off},
		{"and after it", []ScheduleEntry{{minutes(20, 0), 0, Off}}, "00:00:00", ClockWeather},
		{"an entry that ends when it starts lasts all day", []ScheduleEntry{{600, 600, Off}}, "09:59:59", Off},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan := basicPlan()
			plan.Schedule = test.schedule
			inBubble(t, plan, nil, func(t *testing.T, r *rig) {
				r.at(test.at)
				because := BecauseSchedule
				if test.showing == ClockWeather {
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
		r.wantView("before the clock is set", ClockWeather, BecauseChosen)

		r.clockSynced = true
		r.frame()
		r.wantView("once it is", Off, BecauseSchedule)
	})
}

func TestComingBackFromOffFadesInFromBlack(t *testing.T) {
	plan := basicPlan()
	plan.Schedule = []ScheduleEntry{{minutes(22, 0), minutes(7, 0), Off}}
	inBubble(t, plan, nil, func(t *testing.T, r *rig) {
		r.at("23:00:00")
		if !r.off {
			t.Fatal("the display is not off")
		}
		r.at("07:00:00")
		full := colorOf(clockWeatherScene)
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
				r.wantDrawn("afterwards", clockWeatherScene)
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
			r.wantView("then", ClockWeather, BecauseChosen)
		})
	})
	t.Run("when the owner does not want it to", func(t *testing.T) {
		plan := basicPlan()
		plan.MusicTakesOver = false
		inBubble(t, plan, nil, func(t *testing.T, r *rig) {
			r.SetTrack(track(true))
			r.frame()
			r.wantView("then", ClockWeather, BecauseChosen)
		})
	})
	t.Run("until the scheduled off has ended", func(t *testing.T) {
		plan := basicPlan()
		plan.Schedule = []ScheduleEntry{{minutes(22, 0), minutes(7, 0), Off}}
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
	plan.Schedule = []ScheduleEntry{{minutes(22, 0), minutes(23, 0), Off}}
	inBubble(t, plan, nil, func(t *testing.T, r *rig) {
		r.SetTrack(track(true))
		r.at("22:00:00")
		r.SetTrack(track(false))
		r.after(time.Second)
		r.at("23:00:00")
		r.wantView("afterwards", ClockWeather, BecauseChosen)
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

func TestTheQuoteIsReadEveryFiveMinutesInTheClockLayout(t *testing.T) {
	plan := basicPlan()
	plan.Quotes = true
	inBubble(t, plan, nil, func(t *testing.T, r *rig) {
		r.after(quoteEvery)
		r.wantDrawn("while there is no quote", clockWeatherScene)

		r.SetQuote(scene.Quote{Text: "Be here now."})
		r.frame()
		r.wantDrawn("once there is one", quoteCard)
		r.frames(quoteFrames - 1)
		r.wantDrawn("on its last frame", quoteCard)
		r.wantView("during it", ClockWeather, BecauseChosen)
		r.frame()
		r.wantDrawn("when it is done", clockWeatherScene)
		r.after(quoteEvery - time.Second)
		r.wantDrawn("just before the next", clockWeatherScene)
		r.after(time.Second)
		r.wantDrawn("after five minutes", quoteCard)

		plan.Quotes = false
		r.SetPlan(plan)
		r.frame()
		r.wantDrawn("when quotes are switched off", clockWeatherScene)
		if r.given.Quote.Text != "" {
			t.Error("scenes are given a quote although quotes are off")
		}
		r.after(2 * quoteEvery)
		r.wantDrawn("and later", clockWeatherScene)
	})
}

func TestInfoCardsPlayOnceThroughAfterEveryFewPhotos(t *testing.T) {
	plan := basicPlan()
	plan.Layout, plan.Quotes = PhotosInfo, true
	inBubble(t, plan, []string{"a", "b", "c", "d", "e", "f", "g"}, func(t *testing.T, r *rig) {
		r.SetWeather(fullWeather())
		r.SetQuote(scene.Quote{Text: "Be here now."})

		photo := 0
		for round := range 2 {
			for range plan.InfoEvery {
				r.wantPhoto("a photo", string(rune('a'+photo)))
				photo++
				r.after(photoInterval)
			}
			r.wantDrawn("after three photos", clockCard)
			r.after(cardTime - time.Second)
			r.wantDrawn("just before its time is up", clockCard)
			r.after(time.Second)
			r.wantDrawn("second", weatherCard)
			r.after(cardTime)
			r.wantDrawn("third", quoteCard)
			r.after(cardTime)
			r.wantDrawn("the quote takes as long as it takes", quoteCard)
			r.frames(quoteFrames - 1)
			r.wantDrawn("fourth", sunCard)
			r.wantView("during the cards", PhotosInfo, BecauseChosen)
			r.after(cardTime)
			if t.Failed() {
				t.Fatalf("in round %d", round)
			}
		}
		r.wantPhoto("after two rounds", "g")
	})
}

func TestInfoCardsWithNothingToShowAreSkipped(t *testing.T) {
	for _, test := range []struct {
		name    string
		synced  bool
		weather *scene.Weather
		quotes  bool
		cards   []string
	}{
		{"everything there", true, fullWeather(), true, []string{clockCard, weatherCard, quoteCard, sunCard}},
		{"no weather", true, nil, true, []string{clockCard, quoteCard}},
		{"sunrise unknown", true, &scene.Weather{}, true, []string{clockCard, weatherCard, quoteCard}},
		{"quotes off", true, fullWeather(), false, []string{clockCard, weatherCard, sunCard}},
		{"the time unknown", false, fullWeather(), false, []string{weatherCard, sunCard}},
		{"nothing at all", false, nil, false, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan := basicPlan()
			plan.Layout, plan.InfoEvery, plan.Quotes = PhotosInfo, 1, test.quotes
			inBubble(t, plan, []string{"a", "b"}, func(t *testing.T, r *rig) {
				r.clockSynced = test.synced
				r.SetWeather(test.weather)
				r.SetQuote(scene.Quote{Text: "Be here now."})
				r.made = nil
				r.after(photoInterval)
				for r.drawn != photoScene {
					if r.drawn == quoteCard {
						r.frame()
					} else {
						r.after(cardTime)
					}
				}
				r.wantPhoto("after the cards", "b")
				// The last scene made is the photo scene, unless the photos were never left
				cards := slices.DeleteFunc(r.made, func(name string) bool { return name == photoScene })
				if !slices.Equal(cards, test.cards) {
					t.Errorf("the cards were %v, want %v", cards, test.cards)
				}
			})
		})
	}
}

func TestACardGivesWayWhenItsWeatherBecomesTooOld(t *testing.T) {
	plan := basicPlan()
	plan.Layout, plan.InfoEvery = PhotosInfo, 1
	inBubble(t, plan, []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.SetWeather(fullWeather())
		r.after(photoInterval)
		r.after(cardTime)
		r.wantDrawn("the second card", weatherCard)
		r.SetWeather(nil)
		r.frame()
		r.wantPhoto("without weather", "b")
	})
}

func TestASinglePhotoStillHasItsInfoCards(t *testing.T) {
	plan := basicPlan()
	plan.Layout = PhotosInfo
	inBubble(t, plan, []string{"a"}, func(t *testing.T, r *rig) {
		for range plan.InfoEvery - 1 {
			r.after(photoInterval)
			r.wantPhoto("again", "a")
		}
		r.after(photoInterval)
		r.wantDrawn("after three intervals", clockCard)
	})
}

func TestScenesAreGivenWhatWasHandedIn(t *testing.T) {
	plan := photoPlan()
	plan.PhotoOverlay, plan.TwentyFourHour, plan.Fahrenheit = scene.OverlayClockWeather, true, true
	inBubble(t, plan, []string{"a"}, func(t *testing.T, r *rig) {
		weather, notice := fullWeather(), photoOf("qr")
		r.SetWeather(weather)
		r.frame()
		if in := r.given; in.Weather != weather || !in.TwentyFourHour || !in.Fahrenheit || !in.ClockSynced ||
			in.PhotoOverlay != scene.OverlayClockWeather || !in.Now.Equal(r.now) ||
			in.TicksPerSecond != ticksPerSecond {
			t.Errorf("the photo scene was given %+v", in)
		}
		r.SetNotice(notice)
		r.frame()
		if r.given.Notice != notice {
			t.Error("the notice scene was not given the notice")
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
		r.wantView("with an unknown layout", ClockWeather, BecauseChosen)
	})
}

func TestAPlanInUseDoesNotChangeWithTheCallersSlices(t *testing.T) {
	plan := photoPlan()
	plan.Schedule = []ScheduleEntry{{Show: ClockWeather}}
	photos := []string{"a", "b"}
	inBubble(t, plan, photos, func(t *testing.T, r *rig) {
		plan.Schedule[0].Show = Off
		photos[1] = "x"
		r.frame()
		r.wantView("then", ClockWeather, BecauseSchedule)
		r.SetPlan(photoPlan())
		r.frame()
		r.after(photoInterval)
		r.wantPhoto("then", "b")
	})
}

func TestADirectorIsRefusedWhenASceneItNeedsIsMissing(t *testing.T) {
	missing := errors.New("no such scene")
	_, err := New(Config{NewScene: func(name string) (scene.Scene, error) {
		if name == sunCard {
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
		if r.picture.At(63, 0) != colorOf(clockWeatherScene) {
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
		{"an info card", PhotosInfo, func(r *rig) {
			r.frame()
			for range 3 {
				r.after(photoInterval)
			}
		}, clockCard},
		{"the clock", ClockWeather, quiet, clockWeatherScene},
		{"the clock for want of photos", Photos, func(r *rig) { r.SetPlaylist(nil) }, clockWeatherScene},
		{"music", Photos, func(r *rig) { r.SetTrack(track(true)) }, nowPlayingScene},
		{"music that has stopped", Photos, func(r *rig) {
			r.SetTrack(track(true))
			r.frame()
			r.SetTrack(nil)
		}, nowPlayingScene},
		{"nothing playing", NowPlaying, quiet, restScene},
		{"a notice", Photos, func(r *rig) { r.SetNotice(&frame.Frame{}) }, noticeScene},
		{"a mark", ClockWeather, func(r *rig) { r.ShowMark(scene.MarkUpdating, 0) }, clockWeatherScene},
		{"a test pattern", ClockWeather, func(r *rig) {
			plan := basicPlan()
			plan.TestPattern = "bars"
			r.SetPlan(plan)
		}, "bars"},
		{"off", ClockWeather, func(r *rig) {
			plan := basicPlan()
			plan.Schedule = []ScheduleEntry{{Show: Off}}
			r.SetPlan(plan)
		}, ""},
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

package director

import (
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/occasion"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

var (
	// summerTime is a fixed zone, so that the tests need no zone files.
	summerTime   = time.FixedZone("AEDT", 11*60*60)
	christmasDay = time.Date(2026, time.December, 25, 0, 0, 0, 0, summerTime)
	birthday     = time.Date(2027, time.March, 9, 0, 0, 0, 0, summerTime)

	allKept = occasion.Kept{Christmas: true, Birthday: occasion.Day{Month: time.March, Day: 9},
		BirthdayDecorations: true}

	dressedDays = []struct {
		name     string
		begins   time.Time
		occasion occasion.Occasion
	}{{"christmas", christmasDay, occasion.Christmas}, {"birthday", birthday, occasion.Birthday}}
)

func keeping(plan Plan) Plan {
	plan.Occasions = allKept
	return plan
}

// isDressed reports whether anything was drawn over the last picture. A mark would count as well.
func (r *rig) isDressed() bool { return !r.picture.Equal(&r.shown) }

// renderAt draws the frame of one moment.
func (r *rig) renderAt(now time.Time) {
	r.now = now
	r.after(0)
}

func (r *rig) wantUndressed(moment string) {
	r.t.Helper()
	if r.isDressed() {
		r.t.Errorf("%s: something is drawn over the picture", moment)
	}
}

// wantDressed checks that the last picture is what its scene and transition drew with the occasion over it.
func (r *rig) wantDressed(moment string, day occasion.Occasion) {
	r.t.Helper()
	want := r.shown
	occasion.Draw(&want, day, r.inputs.Tick-1, ticksPerSecond)
	if !r.isDressed() || !r.picture.Equal(&want) {
		r.t.Errorf("%s: the picture is not dressed up for occasion %d", moment, day)
	}
}

func TestTheDisplayIsDressedUpFromMidnightToMidnight(t *testing.T) {
	for _, day := range dressedDays {
		t.Run(day.name, func(t *testing.T) {
			inBubble(t, keeping(basicPlan()), nil, func(t *testing.T, r *rig) {
				ends := day.begins.AddDate(0, 0, 1)
				r.renderAt(day.begins.Add(-time.Minute))
				r.frames(20)
				r.wantUndressed("the evening before")
				r.renderAt(day.begins.Add(-1))
				r.wantUndressed("the last frame before midnight")
				r.renderAt(day.begins)
				r.wantDressed("at midnight", day.occasion)
				r.renderAt(day.begins.Add(12 * time.Hour))
				r.wantDressed("at noon", day.occasion)
				r.renderAt(ends.Add(-1))
				r.wantDressed("the last frame of the day", day.occasion)
				r.renderAt(ends)
				r.wantUndressed("at the next midnight")
			})
		})
	}
}

// The planets stand still at the edges and the galaxy turns under them, so only the planets get the trimmings.
func TestTheGalaxyIsDressedUpWithWhatFallsAlone(t *testing.T) {
	for _, day := range dressedDays {
		t.Run(day.name, func(t *testing.T) {
			galaxy := keeping(basicPlan())
			galaxy.Planets.Galaxy = true
			inBubble(t, galaxy, nil, func(t *testing.T, r *rig) {
				r.darkRim = 4
				r.renderAt(day.begins.Add(time.Hour))
				// Until the fade from the start-up is over, whose picture had no rim
				r.frames(3 * ticksPerSecond)
				for range 3 * ticksPerSecond {
					r.frame()
					want, trimmed := r.shown, r.shown
					occasion.DrawWithoutTrimmings(&want, day.occasion, r.inputs.Tick-1, ticksPerSecond)
					occasion.Draw(&trimmed, day.occasion, r.inputs.Tick-1, ticksPerSecond)
					if trimmed.Equal(&want) {
						t.Fatal("no trimming has room in the picture, so nothing would show one that was hung")
					}
					if !r.isDressed() || !r.picture.Equal(&want) {
						t.Fatal("the galaxy is not dressed up with what falls and nothing else")
					}
				}
				onWeather := galaxy
				onWeather.Layout = Weather
				r.SetPlan(onWeather)
				r.frame()
				r.wantDressed("on another screen, with the galaxy still chosen", day.occasion)
				r.SetPlan(keeping(basicPlan()))
				r.frame()
				r.wantDressed("once the planets are back", day.occasion)
			})
		})
	}
}

func TestAnOccasionThatIsNotKeptIsNotDrawn(t *testing.T) {
	inBubble(t, keeping(basicPlan()), nil, func(t *testing.T, r *rig) {
		r.renderAt(christmasDay.Add(time.Hour))
		r.wantDressed("while it is kept", occasion.Christmas)
		r.SetPlan(basicPlan())
		r.frame()
		r.wantUndressed("once it is switched off")
	})
}

func TestAnotherTimeZoneMovesTheDay(t *testing.T) {
	inBubble(t, keeping(basicPlan()), nil, func(t *testing.T, r *rig) {
		r.renderAt(christmasDay.Add(9 * time.Hour))
		r.wantDressed("on the 25th in Melbourne", occasion.Christmas)
		r.renderAt(r.now.In(time.FixedZone("PST", -8*60*60)))
		r.wantUndressed("on the 24th in Los Angeles")
		r.renderAt(r.now.In(summerTime))
		r.wantDressed("back in Melbourne", occasion.Christmas)
	})
}

func TestNothingIsDressedUpUntilTheClockIsSet(t *testing.T) {
	inBubble(t, keeping(basicPlan()), nil, func(t *testing.T, r *rig) {
		r.clockSynced = false
		r.renderAt(christmasDay.Add(time.Hour))
		r.wantUndressed("without the time")
		r.clockSynced = true
		r.frame()
		r.wantDressed("as soon as the time is known", occasion.Christmas)
	})
}

func TestTheStartUpIsNotDressedUp(t *testing.T) {
	inFreshBubble(t, keeping(basicPlan()), nil, func(t *testing.T, r *rig) {
		r.renderAt(christmasDay.Add(time.Hour))
		for r.now.Sub(christmasDay.Add(time.Hour)) < startupLength {
			r.wantDrawn("during the start-up", startupScene)
			r.wantUndressed("during the start-up")
			r.frame()
		}
		r.wantDrawn("after the start-up", planetsScene)
		r.wantDressed("after the start-up", occasion.Christmas)
	})
}

func TestOnlyTheLayoutsAreDressedUp(t *testing.T) {
	for _, test := range []struct {
		name  string
		begin func(r *rig)
		end   func(r *rig)
		drawn string
	}{
		{"a setup notice", func(r *rig) { r.SetNotice(noticeOf("q")) }, func(r *rig) { r.SetNotice(nil) }, noticeScene},
		{"a test pattern", func(r *rig) {
			plan := keeping(basicPlan())
			plan.TestPattern = "bars"
			r.SetPlan(plan)
		}, func(r *rig) { r.SetPlan(keeping(basicPlan())) }, "bars"},
		{"a piece for a special day", func(r *rig) { r.OfferSpecial(r.piece("birthday")) },
			func(r *rig) { r.StopSpecial() }, specialScene},
	} {
		t.Run(test.name, func(t *testing.T) {
			inBubble(t, keeping(basicPlan()), nil, func(t *testing.T, r *rig) {
				r.renderAt(christmasDay.Add(time.Hour))
				test.begin(r)
				for range pieceFrames - 5 {
					r.frame()
					r.wantDrawn("while it shows", test.drawn)
					r.wantUndressed("while it shows")
				}
				test.end(r)
				r.frame()
				r.wantDressed("afterwards", occasion.Christmas)
			})
		})
	}
}

func TestADisplayThatIsOffIsNotDressedUp(t *testing.T) {
	inBubble(t, keeping(basicPlan()), nil, func(t *testing.T, r *rig) {
		r.renderAt(christmasDay.Add(time.Hour))
		r.frames(20)

		r.SetPlan(switchedOff(keeping(basicPlan())))
		for range tipFrames {
			r.frame()
			r.wantUndressed("while the picture falls off the panel")
		}
		before := r.picture
		r.frame()
		if !r.off || !r.picture.Equal(&before) {
			t.Errorf("switched off by hand: off %t, or the picture was drawn on", r.off)
		}

		scheduled := keeping(basicPlan())
		scheduled.Schedule = []ScheduleEntry{{Show: Off}}
		r.SetPlan(scheduled)
		r.frame()
		if !r.off || !r.picture.Equal(&before) {
			t.Errorf("switched off by the schedule: off %t, or the picture was drawn on", r.off)
		}
	})
}

// playedFrame is one frame of play.
type playedFrame struct {
	picture frame.Frame
	tick    uint64
}

// play runs through every layout with the real scenes, whose dark edges have room for the trimmings.
func play(t *testing.T, plan Plan, from time.Time) []playedFrame {
	t.Helper()
	var played []playedFrame
	inFreshBubble(t, plan, []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.config.NewScene = scene.New
		r.SetWeather(&scene.Weather{Condition: sky.Rain, Temperature: 17, High: 20, Low: 11})
		r.renderAt(from)
		r.after(startupLength)

		next := func(count int) {
			for range count {
				r.frame()
				played = append(played, playedFrame{r.picture, r.inputs.Tick - 1})
			}
		}
		choose := func(layout string) {
			plan.Layout = layout
			r.SetPlan(plan)
		}
		// Each of these begins with a transition, and one is cut short by the next
		next(40)
		choose(Weather)
		next(40)
		choose(Forest)
		next(40)
		choose(Photos)
		next(8)
		choose(NowPlaying)
		next(40)
		r.SetTrack(track(true))
		next(40)
		choose(Photos)
		r.SetTrack(nil)
		next(200)
		r.Next()
		next(40)
		r.PreviewForecast(&ForecastPreview{Weather: &scene.Weather{Ahead: "+2h", Condition: sky.Snow},
			Until: r.now.Add(time.Second)})
		next(60)
	})
	return played
}

// Were what falls copied into a transition's source, it would hang still in the fade beside what goes on falling.
func TestEveryLayoutAndTransitionIsDressedUpAndNothingElseChanges(t *testing.T) {
	for _, day := range dressedDays {
		t.Run(day.name, func(t *testing.T) {
			begins := day.begins.Add(12 * time.Hour)
			dressed, plain := play(t, keeping(basicPlan()), begins), play(t, basicPlan(), begins)
			if len(dressed) != len(plain) {
				t.Fatalf("%d frames with the occasion and %d without", len(dressed), len(plain))
			}
			for index := range dressed {
				want := plain[index].picture
				occasion.Draw(&want, day.occasion, plain[index].tick, ticksPerSecond)
				if want.Equal(&plain[index].picture) {
					t.Fatalf("frame %d is not dressed up at all", index)
				}
				if !dressed[index].picture.Equal(&want) {
					t.Fatalf("frame %d is not the plain picture with the occasion over it", index)
				}
			}
		})
	}
}

func TestTheMarkStaysOnTopOfTheOccasion(t *testing.T) {
	for _, day := range dressedDays {
		t.Run(day.name, func(t *testing.T) {
			inBubble(t, keeping(basicPlan()), nil, func(t *testing.T, r *rig) {
				r.renderAt(day.begins.Add(time.Hour))
				r.ShowMark(scene.MarkUpdateFailed, 0)
				first := r.inputs.Tick
				passed := 0
				for range 3000 {
					r.frame()
					tick := r.inputs.Tick - 1
					// Without the mark, and then with it
					want := r.shown
					occasion.Draw(&want, day.occasion, tick, ticksPerSecond)
					under := want
					scene.DrawMark(&want, scene.MarkUpdateFailed, tick-first, ticksPerSecond)
					if !r.picture.Equal(&want) {
						t.Fatalf("at tick %d the mark is not drawn last", tick)
					}

					markFirst := r.shown
					scene.DrawMark(&markFirst, scene.MarkUpdateFailed, tick-first, ticksPerSecond)
					occasion.Draw(&markFirst, day.occasion, tick, ticksPerSecond)
					if !markFirst.Equal(&want) && !under.Equal(&want) {
						passed++
					}
				}
				if passed == 0 {
					t.Error("nothing fell past the mark, so this shows nothing")
				}
			})
		})
	}
}

func TestRenderDoesNotAllocateOnAnOccasion(t *testing.T) {
	for _, day := range dressedDays {
		for _, layout := range []string{Planets, Weather, Forest, Photos, NowPlaying} {
			t.Run(day.name+"-"+layout, func(t *testing.T) {
				plan := keeping(basicPlan())
				plan.Layout = layout
				inBubble(t, plan, []string{"a", "b"}, func(t *testing.T, r *rig) {
					r.renderAt(day.begins.Add(time.Hour))
					r.wantDressed("to begin with", day.occasion)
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
}

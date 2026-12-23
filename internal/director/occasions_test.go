package director

import (
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const tipFrames = 33

func switchedOff(plan Plan) Plan {
	plan.SwitchedOff = true
	return plan
}

func TestThePictureFallsOffAPanelThatIsSwitchedOffByHand(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.frames(20)
		r.SetPlan(switchedOff(basicPlan()))
		for passed := 1; passed <= tipFrames; passed++ {
			r.frame()
			if r.off {
				t.Fatalf("off after %d frames, want the picture to fall for %d", passed-1, tipFrames)
			}
			r.wantView("while it falls", Off, BecausePower)
			if passed == 5 && r.picture == (frame.Frame{}) {
				t.Error("the panel is black before the picture has fallen")
			}
		}
		if r.picture != (frame.Frame{}) {
			t.Error("the picture ends on something other than black")
		}
		r.frame()
		if !r.off {
			t.Error("the panel is still on when the picture has fallen")
		}
		r.frame()
		if !r.off {
			t.Error("the picture falls twice")
		}
	})
}

func TestThePictureFallsOnlyAtTheMomentOfSwitchingOff(t *testing.T) {
	t.Run("not when a test pattern ends", func(t *testing.T) {
		inBubble(t, switchedOff(basicPlan()), nil, func(t *testing.T, r *rig) {
			pattern := switchedOff(basicPlan())
			pattern.TestPattern = "bars"
			r.SetPlan(pattern)
			r.frames(20)
			r.wantDrawn("while it is off", "bars")
			r.SetPlan(switchedOff(basicPlan()))
			r.frame()
			if !r.off {
				t.Error("the test pattern falls")
			}
		})
	})
	t.Run("not when a trial ends", func(t *testing.T) {
		onTrial := switchedOff(basicPlan())
		onTrial.StaysLit = true
		inBubble(t, onTrial, nil, func(t *testing.T, r *rig) {
			r.wantDrawn("during the trial", planetsScene)
			r.SetPlan(switchedOff(basicPlan()))
			r.frame()
			if !r.off {
				t.Error("the picture falls")
			}
		})
	})
}

func TestAPanelThatIsDarkAlreadyIsSwitchedOffWithoutAnything(t *testing.T) {
	plan := basicPlan()
	plan.Schedule = []ScheduleEntry{{Show: Off}}
	inBubble(t, plan, nil, func(t *testing.T, r *rig) {
		r.SetPlan(switchedOff(plan))
		r.frame()
		if !r.off {
			t.Error("something was drawn")
		}
		r.wantView("then", Off, BecausePower)
	})
}

func TestTheScheduleSwitchesOffWithoutTheFall(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		plan := basicPlan()
		plan.Schedule = []ScheduleEntry{{Show: Off}}
		r.SetPlan(plan)
		r.frame()
		if !r.off {
			t.Error("the panel is not off at once")
		}
	})
}

func TestSwitchingOnAgainFadesInAndInterruptsTheFall(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		full := colorOf(planetsScene)
		r.SetPlan(switchedOff(basicPlan()))
		r.frames(tipFrames + 1)
		r.SetPlan(basicPlan())
		r.frame()
		if got := r.picture.At(0, 0); r.off || got.R >= full.R/4 {
			t.Errorf("the first frame is %v (off %t), want nearly black", got, r.off)
		}
		r.frames(20)
		if got := r.picture.At(0, 0); got != full {
			t.Errorf("after the fade the frame is %v, want %v", got, full)
		}

		r.SetPlan(switchedOff(basicPlan()))
		r.frames(tipFrames / 2)
		r.SetPlan(basicPlan())
		r.frames(20)
		if got := r.picture.At(0, 0); r.off || got != full {
			t.Errorf("switched on in the middle of the fall the frame is %v (off %t), want %v", got, r.off, full)
		}
		r.SetPlan(switchedOff(basicPlan()))
		r.frame()
		if r.off {
			t.Error("the next time the picture does not fall")
		}
	})
}

func TestTheNeedleDropsOnlyWhenMusicTakesOver(t *testing.T) {
	isNeedle := func(r *rig) bool { return r.transition == Transition(r.needleDrop) }
	t.Run("from a layout, and not on the way back", func(t *testing.T) {
		inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
			r.SetTrack(track(true))
			r.frame()
			if !isNeedle(r) || r.steps != 50 {
				t.Fatalf("music came in with %T in %d frames, want the needle drop in 50", r.transition, r.steps)
			}
			r.frames(r.steps)
			if got := r.picture.At(0, 0); got != colorOf(nowPlayingScene) {
				t.Errorf("it ends on %v", got)
			}
			r.SetTrack(track(true))
			r.frame()
			if r.step != 1 || isNeedle(r) {
				t.Error("a new cover was not a crossfade")
			}
			r.SetTrack(nil)
			r.frame()
			r.after(stoppedGrace)
			r.wantDrawn("when the music has stopped", planetsScene)
			if isNeedle(r) {
				t.Error("the needle dropped on the way back")
			}
		})
	})
	t.Run("once the cover has arrived", func(t *testing.T) {
		inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
			withoutCover := *track(true)
			withoutCover.Cover = nil
			r.SetTrack(&withoutCover)
			r.frame()
			r.wantDrawn("without a cover", restScene)
			if isNeedle(r) {
				t.Error("the needle dropped before there was a record")
			}
			r.frames(30)
			r.SetTrack(track(true))
			r.frame()
			if !isNeedle(r) {
				t.Error("the needle did not drop when the record came")
			}
		})
	})
	t.Run("not where now-playing was chosen", func(t *testing.T) {
		plan := basicPlan()
		plan.Layout = NowPlaying
		inBubble(t, plan, nil, func(t *testing.T, r *rig) {
			r.SetTrack(track(true))
			r.frame()
			r.wantDrawn("then", nowPlayingScene)
			if isNeedle(r) {
				t.Error("the needle dropped")
			}
		})
	})
	t.Run("not out of the dark", func(t *testing.T) {
		plan := switchedOff(basicPlan())
		inBubble(t, plan, nil, func(t *testing.T, r *rig) {
			r.SetTrack(track(true))
			r.frame()
			r.SetPlan(basicPlan())
			r.frame()
			r.wantDrawn("switched on", nowPlayingScene)
			if isNeedle(r) {
				t.Error("the needle dropped")
			}
		})
	})
}

func TestAPieceForASpecialDayPlaysOnceAndGivesTheDisplayBack(t *testing.T) {
	inBubble(t, photoPlan(), []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.OfferSpecial(r.piece("birthday"))
		r.frame()
		r.wantView("when it is due", Special, Special)
		r.wantDrawn("when it is due", specialScene)
		if got := r.Status().Piece; got != "birthday" {
			t.Errorf("the status names the piece %q", got)
		}
		if r.HasOffer() {
			t.Error("the piece is still offered while it plays")
		}
		r.frames(pieceFrames - 1)
		r.wantDrawn("on its last frame", specialScene)
		r.frame()
		r.wantPhoto("when it is over", "a")
		if got := r.Status().Piece; got != "" {
			t.Errorf("afterwards the status still names the piece %q", got)
		}
		r.frames(2 * pieceFrames)
		r.wantDrawn("later", photoScene)
	})
}

func TestAPieceBeginsWithTheFirstFrameOfItsTimeAndNotTooLate(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		piece := r.piece("new-year")
		piece.From, piece.Until = r.now.Add(time.Second), r.now.Add(2*time.Second)
		r.OfferSpecial(piece)
		r.after(time.Second - 1)
		r.wantDrawn("just before", planetsScene)
		r.after(1)
		r.wantDrawn("at its time", specialScene)

		late := r.piece("new-year")
		late.Until = r.now
		r.OfferSpecial(late)
		r.frames(pieceFrames + 1)
		r.wantDrawn("when it is too late", planetsScene)
	})
}

func TestAPieceWaitsWhileTheDisplayShowsNoLayout(t *testing.T) {
	for _, test := range []struct {
		name        string
		hide, clear func(r *rig)
		// after is what an interruption of the piece leaves
		after string
	}{
		{"switched off", func(r *rig) { r.SetPlan(switchedOff(basicPlan())) }, func(r *rig) { r.SetPlan(basicPlan()) },
			planetsScene},
		{"a notice", func(r *rig) { r.SetNotice(noticeOf("qr")) }, func(r *rig) { r.SetNotice(nil) }, specialScene},
		{"a test pattern", func(r *rig) {
			plan := basicPlan()
			plan.TestPattern = "bars"
			r.SetPlan(plan)
		}, func(r *rig) { r.SetPlan(basicPlan()) }, planetsScene},
	} {
		t.Run(test.name, func(t *testing.T) {
			inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
				test.hide(r)
				r.OfferSpecial(r.piece("birthday"))
				r.frames(2 * pieceFrames)
				if !r.HasOffer() {
					t.Fatal("the piece was used up unseen")
				}
				test.clear(r)
				r.frame()
				r.wantDrawn("afterwards", specialScene)

				test.hide(r)
				r.frame()
				test.clear(r)
				r.frame()
				r.wantDrawn("after an interruption", test.after)
			})
		})
	}
}

func TestAPieceThatCannotWaitOutlastsTheScheduleSwitchingTheDisplayOff(t *testing.T) {
	scheduledOff := func() Plan {
		plan := basicPlan()
		plan.Schedule = []ScheduleEntry{{Show: Off}}
		return plan
	}
	lastMoment := func(r *rig) *SpecialPiece {
		piece := r.piece("new-year")
		piece.CannotWait = true
		return piece
	}

	t.Run("to its end", func(t *testing.T) {
		inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
			r.OfferSpecial(lastMoment(r))
			r.frames(5)
			r.SetPlan(scheduledOff())
			r.frames(pieceFrames - 5)
			r.wantView("on its last frame", Special, Special)
			r.wantDrawn("on its last frame", specialScene)
			if r.off {
				t.Error("the panel is off on the piece's last frame")
			}
			r.frame()
			r.wantView("when it is over", Off, BecauseSchedule)
			if !r.off {
				t.Error("the panel stays lit when the piece is over")
			}
		})
	})

	t.Run("unless it is stopped", func(t *testing.T) {
		inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
			r.OfferSpecial(lastMoment(r))
			r.frames(5)
			r.SetPlan(scheduledOff())
			r.frame()
			r.StopSpecial()
			r.frame()
			r.wantView("when it is stopped", Off, BecauseSchedule)
		})
	})

	// finishing leaves the piece five frames in, on a display that the schedule has had off for one frame
	finishing := func(r *rig) {
		r.OfferSpecial(lastMoment(r))
		r.frames(5)
		r.SetPlan(scheduledOff())
		r.frame()
		r.wantView("once the schedule has the display off", Special, Special)
	}

	t.Run("but not somebody switching it off", func(t *testing.T) {
		inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
			finishing(r)
			r.SetPlan(switchedOff(scheduledOff()))
			r.frame()
			r.wantView("at once", Off, BecausePower)
			r.SetPlan(scheduledOff())
			r.frame()
			r.wantView("switched on again", Off, BecauseSchedule)
		})
	})

	t.Run("nor a test pattern", func(t *testing.T) {
		inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
			finishing(r)
			plan := scheduledOff()
			plan.TestPattern = "bars"
			r.SetPlan(plan)
			r.frame()
			r.wantView("at once", Test, Test)
			r.SetPlan(scheduledOff())
			r.frame()
			r.wantView("when the pattern is ended", Off, BecauseSchedule)
		})
	})

	t.Run("nor the panel going off to cool down", func(t *testing.T) {
		inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
			finishing(r)
			r.GoDark()
			r.frame()
			r.wantView("when frames are asked for again", Off, BecauseSchedule)
			if !r.off {
				t.Error("the panel is lit again after it went dark")
			}
		})
	})

	t.Run("and a notice for a display that is off waits for its end", func(t *testing.T) {
		inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
			finishing(r)
			r.SetNotice(&Notice{Picture: photoOf("qr"), LightsOffDisplay: true})
			r.frames(pieceFrames - 6)
			r.wantView("on the piece's last frame", Special, Special)
			r.frame()
			r.wantView("when it is over", Setup, Setup)
		})
	})

	t.Run("and a piece that comes again does not", func(t *testing.T) {
		inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
			r.OfferSpecial(r.piece("birthday"))
			r.frames(5)
			r.SetPlan(scheduledOff())
			r.frame()
			r.wantView("at once", Off, BecauseSchedule)
		})
	})

	t.Run("nor does one begin on a display that is off already", func(t *testing.T) {
		inBubble(t, scheduledOff(), nil, func(t *testing.T, r *rig) {
			r.OfferSpecial(lastMoment(r))
			r.frames(5)
			r.wantView("at its time", Off, BecauseSchedule)
			if !r.HasOffer() {
				t.Error("the piece was used up unseen")
			}
		})
	})

	t.Run("and none that is asked for takes its place meanwhile", func(t *testing.T) {
		inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
			r.OfferSpecial(lastMoment(r))
			r.frames(5)
			r.SetPlan(scheduledOff())
			r.PlaySpecial(r.piece("valentines"))
			r.frames(2)
			if got := r.Status().Piece; got != "new-year" {
				t.Errorf("playing %q, want the piece that was playing", got)
			}
		})
	})
}

func TestANoticeWaitsForTheEndOfThePieceThatIsPlaying(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.OfferSpecial(r.piece("birthday"))
		r.frame()
		r.SetNotice(noticeOf("qr"))
		r.frames(pieceFrames - 1)
		r.wantView("on the piece's last frame", Special, Special)
		r.frame()
		r.wantView("when it is over", Setup, Setup)
		r.SetNotice(nil)
		r.frame()
		r.wantDrawn("afterwards", planetsScene)

		r.PlaySpecial(r.piece("valentines"))
		r.frames(2)
		r.SetNotice(noticeOf("qr"))
		r.StopSpecial()
		r.frame()
		r.wantView("when the piece is stopped", Setup, Setup)
	})
}

func TestAPieceWaitsForTheStartUp(t *testing.T) {
	inFreshBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.OfferSpecial(r.piece("birthday"))
		r.frame()
		r.wantDrawn("at first", startupScene)
		r.after(startupLength)
		r.wantDrawn("then", specialScene)
	})
}

func TestAPieceSomebodyAsksForGoesFirstAndTheOneThatIsDueFollows(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.OfferSpecial(r.piece("birthday"))
		r.PlaySpecial(r.piece("valentines"))
		r.frame()
		if got := r.Status().Piece; got != "valentines" {
			t.Fatalf("playing %q first, want valentines", got)
		}
		r.PlaySpecial(r.piece("anniversary"))
		r.frame()
		if got := r.Status().Piece; got != "anniversary" || r.step != 1 {
			t.Errorf("playing %q at step %d, want the anniversary to fade in", got, r.step)
		}
		r.frames(pieceFrames)
		if got := r.Status().Piece; got != "birthday" {
			t.Errorf("playing %q afterwards, want the birthday", got)
		}
	})
}

func TestAPieceIsStopped(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.PlaySpecial(r.piece("valentines"))
		r.frames(5)
		r.StopSpecial()
		r.frame()
		r.wantView("when it is stopped", Planets, BecauseChosen)
		r.wantDrawn("when it is stopped", planetsScene)

		r.PlaySpecial(r.piece("valentines"))
		r.StopSpecial()
		r.frame()
		r.wantDrawn("stopped before it began", planetsScene)

		// Nothing is left of a stop that had nothing to end, nor of one from before
		r.SetPlan(switchedOff(basicPlan()))
		r.StopSpecial()
		r.frame()
		r.SetPlan(basicPlan())
		r.PlaySpecial(r.piece("birthday"))
		r.frames(2)
		r.wantDrawn("the next one", specialScene)

		r.OfferSpecial(r.piece("anniversary"))
		r.StopSpecial()
		r.frame()
		if got := r.Status().Piece; got != "anniversary" {
			t.Errorf("playing %q after the stop, want the piece that is due", got)
		}
	})
}

func TestAPieceWhoseMomentDoesNotComeAgainInterruptsAnother(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.PlaySpecial(r.piece("birthday"))
		r.frames(5)
		yearsEnd := r.piece("new-year")
		yearsEnd.From, yearsEnd.Until, yearsEnd.CannotWait = r.now.Add(time.Second/2), r.now.Add(3*time.Second/2), true
		r.OfferSpecial(yearsEnd)
		r.frame()
		if got := r.Status().Piece; got != "birthday" {
			t.Errorf("playing %q before its time", got)
		}
		r.after(time.Second / 2)
		if got := r.Status().Piece; got != "new-year" {
			t.Errorf("playing %q at the end of the year", got)
		}
	})
}

func TestGoingDarkForTheHeatForgetsWhatWasShown(t *testing.T) {
	inBubble(t, basicPlan(), nil, func(t *testing.T, r *rig) {
		r.frames(20)
		r.GoDark()
		r.after(time.Minute)
		if got := r.picture.At(0, 0); got.R >= colorOf(planetsScene).R/4 {
			t.Errorf("the first frame is %v, want nearly black", got)
		}
	})
}

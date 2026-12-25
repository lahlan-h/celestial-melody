package director

import (
	"fmt"
	"testing"
	"time"
)

// Whether a notice is seen, over every combination of what can have the display off and what keeps it lit.
func TestANoticeIsSeenOnADisplayThatIsOffOnlyWhenItLightsThat(t *testing.T) {
	for _, test := range []struct {
		byHand, bySchedule, clockSynced, staysLit bool
		// because is why the display is off without a notice, or "" when it is on
		because string
	}{
		{false, false, false, false, ""},
		{false, false, false, true, ""},
		{false, false, true, false, ""},
		{false, false, true, true, ""},
		// Nobody knows yet whether it is night, so the display is on
		{false, true, false, false, ""},
		{false, true, false, true, ""},
		{false, true, true, false, BecauseSchedule},
		// The app takes the off entries out of the plan for as long as it has to stay lit
		{false, true, true, true, BecauseSchedule},
		// The switch needs no clock
		{true, false, false, false, BecausePower},
		{true, false, false, true, ""},
		{true, false, true, false, BecausePower},
		{true, false, true, true, ""},
		{true, true, false, false, BecausePower},
		{true, true, false, true, ""},
		{true, true, true, false, BecausePower},
		{true, true, true, true, BecauseSchedule},
	} {
		for _, lightsOff := range []bool{false, true} {
			t.Run(fmt.Sprintf("%+v, lights %t", test, lightsOff), func(t *testing.T) {
				plan := basicPlan()
				plan.SwitchedOff, plan.StaysLit = test.byHand, test.staysLit
				if test.bySchedule {
					plan.Schedule = []ScheduleEntry{{Show: Off}}
				}
				inBubble(t, plan, nil, func(t *testing.T, r *rig) {
					r.clockSynced = test.clockSynced
					notice := noticeOf("qr")
					notice.LightsOffDisplay = lightsOff
					r.SetNotice(notice)
					r.frame()
					if test.because == "" || lightsOff {
						r.wantView("with a notice", Setup, Setup)
						r.wantDrawn("with a notice", noticeScene)
					} else {
						r.wantView("with a notice", Off, test.because)
					}
				})
			})
		}
	}
}

func TestANoticeThatNoLongerLightsAnOffDisplayLeavesItDark(t *testing.T) {
	plan := basicPlan()
	plan.SwitchedOff = true
	inBubble(t, plan, nil, func(t *testing.T, r *rig) {
		r.SetNotice(&Notice{Picture: photoOf("qr"), LightsOffDisplay: true})
		r.after(time.Second)
		r.wantDrawn("at first", noticeScene)
		r.SetNotice(noticeOf("qr"))
		r.frame()
		if !r.off {
			t.Error("the display is still lit")
		}
		r.SetPlan(basicPlan())
		r.frame()
		r.wantDrawn("switched on", noticeScene)
	})
}

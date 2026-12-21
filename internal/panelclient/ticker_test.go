package panelclient

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// runTickerUntil runs RunTicker until the renderer has been called the given number of times, and
// returns when each call began.
func runTickerUntil(t *testing.T, ticksPerSecond, calls int, render Renderer) []time.Time {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var began []time.Time
	err := RunTicker(ctx, ticksPerSecond, func(f *frame.Frame) (uint8, bool) {
		began = append(began, time.Now())
		if len(began) == calls {
			cancel()
		}
		return render(f)
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("RunTicker returned %v, want context.Canceled", err)
	}
	return began
}

func TestTheTickerCallsTheRendererAtItsRate(t *testing.T) {
	const ticksPerSecond, calls = 100, 21

	began := runTickerUntil(t, ticksPerSecond, calls, func(*frame.Frame) (uint8, bool) { return 50, false })

	// Twenty intervals of 10 ms cannot pass in much under 200 ms, and should not take seconds
	if span := began[calls-1].Sub(began[0]); span < 180*time.Millisecond || span > 2*time.Second {
		t.Fatalf("%d calls at %d a second spanned %v, want about 200ms", calls, ticksPerSecond, span)
	}
}

func TestTheTickerDrawsIntoOneReusedFrame(t *testing.T) {
	var frames []*frame.Frame

	runTickerUntil(t, 200, 3, func(f *frame.Frame) (uint8, bool) {
		frames = append(frames, f)
		if len(frames) > 1 && f.IsBlack() {
			t.Error("the frame no longer holds the previous picture")
		}
		f.Fill(frame.Color{R: 1})
		return 50, false
	})

	if frames[0] != frames[1] || frames[1] != frames[2] {
		t.Fatal("the renderer was given different frames")
	}
}

func TestTheTickerSkipsTicksItWasTooBusyFor(t *testing.T) {
	const interval = 20 * time.Millisecond
	const stalledCall = 3

	call := 0
	began := runTickerUntil(t, int(time.Second/interval), 9, func(*frame.Frame) (uint8, bool) {
		call++
		if call == stalledCall {
			time.Sleep(10 * interval)
		}
		return 50, false
	})

	// Ten ticks came due during the stall. Replayed, calls 4 to 8 would follow at once; skipped, they
	// are an interval apart, give or take the one tick the ticker may hold
	afterStall := began[stalledCall:]
	if span := afterStall[len(afterStall)-1].Sub(afterStall[0]); span < 3*interval {
		t.Fatalf("the calls after the stall spanned %v: the missed ticks were replayed", span)
	}
}

func TestTheTickerSlowsWhileOffAndSpeedsUpAgain(t *testing.T) {
	const offInterval = 100 * time.Millisecond
	shortenOffWakeInterval(t, offInterval)

	// Calls 3 to 5 ask for off
	call := 0
	began := runTickerUntil(t, 200, 17, func(*frame.Frame) (uint8, bool) {
		call++
		return 50, call >= 3 && call <= 5
	})

	for _, slow := range []int{3, 4, 5} {
		if gap := began[slow].Sub(began[slow-1]); gap < offInterval-offInterval/10 {
			t.Errorf("call %d came %v after an off call, want about %v", slow+1, gap, offInterval)
		}
	}
	// Ten intervals of 5 ms, which would be a whole second at the off rate
	if span := began[16].Sub(began[6]); span > 5*offInterval {
		t.Errorf("ten calls after coming back on spanned %v, want about 50ms", span)
	}
}

func TestTheTickerReturnsPromptlyWhenItsContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	returned := make(chan error, 1)
	go func() {
		returned <- RunTicker(ctx, 1, func(*frame.Frame) (uint8, bool) { return 50, false })
	}()

	// Its first tick is a second away, so this cancels it in the middle of a wait
	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-returned:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("RunTicker returned %v, want context.Canceled", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("RunTicker has not returned")
	}
}

func constantBrightness(brightness uint8) Renderer {
	return func(*frame.Frame) (uint8, bool) { return brightness, false }
}

func TestTheTickerRefusesWhatItCannotRun(t *testing.T) {
	render := constantBrightness(50)
	cases := []struct {
		name           string
		ticksPerSecond int
		render         Renderer
		wantReason     string
	}{
		{"no ticks a second", 0, render, "at least 1 tick"},
		{"a negative rate", -30, render, "at least 1 tick"},
		{"no renderer", 30, nil, "renderer"},
		{"a renderer asking for brightness 0", 1000, constantBrightness(0), "brightness 0"},
		{"a renderer asking for brightness 101", 1000, constantBrightness(101), "brightness 101"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), patience)
			defer cancel()

			err := RunTicker(ctx, test.ticksPerSecond, test.render)

			if err == nil || !strings.Contains(err.Error(), test.wantReason) {
				t.Fatalf("RunTicker returned %v, want an error mentioning %q", err, test.wantReason)
			}
		})
	}
}

func TestTheTickerIgnoresTheBrightnessOfAnOffFrame(t *testing.T) {
	shortenOffWakeInterval(t, 5*time.Millisecond)

	runTickerUntil(t, 200, 3, func(*frame.Frame) (uint8, bool) { return 0, true })
}

package panelclient

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// RunTicker stands in for the panel where there is none, on a laptop: it calls render at a steady
// rate until the context ends, and then returns the context's error. A tick that comes due while
// render is still busy is skipped, never replayed: like the panel, a stall is a pause and not a jump.
func RunTicker(ctx context.Context, ticksPerSecond int, render Renderer) error {
	if render == nil {
		return errors.New("panelclient.RunTicker needs a renderer")
	}
	if ticksPerSecond < 1 {
		return fmt.Errorf("panelclient.RunTicker needs at least 1 tick a second, got %d", ticksPerSecond)
	}

	interval := time.Second / time.Duration(ticksPerSecond)
	// A time.Ticker runs on the monotonic clock and holds at most one tick for a slow receiver
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var picture frame.Frame
	wasOff := false
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}

		brightness, off := render(&picture)
		if !off {
			if err := checkBrightness(brightness); err != nil {
				return err
			}
		}
		if off != wasOff {
			wasOff = off
			if off {
				ticker.Reset(offWakeInterval)
			} else {
				ticker.Reset(interval)
			}
		}
	}
}

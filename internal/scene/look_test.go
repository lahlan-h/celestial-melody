package scene

import (
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

// TestContactSheets draws nothing unless it is asked to:
//
//	dev/go test ./internal/scene/ -run TestContactSheets -look /src/build/look
func TestContactSheets(t *testing.T) {
	frametest.SkipUnlessLooking(t)

	still := func(name, scene string, fixtures ...fixture) {
		page := frametest.Sheet{Columns: 4, DotPitch: 6}
		for _, moment := range fixtures {
			page.Add(drawMoment(t, scene, moment, 0))
		}
		page.Write(t, name)
	}
	still("photo", "photo", photoPlain, photoClock, photoWeather, photoWhite, photoWidest, photoNoWeather)

	weathers := frametest.Sheet{Columns: 6, DotPitch: 4}
	for _, moment := range earthMoments() {
		// Lightning strikes at the first of these
		for _, tick := range []uint64{4, 24, 100} {
			weathers.Add(drawMoment(t, "earth", moment, tick))
		}
	}
	weathers.Write(t, "earth")

	scrolling := frametest.Sheet{Columns: 3, DotPitch: 6}
	for _, tick := range []uint64{0, 100, 300} {
		scrolling.Add(drawAt(t, "scroll", tick))
	}
	scrolling.Write(t, "scroll")

	record := frametest.Sheet{Columns: 5, DotPitch: 6}
	for tick := uint64(0); tick < 180; tick += 18 {
		record.Add(drawMoment(t, "now-playing", playing, tick))
	}
	record.Write(t, "now-playing")

	resting := frametest.Sheet{Columns: 5, DotPitch: 6}
	for _, tick := range []uint64{0, 60, 120, 180, 566, 572, 578, 584, 590, 596} {
		resting.Add(drawMoment(t, "rest", nothingOn, tick))
	}
	resting.Write(t, "rest")

	startup := frametest.Sheet{Columns: 6, DotPitch: 4}
	for shown := range uint64(24) {
		startup.Add(drawAt(t, "startup", shown*StartupSeconds*testTicksPerSecond/23))
	}
	startup.Write(t, "startup")

	marks := frametest.Sheet{Columns: 8, DotPitch: 4}
	for _, mark := range []Mark{MarkWifiDetailsWrong, MarkUpdating, MarkUpdated, MarkUpdateFailed} {
		for tick := uint64(0); tick < 32; tick += 4 {
			picture := drawMoment(t, "photo", photoPlain, 0)
			DrawMark(picture, mark, tick, testTicksPerSecond)
			marks.Add(picture)
		}
	}
	marks.Write(t, "marks")
}

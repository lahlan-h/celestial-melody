package scene

import (
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/sky"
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
	still("clock-weather", "clock-weather", morningClear, nightRain, fahrenheit, freezing, storm, noWeather,
		notSynced, notSyncedNoWeather)
	still("clock", "clock", morningClear, nightRain, storm, notSynced)
	still("weather", "weather", morningClear, nightRain, fahrenheit, freezing, storm, notSynced)
	still("sun", "sun", morningClear, storm, noWeather, notSynced, nightRain, freezing)
	still("photo", "photo", photoPlain, photoClock, photoWeather, photoWhite)

	hours := frametest.Sheet{Columns: 6, DotPitch: 4}
	for hour := range 24 {
		moment := noWeather
		moment.inputs.Now, moment.inputs.TwentyFourHour = at(hour, hour*10%60+hour%10), hour%2 == 0
		hours.Add(drawMoment(t, "clock-weather", moment, 0))
	}
	hours.Write(t, "clock-through-the-day")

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

	icons := frametest.Sheet{Columns: 6, DotPitch: 6}
	for _, isDay := range []bool{true, false} {
		for tick := uint64(0); tick < 120; tick += 20 {
			picture := &frame.Frame{}
			for index, condition := range sky.All()[:9] {
				WeatherIcon(condition, isDay, tick, picture, index%3*21, index/3*21)
			}
			icons.Add(picture)
		}
	}
	for tick := uint64(0); tick < 24; tick += 4 {
		picture := &frame.Frame{}
		WeatherIcon(sky.Thunderstorm, true, tick, picture, 0, 0)
		WeatherIcon(sky.HeavyRain, true, tick, picture, 32, 0)
		WeatherIcon(sky.Rain, true, tick, picture, 0, 32)
		WeatherIcon(sky.Snow, true, tick, picture, 32, 32)
		icons.Add(picture)
	}
	icons.Write(t, "icons")

	marks := frametest.Sheet{Columns: 8, DotPitch: 4}
	for _, mark := range []Mark{MarkWifiDetailsWrong, MarkUpdating, MarkUpdated, MarkUpdateFailed} {
		for tick := uint64(0); tick < 32; tick += 4 {
			picture := drawMoment(t, "clock-weather", morningClear, 0)
			DrawMark(picture, mark, tick, testTicksPerSecond)
			marks.Add(picture)
		}
	}
	marks.Write(t, "marks")
}

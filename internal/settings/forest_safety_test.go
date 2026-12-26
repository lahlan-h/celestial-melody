package settings

import (
	"fmt"
	"slices"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// The forest clock looks its place, size and colour up in tables, so a file must not get any other into it.
func TestNoStoredForestReachesTheSceneWithAChoiceThatItDoesNotHave(t *testing.T) {
	directory := t.TempDir()
	values := []string{`null`, `0`, `1`, `255`, `256`, `-1`, `1.5`, `1e400`, `true`, `""`, `"choice-200"`, `"Top"`, `"top "`,
		`"top\u0000"`, `"\ud800"`, `"200"`, `[]`, `[1]`, `{}`, `{"top":1}`, `"top"`, `"large"`, `"lilac"`, `"moon-ring"`}
	for _, name := range []string{"background", "clock_position", "clock_size", "clock_color"} {
		for _, value := range values {
			writeSettingsFile(t, directory, fmt.Appendf(nil,
				`{"layout":"forest","forest":{"clock_shown":true,"clock_seconds":true,"clock_date":true,%q:%s}}`, name, value))
			forest := Load(directory).Current().Forest
			if !slices.Contains(scene.ForestBackgrounds(), forest.Background) ||
				!slices.Contains(scene.ClockPositions(), forest.ClockPosition.String()) ||
				!slices.Contains(scene.ClockSizes(), forest.ClockSize.String()) ||
				!slices.Contains(scene.ClockColors(), forest.ClockColor.String()) {
				t.Fatalf("%s of %s gives %+v", name, value, forest)
			}
			shown, err := scene.New("forest")
			if err != nil {
				t.Fatal(err)
			}
			shown.Draw(&frame.Frame{}, &scene.Inputs{TicksPerSecond: 30, ClockSynced: true, Forest: scene.ForestLook{
				Background: forest.Background, Clock: scene.ForestClock{Shown: true, Position: forest.ClockPosition,
					Size: forest.ClockSize, Color: forest.ClockColor, Seconds: true, Date: true}}})
		}
	}
	for _, whole := range []string{`null`, `[]`, `"moon-ring"`, `7`} {
		writeSettingsFile(t, directory, []byte(`{"layout":"forest","forest":`+whole+`}`))
		expect(t, Load(directory).Current(), with(func(settings *Settings) { settings.Layout = "forest" }))
	}
}

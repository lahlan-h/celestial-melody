package weather

import (
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/sky"
)

func TestEveryWeatherCodeHasItsConditionAndWords(t *testing.T) {
	expected := []kind{
		{0, sky.Clear, "Clear sky"},
		{1, sky.Clear, "Mostly clear"},
		{2, sky.PartlyCloudy, "Partly cloudy"},
		{3, sky.Cloudy, "Overcast"},
		{45, sky.Fog, "Fog"},
		{48, sky.Fog, "Freezing fog"},
		{51, sky.Drizzle, "Light drizzle"},
		{53, sky.Drizzle, "Drizzle"},
		{55, sky.Drizzle, "Heavy drizzle"},
		{56, sky.Sleet, "Light freezing drizzle"},
		{57, sky.Sleet, "Freezing drizzle"},
		{61, sky.Rain, "Light rain"},
		{63, sky.Rain, "Rain"},
		{65, sky.HeavyRain, "Heavy rain"},
		{66, sky.Sleet, "Light freezing rain"},
		{67, sky.Sleet, "Freezing rain"},
		{71, sky.Snow, "Light snow"},
		{73, sky.Snow, "Snow"},
		{75, sky.Snow, "Heavy snow"},
		{77, sky.Snow, "Snow grains"},
		{80, sky.Rain, "Light showers"},
		{81, sky.Rain, "Showers"},
		{82, sky.HeavyRain, "Heavy showers"},
		{85, sky.Snow, "Light snow showers"},
		{86, sky.Snow, "Heavy snow showers"},
		{95, sky.Thunderstorm, "Thunderstorm"},
		{96, sky.Thunderstorm, "Thunderstorm with hail"},
		{97, sky.Thunderstorm, "Heavy thunderstorm"},
		{99, sky.Thunderstorm, "Thunderstorm with heavy hail"},
	}
	if len(kinds) != len(expected) {
		t.Errorf("the table has %d codes, want %d", len(kinds), len(expected))
	}
	for _, want := range expected {
		if got := kindOf(want.code); got != want {
			t.Errorf("code %d means %v, want %v", want.code, got, want)
		}
	}
}

func TestAnUnknownWeatherCodeIsReadAsTheNearestBelowIt(t *testing.T) {
	for code, nearest := range map[int]int{-1: 0, 4: 3, 64: 63, 98: 97, 200: 99} {
		if got := kindOf(code).code; got != nearest {
			t.Errorf("code %d is read as %d, want %d", code, got, nearest)
		}
	}
}

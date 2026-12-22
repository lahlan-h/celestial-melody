package weather

import "github.com/lahlan-h/celestial-melody/internal/sky"

// kind is what one weather code means here.
type kind struct {
	code      int
	condition sky.Condition
	words     string
}

// kinds is Open-Meteo's table of WMO weather codes (https://open-meteo.com/en/docs), in rising order.
// The display has no picture of its own for freezing rain; sleet is the nearest thing to step out into.
var kinds = [...]kind{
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

// kindOf returns what a code means. The codes are grouped by tens and rise with severity, so a code
// added to the service after this was built is read as the nearest one below it, not as an error.
func kindOf(code int) kind {
	nearest := kinds[0]
	for _, candidate := range kinds {
		if candidate.code > code {
			break
		}
		nearest = candidate
	}
	return nearest
}

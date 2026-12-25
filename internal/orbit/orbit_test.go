package orbit

import (
	"math"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

// horizonsPositions are worked out from the position vectors of JPL Horizons, fetched on 22 December 2026:
// centre 500@10, reference plane ecliptic, equinox of 2000.
var horizonsPositions = []struct {
	moment    time.Time
	positions [Count]Position
}{
	{time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC), [Count]Position{
		{253.783, -3.023, 0.4665},
		{182.603, 3.265, 0.7202},
		{100.378, -0.000, 0.9833},
		{359.447, -1.420, 1.3912},
		{36.295, -1.175, 4.9654},
		{45.722, -2.303, 9.1838},
		{316.419, -0.685, 19.9240},
		{303.929, 0.242, 30.1206},
	}},
	{time.Date(2013, 1, 1, 0, 0, 0, 0, time.UTC), [Count]Position{
		{248.730, -2.454, 0.4653},
		{230.506, 1.497, 0.7240},
		{100.549, -0.002, 0.9833},
		{321.261, -1.848, 1.3854},
		{73.651, -0.589, 5.0636},
		{214.311, 2.444, 9.7922},
		{7.372, -0.709, 20.0576},
		{332.337, -0.621, 29.9906},
	}},
	{time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC), [Count]Position{
		{256.388, -3.310, 0.4667},
		{128.479, 2.672, 0.7185},
		{91.796, -0.004, 0.9836},
		{124.905, 1.788, 1.6415},
		{137.795, 0.790, 5.3334},
		{13.681, -2.451, 9.4092},
		{63.614, -0.140, 19.4260},
		{3.157, -1.383, 29.8761},
	}},
	{time.Date(2041, 1, 1, 0, 0, 0, 0, time.UTC), [Count]Position{
		{315.428, -6.994, 0.4162},
		{53.971, -1.305, 0.7223},
		{100.366, -0.005, 0.9834},
		{273.902, -1.294, 1.4477},
		{198.324, 1.292, 5.4525},
		{197.294, 2.472, 9.6537},
		{125.144, 0.601, 18.5383},
		{34.274, -1.755, 29.8087},
	}},
}

func TestPlanetsAreWhereHorizonsPutsThem(t *testing.T) {
	for _, known := range horizonsPositions {
		var worst Position
		for _, planet := range All() {
			got, want := PositionOf(planet, known.moment), known.positions[planet]
			off := Position{
				Longitude: math.Abs(math.Remainder(got.Longitude-want.Longitude, 360)),
				Latitude:  math.Abs(got.Latitude - want.Latitude),
				Distance:  math.Abs(got.Distance-want.Distance) / want.Distance,
			}
			worst.Longitude = max(worst.Longitude, off.Longitude)
			worst.Latitude = max(worst.Latitude, off.Latitude)
			worst.Distance = max(worst.Distance, off.Distance)

			if off.Longitude > 0.2 || off.Latitude > 0.05 || off.Distance > 0.005 {
				t.Errorf("%s: planet %d from the sun is at %.3f, Horizons has it at %.3f",
					known.moment.Format(time.DateOnly), planet+1, got, want)
			}
		}
		t.Logf("%s: at worst %.3f degrees along the ecliptic, %.3f across it and %.2f%% of the distance out",
			known.moment.Format(time.DateOnly), worst.Longitude, worst.Latitude, worst.Distance*100)
	}
}

func TestLongitudesGoRoundOnceAYearAndStayInsideTheCircle(t *testing.T) {
	// Days in which each planet comes back to the same stars
	years := [Count]float64{87.969, 224.701, 365.256, 686.980, 4332.59, 10759.2, 30688, 60182}
	start := time.Date(1996, time.March, 1, 0, 0, 0, 0, time.UTC)

	for _, planet := range All() {
		const steps = 200
		turned, last := 0.0, PositionOf(planet, start).Longitude
		for step := 1; step <= steps; step++ {
			hours := years[planet] * 24 * float64(step) / steps
			longitude := PositionOf(planet, start.Add(time.Duration(hours*float64(time.Hour)))).Longitude
			if longitude < 0 || longitude > 360 {
				t.Fatalf("planet %d is at %v degrees", planet+1, longitude)
			}
			moved := math.Remainder(longitude-last, 360)
			if moved <= 0 {
				t.Fatalf("planet %d went back by %v degrees", planet+1, -moved)
			}
			turned, last = turned+moved, longitude
		}
		if math.Abs(turned-360) > 0.5 {
			t.Errorf("planet %d turned %.2f degrees in its year, want a whole turn", planet+1, turned)
		}
	}
}

func TestPositionOfDoesNotAllocate(t *testing.T) {
	frametest.NoAllocations(t, 100, func() func() {
		moment := time.Date(2026, time.December, 22, 9, 41, 0, 0, time.UTC)
		return func() {
			for _, planet := range All() {
				PositionOf(planet, moment)
			}
			moment = moment.Add(time.Hour)
		}
	})
}

func BenchmarkEveryPlanet(b *testing.B) {
	moment := time.Date(2026, time.December, 22, 9, 41, 0, 0, time.UTC)
	for b.Loop() {
		for _, planet := range All() {
			PositionOf(planet, moment)
		}
	}
}

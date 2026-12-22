package special

import (
	"math"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/orbit"
)

// anomaly solves Kepler's equation: how far round an ellipse's circle a body is, from how long since
// it was nearest. Both are in radians.
func anomaly(mean, eccentricity float64) float64 {
	e := mean + eccentricity*math.Sin(mean)
	for n := 0; n < 8; n++ {
		e -= (e - eccentricity*math.Sin(e) - mean) / (1 - eccentricity*math.Cos(e))
	}
	return e
}

// fromSun is where a planet is from the sun, along the ecliptic's axes, in astronomical units.
func fromSun(planet orbit.Planet, days float64) vector {
	at := orbit.PositionOf(planet, momentAt(days))
	sinL, cosL := math.Sincos(at.Longitude * radiansPerDegree)
	sinB, cosB := math.Sincos(at.Latitude * radiansPerDegree)
	return vector{at.Distance * cosB * cosL, at.Distance * cosB * sinL, at.Distance * sinB}
}

// planetPlace is a planet's direction from the Earth.
func planetPlace(planet orbit.Planet, days float64) vector {
	from, to := fromSun(orbit.Earth, days), fromSun(planet, days)
	return fromEcliptic(vector{to.x - from.x, to.y - from.y, to.z - from.z}).normal()
}

// sunPlace is the sun's direction from the Earth.
func sunPlace(days float64) vector {
	v := fromSun(orbit.Earth, days)
	return fromEcliptic(vector{-v.x, -v.y, -v.z}).normal()
}

// moonPlace is the Moon's direction from the centre of the Earth, by the largest terms of its motion:
// good to about a third of a degree.
func moonPlace(days float64) vector {
	t := days / 36525
	mean := 218.3164477 + 481267.88123421*t
	d := (297.8501921 + 445267.1114034*t) * radiansPerDegree
	m := (357.5291092 + 35999.0502909*t) * radiansPerDegree
	a := (134.9633964 + 477198.8675055*t) * radiansPerDegree
	f := (93.2720950 + 483202.0175233*t) * radiansPerDegree
	longitude := mean + 6.288774*math.Sin(a) + 1.274027*math.Sin(2*d-a) + 0.658314*math.Sin(2*d) +
		0.213618*math.Sin(2*a) - 0.185116*math.Sin(m) - 0.114332*math.Sin(2*f) +
		0.058793*math.Sin(2*d-2*a) + 0.057066*math.Sin(2*d-m-a) + 0.053322*math.Sin(2*d+a) +
		0.045758*math.Sin(2*d-m) - 0.040923*math.Sin(m-a) - 0.034720*math.Sin(d) - 0.030383*math.Sin(m+a)
	latitude := 5.128122*math.Sin(f) + 0.280602*math.Sin(a+f) + 0.277693*math.Sin(a-f) +
		0.173237*math.Sin(2*d-f) + 0.055413*math.Sin(2*d-a+f) + 0.046271*math.Sin(2*d-a-f)
	// The terms count from the equinox of the day; the stars' places are of J2000
	longitude -= 1.396971 * t
	sinL, cosL := math.Sincos(longitude * radiansPerDegree)
	sinB, cosB := math.Sincos(latitude * radiansPerDegree)
	return fromEcliptic(vector{cosB * cosL, cosB * sinL, sinB})
}

// Alpha Centauri is two suns. These are the elements of their orbit round one another (Akeson and
// others, 2021) in years, seconds of arc and degrees, and each one's mass in suns.
const (
	centauriPeriod       = 79.762
	centauriNearest      = 1875.66 + 2*centauriPeriod
	centauriAxis         = 17.493
	centauriEccentricity = 0.51947
	centauriTilt         = 79.243
	centauriNode         = 205.073
	centauriArgument     = 231.519
	centauriMassA        = 1.0788
	centauriMassB        = 0.9092
)

// centauriApart is B seen from A in the plane of their orbit, in seconds of arc: x towards where they
// come nearest.
func centauriApart(year float64) (x, y float64) {
	sinceNearest := math.Mod(year-centauriNearest, centauriPeriod) / centauriPeriod * 2 * math.Pi
	around := anomaly(sinceNearest, centauriEccentricity)
	sin, cos := math.Sincos(around)
	return centauriAxis * (cos - centauriEccentricity),
		centauriAxis * math.Sqrt(1-centauriEccentricity*centauriEccentricity) * sin
}

func daysSince2000(t time.Time) float64 { return t.Sub(noon2000).Hours() / 24 }

func yearOf(days float64) float64 { return 2000 + days/365.25 }

func momentAt(days float64) time.Time {
	return noon2000.Add(time.Duration(days * 24 * float64(time.Hour)))
}

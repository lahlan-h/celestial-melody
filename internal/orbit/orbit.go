// Package orbit says where the planets are: the direction and distance of each from the sun at any moment
// from 1800 to 2050.
package orbit

import (
	"math"
	"time"
)

// Planet is one of the eight.
type Planet uint8

// The planets, in order out from the sun.
const (
	Mercury Planet = iota
	Venus
	Earth
	Mars
	Jupiter
	Saturn
	Uranus
	Neptune
)

// Count is how many planets there are.
const Count = 8

// All returns every planet, in the order above.
func All() [Count]Planet {
	return [Count]Planet{Mercury, Venus, Earth, Mars, Jupiter, Saturn, Uranus, Neptune}
}

// Position is where a planet is as seen from the sun, against the ecliptic and equinox of 2000.
type Position struct {
	// Longitude is the direction along the ecliptic in degrees, 0 to 360. It grows as the planet goes
	// round, which is anticlockwise seen from the north.
	Longitude float64
	// Latitude is the direction north of the ecliptic, in degrees.
	Latitude float64
	// Distance is in astronomical units.
	Distance float64
}

// element is one of the numbers that describe an orbit: its value at noon on 1 January 2000, and its change
// in a century.
type element struct{ in2000, perCentury float64 }

func (e element) after(centuries float64) float64 { return e.in2000 + e.perCentury*centuries }

// elements describes an orbit. Angles are in degrees and the semi-major axis is in astronomical units.
type elements struct {
	semiMajorAxis, eccentricity, inclination, meanLongitude, perihelion, node element
}

// orbits is table 1 of JPL's "Approximate Positions of the Planets", which holds from 1800 to 2050:
// https://ssd.jpl.nasa.gov/planets/approx_pos.html. Its Earth is the point that the Earth and the Moon
// circle, never more than 0.01 degrees from the Earth itself.
var orbits = [Count]elements{
	Mercury: {
		semiMajorAxis: element{0.38709927, 0.00000037},
		eccentricity:  element{0.20563593, 0.00001906},
		inclination:   element{7.00497902, -0.00594749},
		meanLongitude: element{252.25032350, 149472.67411175},
		perihelion:    element{77.45779628, 0.16047689},
		node:          element{48.33076593, -0.12534081},
	},
	Venus: {
		semiMajorAxis: element{0.72333566, 0.00000390},
		eccentricity:  element{0.00677672, -0.00004107},
		inclination:   element{3.39467605, -0.00078890},
		meanLongitude: element{181.97909950, 58517.81538729},
		perihelion:    element{131.60246718, 0.00268329},
		node:          element{76.67984255, -0.27769418},
	},
	Earth: {
		semiMajorAxis: element{1.00000261, 0.00000562},
		eccentricity:  element{0.01671123, -0.00004392},
		inclination:   element{-0.00001531, -0.01294668},
		meanLongitude: element{100.46457166, 35999.37244981},
		perihelion:    element{102.93768193, 0.32327364},
		node:          element{0, 0},
	},
	Mars: {
		semiMajorAxis: element{1.52371034, 0.00001847},
		eccentricity:  element{0.09339410, 0.00007882},
		inclination:   element{1.84969142, -0.00813131},
		meanLongitude: element{-4.55343205, 19140.30268499},
		perihelion:    element{-23.94362959, 0.44441088},
		node:          element{49.55953891, -0.29257343},
	},
	Jupiter: {
		semiMajorAxis: element{5.20288700, -0.00011607},
		eccentricity:  element{0.04838624, -0.00013253},
		inclination:   element{1.30439695, -0.00183714},
		meanLongitude: element{34.39644051, 3034.74612775},
		perihelion:    element{14.72847983, 0.21252668},
		node:          element{100.47390909, 0.20469106},
	},
	Saturn: {
		semiMajorAxis: element{9.53667594, -0.00125060},
		eccentricity:  element{0.05386179, -0.00050991},
		inclination:   element{2.48599187, 0.00193609},
		meanLongitude: element{49.95424423, 1222.49362201},
		perihelion:    element{92.59887831, -0.41897216},
		node:          element{113.66242448, -0.28867794},
	},
	Uranus: {
		semiMajorAxis: element{19.18916464, -0.00196176},
		eccentricity:  element{0.04725744, -0.00004397},
		inclination:   element{0.77263783, -0.00242939},
		meanLongitude: element{313.23810451, 428.48202785},
		perihelion:    element{170.95427630, 0.40805281},
		node:          element{74.01692503, 0.04240589},
	},
	Neptune: {
		semiMajorAxis: element{30.06992276, 0.00026291},
		eccentricity:  element{0.00859048, 0.00005105},
		inclination:   element{1.77004347, 0.00035372},
		meanLongitude: element{-55.12002969, 218.45945325},
		perihelion:    element{44.96476227, -0.32241464},
		node:          element{131.78422574, -0.00508664},
	},
}

var noon2000 = time.Date(2000, time.January, 1, 12, 0, 0, 0, time.UTC)

// PositionOf returns where a planet is at a moment, good to about a sixth of a degree. It does not allocate,
// so a scene may ask while it draws.
func PositionOf(planet Planet, moment time.Time) Position {
	const (
		hoursPerCentury = 36525 * 24
		degree          = math.Pi / 180
	)
	centuries := moment.Sub(noon2000).Hours() / hoursPerCentury
	orbit := &orbits[planet]
	eccentricity := orbit.eccentricity.after(centuries)
	perihelion, node := orbit.perihelion.after(centuries), orbit.node.after(centuries)

	// Kepler's equation, M = E - e sin E, by Newton's method. Six steps are more than any planet's orbit needs
	meanAnomaly := math.Remainder(orbit.meanLongitude.after(centuries)-perihelion, 360) * degree
	eccentricAnomaly := meanAnomaly + eccentricity*math.Sin(meanAnomaly)
	for range 6 {
		miss := eccentricAnomaly - eccentricity*math.Sin(eccentricAnomaly) - meanAnomaly
		eccentricAnomaly -= miss / (1 - eccentricity*math.Cos(eccentricAnomaly))
	}
	sinE, cosE := math.Sincos(eccentricAnomaly)
	fromPerihelion := math.Atan2(math.Sqrt(1-eccentricity*eccentricity)*sinE, cosE-eccentricity)

	// From the plane of the orbit to the ecliptic
	sinFromNode, cosFromNode := math.Sincos(fromPerihelion + (perihelion-node)*degree)
	sinTilt, cosTilt := math.Sincos(orbit.inclination.after(centuries) * degree)
	longitude := math.Mod(node+math.Atan2(sinFromNode*cosTilt, cosFromNode)/degree, 360)
	if longitude < 0 {
		longitude += 360
	}
	return Position{
		Longitude: longitude,
		Latitude:  math.Asin(sinFromNode*sinTilt) / degree,
		Distance:  orbit.semiMajorAxis.after(centuries) * (1 - eccentricity*cosE),
	}
}
